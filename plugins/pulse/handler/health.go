package handler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/render"
	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/address"
	"github.com/abgeo/maroid/libs/rest/precondition"
	"github.com/abgeo/maroid/libs/rest/problem"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/health"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/permission"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const (
	pathHealth           = "/health"
	pathHealthMetrics    = "/health/metrics"
	pathHealthMetricByID = "/health/metrics/{id}"

	pointerKey        = "key"
	pointerQuestionID = "question_id"

	detailNoQuestion = "names no question"
	detailKeyTaken   = "is the key of another metric"
)

// HealthHandler provides the routes of the Apple Health metrics and their values.
type HealthHandler struct {
	logger *slog.Logger
	db     pluginapi.PluginDB
	now    func() time.Time
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(
	logger *slog.Logger,
	db pluginapi.PluginDB,
	now func() time.Time,
) *HealthHandler {
	return &HealthHandler{logger: logger, db: db, now: now}
}

// Routes returns the routes of Apple Health.
func (h *HealthHandler) Routes() []pluginapi.Route {
	use := permission.CheckinsUse

	return []pluginapi.Route{
		{Method: http.MethodGet, Pattern: pathHealth, Handler: h.Get, Permission: use},
		{Method: http.MethodPost, Pattern: pathHealthMetrics, Handler: h.Create, Permission: use},
		{
			Method:     http.MethodGet,
			Pattern:    pathHealthMetricByID,
			Handler:    h.GetMetric,
			Permission: use,
		},
		{Method: http.MethodPut, Pattern: pathHealthMetricByID, Handler: h.Put, Permission: use},
		{
			Method:     http.MethodDelete,
			Pattern:    pathHealthMetricByID,
			Handler:    h.Delete,
			Permission: use,
		},
		{Method: http.MethodPost, Pattern: pathHealthValues, Handler: h.Push, Permission: use},
	}
}

// healthQuestionResponse is the question that a metric feeds, on the wire.
type healthQuestionResponse struct {
	ID       string `json:"id"`
	Prompt   string `json:"prompt"`
	Archived bool   `json:"archived"`
}

// healthMetricResponse is one metric, its question, and its last receipt, on the wire.
type healthMetricResponse struct {
	ID         string                 `json:"id"`
	Key        string                 `json:"key"`
	Question   healthQuestionResponse `json:"question"`
	LinkedAt   time.Time              `json:"linked_at"`
	ReceivedAt *time.Time             `json:"received_at,omitempty"`
	Stale      bool                   `json:"stale"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

func newHealthMetricResponse(row *model.HealthLink, now time.Time) healthMetricResponse {
	response := healthMetricResponse{
		ID:  row.ID,
		Key: row.Key,
		Question: healthQuestionResponse{
			ID:       row.QuestionID,
			Prompt:   row.QuestionPrompt,
			Archived: row.Archived(),
		},
		LinkedAt:  row.LinkedAt.UTC(),
		Stale:     health.Stale(row.HealthMetric, now),
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}

	if row.ReceivedAt != nil {
		received := row.ReceivedAt.UTC()
		response.ReceivedAt = &received
	}

	return response
}

// healthStateResponse is the push address and every metric, on the wire.
type healthStateResponse struct {
	PushURL string                 `json:"push_url"`
	Metrics []healthMetricResponse `json:"metrics"`
}

// Get handles GET /health: the absolute address of a push, and every metric of the
// person.
func (h *HealthHandler) Get(w http.ResponseWriter, r *http.Request) {
	var rows []model.HealthLink

	err := inTx(
		r.Context(),
		h.db,
		"reading the metrics",
		func(ctx context.Context, tx *sqlx.Tx) error {
			var txErr error

			rows, txErr = repository.NewHealthMetric(tx).List(ctx)
			if txErr != nil {
				return fmt.Errorf("listing the metrics: %w", txErr)
			}

			return nil
		},
	)
	if err != nil {
		failRead(w, r, h.logger, "failed to read the metrics", err)

		return
	}

	now := h.now()
	state := healthStateResponse{
		PushURL: address.BaseFromContext(r.Context()) + r.URL.EscapedPath() +
			strings.TrimPrefix(pathHealthValues, pathHealth),
		Metrics: make([]healthMetricResponse, 0, len(rows)),
	}

	for index := range rows {
		state.Metrics = append(state.Metrics, newHealthMetricResponse(&rows[index], now))
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, state)
}

// GetMetric handles GET /health/metrics/{id}.
func (h *HealthHandler) GetMetric(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var row *model.HealthLink

	err := inTx(
		r.Context(),
		h.db,
		"reading the metric",
		func(ctx context.Context, tx *sqlx.Tx) error {
			var txErr error

			row, txErr = repository.NewHealthMetric(tx).GetByID(ctx, id)
			if txErr != nil {
				return fmt.Errorf("reading the metric %s: %w", id, txErr)
			}

			return nil
		},
	)
	if err != nil {
		failRead(w, r, h.logger, "failed to read the metric", err)

		return
	}

	answer(w, r, http.StatusOK, row.UpdatedAt, newHealthMetricResponse(row, h.now()))
}

type metricRequest struct {
	Key        string `json:"key"`
	QuestionID string `json:"question_id"`
}

func (m *metricRequest) validate() []problem.FieldFailure {
	var failures fieldFailures

	if !health.ValidKey(m.Key) {
		failures.add(pointerKey, health.KeyRule)
	}

	if !isUUID(m.QuestionID) {
		failures.add(pointerQuestionID, detailNoQuestion)
	}

	return failures
}

// metricRefusedError is a member of a metric that pulse refuses, with the reason as
// the person reads it.
type metricRefusedError struct {
	pointer string
	detail  string
}

func (e *metricRefusedError) Error() string {
	return "metric: " + e.pointer + " " + e.detail
}

// Create handles POST /health/metrics.
func (h *HealthHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req metricRequest
	if !readBody(w, r, &req) {
		return
	}

	var row *model.HealthLink

	err := inTx(
		r.Context(),
		h.db,
		"creating the metric",
		func(ctx context.Context, tx *sqlx.Tx) error {
			if txErr := checkMetric(ctx, tx, nil, &req); txErr != nil {
				return txErr
			}

			metrics := repository.NewHealthMetric(tx)
			entity := model.HealthMetric{
				Key:        req.Key,
				QuestionID: req.QuestionID,
				LinkedAt:   h.now(),
			}

			if txErr := metrics.Insert(ctx, &entity); txErr != nil {
				return fmt.Errorf("storing the metric: %w", txErr)
			}

			var txErr error

			row, txErr = metrics.GetByID(ctx, entity.ID)
			if txErr != nil {
				return fmt.Errorf("reading the metric: %w", txErr)
			}

			return nil
		},
	)
	if h.refused(w, r, "failed to create the metric", err) {
		return
	}

	w.Header().Set("Location", location(r, row.ID))
	answer(w, r, http.StatusCreated, row.UpdatedAt, newHealthMetricResponse(row, h.now()))
}

// Put handles PUT /health/metrics/{id}. A new question sets the moment of the question
// to now. The last receipt stays.
func (h *HealthHandler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var req metricRequest
	if !readBody(w, r, &req) {
		return
	}

	var row *model.HealthLink

	err := inTx(
		r.Context(),
		h.db,
		"replacing the metric",
		func(ctx context.Context, tx *sqlx.Tx) error {
			metrics := repository.NewHealthMetric(tx)

			current, txErr := metrics.GetByID(ctx, id)
			if txErr != nil {
				return fmt.Errorf("reading the metric %s: %w", id, txErr)
			}

			if txErr = checkMetric(ctx, tx, &current.HealthMetric, &req); txErr != nil {
				return txErr
			}

			entity := current.HealthMetric
			entity.Key = req.Key

			if entity.QuestionID != req.QuestionID {
				entity.QuestionID = req.QuestionID
				entity.LinkedAt = h.now()
			}

			txErr = metrics.Update(ctx, &entity, precondition.IfMatchFromContext(ctx))
			if txErr != nil {
				return fmt.Errorf("storing the metric %s: %w", id, txErr)
			}

			row, txErr = metrics.GetByID(ctx, id)
			if txErr != nil {
				return fmt.Errorf("reading the metric %s: %w", id, txErr)
			}

			return nil
		},
	)
	if h.refused(w, r, "failed to replace the metric", err) {
		return
	}

	answer(w, r, http.StatusOK, row.UpdatedAt, newHealthMetricResponse(row, h.now()))
}

// Delete handles DELETE /health/metrics/{id}. The values stay on the question.
func (h *HealthHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	err := inTx(
		r.Context(),
		h.db,
		"deleting the metric",
		func(ctx context.Context, tx *sqlx.Tx) error {
			return repository.NewHealthMetric(tx).
				Delete(ctx, id, precondition.IfMatchFromContext(ctx))
		},
	)
	if err != nil {
		failWrite(w, r, h.logger, "failed to delete the metric", err)

		return
	}

	render.NoContent(w, r)
}

// refused writes the answer of a failed write of a metric, and reports whether one
// failed.
func (h *HealthHandler) refused(
	w http.ResponseWriter,
	r *http.Request,
	message string,
	err error,
) bool {
	var refusal *metricRefusedError

	switch {
	case err == nil:
		return false
	case errors.As(err, &refusal):
		writeField(w, r, refusal.pointer, refusal.detail)
	case errors.Is(err, errs.ErrMetricKeyTaken):
		writeField(w, r, pointerKey, detailKeyTaken)
	case errors.Is(err, errs.ErrMetricQuestionFed):
		writeField(w, r, pointerQuestionID, "is fed by another metric")
	default:
		failWrite(w, r, h.logger, message, err)
	}

	return true
}

// checkMetric refuses the key of another metric, and a question that is unknown, no
// number, archived, asked by a check-in, or fed by another metric. current is nil for
// a new metric.
func checkMetric(
	ctx context.Context,
	tx *sqlx.Tx,
	current *model.HealthMetric,
	req *metricRequest,
) error {
	metrics := repository.NewHealthMetric(tx)

	holder, err := metrics.IDOfKey(ctx, req.Key)
	if err != nil {
		return fmt.Errorf("reading the metric of the key: %w", err)
	}

	if holder != "" && (current == nil || holder != current.ID) {
		return &metricRefusedError{pointer: pointerKey, detail: detailKeyTaken}
	}

	if current != nil && current.QuestionID == req.QuestionID {
		return nil
	}

	if err = checkQuestion(ctx, tx, req.QuestionID); err != nil {
		return err
	}

	feeder, err := metrics.KeyOf(ctx, req.QuestionID)
	if err != nil {
		return fmt.Errorf("reading the metric of the question: %w", err)
	}

	if feeder != "" {
		return &metricRefusedError{
			pointer: pointerQuestionID,
			detail:  "is fed by the metric " + feeder,
		}
	}

	return nil
}

// checkQuestion refuses a question that is unknown, no number, archived, or asked by a
// check-in.
func checkQuestion(ctx context.Context, tx *sqlx.Tx, questionID string) error {
	refuse := func(detail string) error {
		return &metricRefusedError{pointer: pointerQuestionID, detail: detail}
	}

	question, err := repository.NewQuestion(tx).GetByID(ctx, questionID)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return refuse(detailNoQuestion)
	case err != nil:
		return fmt.Errorf("reading the question %s: %w", questionID, err)
	case question.Type != model.QuestionTypeNumber:
		return refuse("names a question that is not a number")
	case question.ArchivedAt != nil:
		return refuse("names an archived question")
	}

	name, err := repository.NewCheckin(tx).NameAsking(ctx, questionID)
	if err != nil {
		return fmt.Errorf("reading the check-ins of the question: %w", err)
	}

	if name != "" {
		return refuse("is asked by the check-in " + name)
	}

	return nil
}
