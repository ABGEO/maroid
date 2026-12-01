package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	paramKey  = "key"
	paramKeys = "keys"

	metricKeyConstraint      = "health_metrics_key_key"
	metricQuestionConstraint = "health_metrics_question_key"
)

const selectHealthLinks = `
		SELECT m.id, m.key, CAST(m.question_id AS text) AS question_id,
		       m.linked_at, m.received_at, m.created_at, m.updated_at,
		       q.type AS question_type, q.prompt AS question_prompt,
		       q.config AS question_config, q.archived_at AS question_archived_at
		FROM health_metrics m
		JOIN questions q ON q.id = m.question_id`

// HealthMetricRepository defines the data access contract for HealthMetric entities.
type HealthMetricRepository interface {
	List(ctx context.Context) ([]model.HealthLink, error)
	GetByID(ctx context.Context, id string) (*model.HealthLink, error)
	ListByKeys(ctx context.Context, keys []string) ([]model.HealthLink, error)
	IDOfKey(ctx context.Context, key string) (string, error)
	KeyOf(ctx context.Context, questionID string) (string, error)
	Insert(ctx context.Context, entity *model.HealthMetric) error
	Update(ctx context.Context, entity *model.HealthMetric, ifMatch *time.Time) error
	Delete(ctx context.Context, id string, ifMatch *time.Time) error
	Received(ctx context.Context, keys []string, now time.Time) error
}

// HealthMetric reads and writes the Apple Health metrics of the acting user.
type HealthMetric struct {
	tx *sqlx.Tx
}

var _ HealthMetricRepository = (*HealthMetric)(nil)

// NewHealthMetric creates a HealthMetric repository over the transaction.
func NewHealthMetric(tx *sqlx.Tx) *HealthMetric {
	return &HealthMetric{tx: tx}
}

// List answers every metric of the person with its question, sorted by key.
func (r *HealthMetric) List(ctx context.Context) ([]model.HealthLink, error) {
	var entities []model.HealthLink

	err := selectNamed(ctx, r.tx, &entities, selectHealthLinks+" ORDER BY m.key;",
		map[string]any{})
	if err != nil {
		return nil, fmt.Errorf("listing HealthMetrics: %w", err)
	}

	return entities, nil
}

// GetByID answers one metric with its question, or sql.ErrNoRows.
func (r *HealthMetric) GetByID(ctx context.Context, id string) (*model.HealthLink, error) {
	var entity model.HealthLink

	err := getNamed(ctx, r.tx, &entity, selectHealthLinks+" WHERE m.id = CAST(:id AS uuid);",
		map[string]any{paramID: id})
	if err != nil {
		return nil, fmt.Errorf("getting HealthMetric: %w", err)
	}

	return &entity, nil
}

// ListByKeys answers the metrics of the keys with their questions. A key of no metric
// answers no row.
func (r *HealthMetric) ListByKeys(
	ctx context.Context,
	keys []string,
) ([]model.HealthLink, error) {
	var entities []model.HealthLink

	err := selectNamed(ctx, r.tx, &entities, selectHealthLinks+" WHERE m.key IN (:keys);",
		map[string]any{paramKeys: keys})
	if err != nil {
		return nil, fmt.Errorf("listing HealthMetrics by key: %w", err)
	}

	return entities, nil
}

// IDOfKey answers the id of the metric with the key, or "" when no metric holds it.
func (r *HealthMetric) IDOfKey(ctx context.Context, key string) (string, error) {
	return r.scalar(ctx, "CAST(id AS text)", "key = :key", map[string]any{paramKey: key})
}

// KeyOf answers the key of the metric that feeds the question, or "" when none does.
func (r *HealthMetric) KeyOf(ctx context.Context, questionID string) (string, error) {
	return r.scalar(ctx, "key", "question_id = CAST(:question_id AS uuid)",
		map[string]any{paramQuestionID: questionID})
}

// Insert stores a new metric and refreshes the entity.
func (r *HealthMetric) Insert(ctx context.Context, entity *model.HealthMetric) error {
	err := getNamed(ctx, r.tx, entity, `
		INSERT INTO health_metrics (key, question_id, linked_at)
		VALUES (:key, CAST(:question_id AS uuid), :linked_at)
		RETURNING id, created_at, updated_at;`,
		healthMetricArgs(entity),
	)
	if taken := metricTaken(err); taken != nil {
		return taken
	}

	if err != nil {
		return fmt.Errorf("inserting HealthMetric: %w", err)
	}

	return nil
}

// Update writes the key, the question, and the moment of the question under the
// validator, and refreshes the entity.
func (r *HealthMetric) Update(
	ctx context.Context,
	entity *model.HealthMetric,
	ifMatch *time.Time,
) error {
	args := healthMetricArgs(entity)
	args[paramID] = entity.ID
	args[paramIfMatch] = ifMatch

	err := getNamed(ctx, r.tx, entity, `
		UPDATE health_metrics
		SET key = :key, question_id = CAST(:question_id AS uuid), linked_at = :linked_at
		WHERE id = CAST(:id AS uuid)
		  AND (CAST(:if_match AS TIMESTAMPTZ) IS NULL OR updated_at = CAST(:if_match AS TIMESTAMPTZ))
		RETURNING received_at, created_at, updated_at;`,
		args,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return missed(ifMatch)
	}

	if taken := metricTaken(err); taken != nil {
		return taken
	}

	if err != nil {
		return fmt.Errorf("updating HealthMetric: %w", err)
	}

	return nil
}

// Delete deletes the metric under the validator. Its values stay on the question.
func (r *HealthMetric) Delete(ctx context.Context, id string, ifMatch *time.Time) error {
	if err := deleteGuarded(ctx, r.tx, "health_metrics", id, ifMatch); err != nil {
		return fmt.Errorf("deleting HealthMetric: %w", err)
	}

	return nil
}

// Received sets the last receipt of the metric of each key to the moment.
func (r *HealthMetric) Received(ctx context.Context, keys []string, now time.Time) error {
	_, err := execNamed(ctx, r.tx,
		"UPDATE health_metrics SET received_at = :now WHERE key IN (:keys);",
		map[string]any{paramKeys: keys, paramNow: now})
	if err != nil {
		return fmt.Errorf("recording the receipt of the HealthMetrics: %w", err)
	}

	return nil
}

func (r *HealthMetric) scalar(
	ctx context.Context,
	column string,
	where string,
	args map[string]any,
) (string, error) {
	var value string

	err := getNamed(ctx, r.tx, &value,
		"SELECT "+column+" FROM health_metrics WHERE "+where+";", args)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("reading a HealthMetric: %w", err)
	}

	return value, nil
}

// metricTaken answers the sentinel of a write that lost the key or the question to a
// concurrent write, or nil for any other error.
func metricTaken(err error) error {
	switch {
	case isUniqueViolation(err, metricKeyConstraint):
		return errs.ErrMetricKeyTaken
	case isUniqueViolation(err, metricQuestionConstraint):
		return errs.ErrMetricQuestionFed
	default:
		return nil
	}
}

func healthMetricArgs(entity *model.HealthMetric) map[string]any {
	return map[string]any{
		paramKey:        entity.Key,
		paramQuestionID: entity.QuestionID,
		"linked_at":     entity.LinkedAt,
	}
}
