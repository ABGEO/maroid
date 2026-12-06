package repository

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	valuePromptConstraint = "question_values_prompt_key"
	paramSource           = "source"
)

// ValueRepository defines the data access contract for Value entities.
type ValueRepository interface {
	Insert(ctx context.Context, entity *model.Value) error
	List(
		ctx context.Context,
		questionID string,
		from, to time.Time,
		seek page.Seek,
	) ([]model.Mapped, error)
	Latest(ctx context.Context, questionIDs []string) ([]model.Value, error)
	Days(
		ctx context.Context,
		questionID string,
		from, to time.Time,
		zone *time.Location,
		seek page.Seek,
	) ([]model.Day, error)
	ListOfPrompts(ctx context.Context, promptIDs []string) ([]model.Value, error)
	ListLocations(ctx context.Context, from, to time.Time, limit int) ([]model.Mapped, error)
	DeleteOfPrompt(ctx context.Context, promptID string) error
	StoreHealth(ctx context.Context, items []model.HealthItem, now time.Time) error
	ListHealthRange(ctx context.Context, from, to time.Time, limit int) ([]model.HealthEvent, error)
	HasHealth(ctx context.Context) (bool, error)
}

// Value reads and writes the values of the acting user. A new answer to a prompt
// deletes the old value and inserts another. A Health value of the same date replaces
// its number in place.
type Value struct {
	tx *sqlx.Tx
}

var _ ValueRepository = (*Value)(nil)

// NewValue creates a Value repository over the transaction.
func NewValue(tx *sqlx.Tx) *Value {
	return &Value{tx: tx}
}

// Insert stores a new value and refreshes the entity with the stored values. A
// prompt that already holds a value answers errs.ErrPromptAnswered.
func (r *Value) Insert(ctx context.Context, entity *model.Value) error {
	query := `
		INSERT INTO question_values (
			question_id, type, occurred_at, answered_at, source, prompt_id,
			number_value, boolean_value, choice_id, text_value, latitude, longitude
		)
		VALUES (
			:question_id, :type, :occurred_at, :answered_at, :source, :prompt_id,
			:number_value, :boolean_value, :choice_id, :text_value, :latitude, :longitude
		)
		RETURNING id, created_at, updated_at;
	`

	err := getNamed(ctx, r.tx, entity, query, entity)
	if isUniqueViolation(err, valuePromptConstraint) {
		return errs.ErrPromptAnswered
	}

	if err != nil {
		return fmt.Errorf("inserting Value: %w", err)
	}

	return nil
}

// valueDay is the day of a value. A Health value holds 00:00 UTC of its date, which
// stays its day in every zone. Any other value falls on its local day in :zone.
const valueDay = `CASE WHEN v.source = 'apple_health'
	THEN CAST(v.occurred_at AT TIME ZONE 'UTC' AS date)
	ELSE CAST(v.occurred_at AT TIME ZONE :zone AS date) END`

const (
	valueColumns = `v.id, v.question_id, v.type, v.occurred_at, v.answered_at, v.source,
	v.prompt_id, CAST(v.number_value AS float8) AS number_value, v.boolean_value, v.choice_id,
	v.text_value, v.latitude, v.longitude, v.created_at, v.updated_at,
	l.place_state, p.found AS place_found, p.city, p.region, p.country, p.country_code,
	l.weather_state, w.local_date AS weather_date, w.condition,
	CAST(w.temperature_max AS float8) AS temperature_max,
	CAST(w.temperature_min AS float8) AS temperature_min,
	CAST(w.temperature_mean AS float8) AS temperature_mean,
	CAST(w.precipitation_mm AS float8) AS precipitation_mm,
	CAST(w.snowfall_cm AS float8) AS snowfall_cm,
	CAST(w.sunshine_hours AS float8) AS sunshine_hours,
	CAST(w.wind_speed_max_kmh AS float8) AS wind_speed_max_kmh`

	// valueSource joins each value to the place and the day weather of its lookup.
	valueSource = `question_values v
	LEFT JOIN location_lookups l ON l.value_id = v.id
	LEFT JOIN places p ON p.id = l.place_id
	LEFT JOIN day_weathers w ON w.id = l.weather_id`
)

// List answers one page of the values of the question whose day falls from the local
// midnight from to before the local midnight to, newest first.
func (r *Value) List(
	ctx context.Context,
	questionID string,
	from time.Time,
	to time.Time,
	seek page.Seek,
) ([]model.Mapped, error) {
	condition, order := everyRow, "v.occurred_at DESC, v.id DESC"

	const boundary = "(SELECT b.occurred_at, b.id FROM question_values b WHERE b.id = CAST(:boundary AS uuid))"

	switch {
	case seek.Direction == page.DirectionBackward:
		condition, order = "(v.occurred_at, v.id) > "+boundary, "v.occurred_at, v.id"
	case seek.Boundary != "":
		condition = "(v.occurred_at, v.id) < " + boundary
	}

	var entities []model.Mapped

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+valueColumns+`, rd.id AS round_id, rd.checkin_name
		FROM `+valueSource+`
		LEFT JOIN prompts pr ON pr.id = v.prompt_id
		LEFT JOIN rounds rd ON rd.id = pr.round_id
		WHERE v.question_id = :question_id
		  AND `+valueDay+` BETWEEN CAST(:from AS date) AND CAST(:last AS date)
		  AND `+condition+`
		ORDER BY `+order+` LIMIT :limit;`,
		map[string]any{
			paramQuestionID: questionID,
			paramZone:       from.Location().String(),
			paramFrom:       from.Format(time.DateOnly),
			"last":          to.AddDate(0, 0, -1).Format(time.DateOnly),
			paramBoundary:   nullable(seek.Boundary),
			paramLimit:      seek.Limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("listing Values: %w", err)
	}

	if seek.Direction == page.DirectionBackward {
		slices.Reverse(entities)
	}

	return entities, nil
}

// Latest answers the newest value of each question that holds one.
func (r *Value) Latest(ctx context.Context, questionIDs []string) ([]model.Value, error) {
	if len(questionIDs) == 0 {
		return nil, nil
	}

	var entities []model.Value

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT DISTINCT ON (v.question_id) `+valueColumns+`
		FROM `+valueSource+`
		WHERE v.question_id IN (:ids)
		ORDER BY v.question_id, v.occurred_at DESC, v.id DESC;`,
		map[string]any{paramIDs: questionIDs},
	)
	if err != nil {
		return nil, fmt.Errorf("reading the latest Values: %w", err)
	}

	return entities, nil
}

// Days answers one page of the values of the question grouped by the local day of
// their occurrence in the zone, from the day from to the day to, both included. A day
// of a choice holds the choice with the most values, and a tie goes to the first.
func (r *Value) Days(
	ctx context.Context,
	questionID string,
	from time.Time,
	to time.Time,
	zone *time.Location,
	seek page.Seek,
) ([]model.Day, error) {
	condition, order := dayKeyset(seek, "d.day")

	var days []model.Day

	err := selectNamed(ctx, r.tx, &days, `
		WITH dated AS (
			SELECT `+valueDay+` AS day, v.number_value, v.boolean_value, v.choice_id
			FROM question_values v
			WHERE v.question_id = :question_id
			  AND `+valueDay+` BETWEEN CAST(:from AS date) AND CAST(:to AS date)
		)
		SELECT to_char(d.day, 'YYYY-MM-DD') AS day,
		       count(*) AS count,
		       CAST(avg(d.number_value) AS float8) AS mean,
		       CAST(min(d.number_value) AS float8) AS min,
		       CAST(max(d.number_value) AS float8) AS max,
		       count(*) FILTER (WHERE d.boolean_value) AS yes_count,
		       (SELECT o.choice_id
		        FROM dated o JOIN choices c ON c.id = o.choice_id
		        WHERE o.day = d.day
		        GROUP BY o.choice_id, c.position
		        ORDER BY count(*) DESC, c.position
		        LIMIT 1) AS choice_id
		FROM dated d
		WHERE `+condition+`
		GROUP BY d.day
		ORDER BY `+order+`
		LIMIT :limit;`,
		map[string]any{
			paramQuestionID: questionID,
			paramZone:       zone.String(),
			paramFrom:       from.Format(time.DateOnly),
			"to":            to.Format(time.DateOnly),
			paramBoundary:   nullable(seek.Boundary),
			paramLimit:      seek.Limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("grouping the Values by day: %w", err)
	}

	if seek.Direction == page.DirectionBackward {
		slices.Reverse(days)
	}

	return days, nil
}

// ListOfPrompts answers the values that the prompts recorded.
func (r *Value) ListOfPrompts(ctx context.Context, promptIDs []string) ([]model.Value, error) {
	if len(promptIDs) == 0 {
		return nil, nil
	}

	var entities []model.Value

	err := selectNamed(ctx, r.tx, &entities,
		"SELECT "+valueColumns+" FROM "+valueSource+" WHERE v.prompt_id IN (:ids);",
		map[string]any{paramIDs: promptIDs})
	if err != nil {
		return nil, fmt.Errorf("listing the Values of Prompts: %w", err)
	}

	return entities, nil
}

// ListLocations answers at most limit location values with an occurrence from the
// moment from, before the moment to, newest first, each with its round.
func (r *Value) ListLocations(
	ctx context.Context,
	from time.Time,
	to time.Time,
	limit int,
) ([]model.Mapped, error) {
	var entities []model.Mapped

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+valueColumns+`, rd.id AS round_id, rd.checkin_name
		FROM `+valueSource+`
		LEFT JOIN prompts pr ON pr.id = v.prompt_id
		LEFT JOIN rounds rd ON rd.id = pr.round_id
		WHERE v.type = 'location' AND v.occurred_at >= :from AND v.occurred_at < :to
		ORDER BY v.occurred_at DESC, v.id DESC
		LIMIT :limit;`,
		map[string]any{paramFrom: from, "to": to, paramLimit: limit},
	)
	if err != nil {
		return nil, fmt.Errorf("listing the location Values: %w", err)
	}

	return entities, nil
}

// DeleteOfPrompt deletes the value that answers the prompt, when one exists.
func (r *Value) DeleteOfPrompt(ctx context.Context, promptID string) error {
	_, err := execNamed(ctx, r.tx, "DELETE FROM question_values WHERE prompt_id = :prompt_id;",
		map[string]any{"prompt_id": promptID})
	if err != nil {
		return fmt.Errorf("deleting the Value of the Prompt: %w", err)
	}

	return nil
}

// StoreHealth writes each item as a Health value at 00:00 UTC of its date. An item for
// a question and a date that hold a Health value replaces its number and its answer
// moment, and keeps its identifier.
func (r *Value) StoreHealth(ctx context.Context, items []model.HealthItem, now time.Time) error {
	questions := make([]string, 0, len(items))
	dates := make([]string, 0, len(items))
	numbers := make([]string, 0, len(items))

	for _, item := range items {
		questions = append(questions, item.QuestionID)
		dates = append(dates, item.Date.Format(time.DateOnly))
		numbers = append(numbers, strconv.FormatFloat(item.Value, 'f', -1, 64))
	}

	_, err := execNamed(ctx, r.tx, `
		INSERT INTO question_values (question_id, type, occurred_at, answered_at, source, number_value)
		SELECT item.question_id, 'number', CAST(item.day AS timestamp) AT TIME ZONE 'UTC',
		       :now, :source, item.number
		FROM unnest(
		         CAST(string_to_array(:questions, ',') AS uuid[]),
		         CAST(string_to_array(:dates, ',') AS date[]),
		         CAST(string_to_array(:numbers, ',') AS numeric[])
		     ) AS item (question_id, day, number)
		ON CONFLICT (user_id, question_id, occurred_at) WHERE source = 'apple_health'
		DO UPDATE SET number_value = EXCLUDED.number_value, answered_at = EXCLUDED.answered_at;`,
		map[string]any{
			"questions": strings.Join(questions, ","),
			"dates":     strings.Join(dates, ","),
			"numbers":   strings.Join(numbers, ","),
			paramNow:    now,
			paramSource: model.SourceAppleHealth,
		},
	)
	if err != nil {
		return fmt.Errorf("storing the Health Values: %w", err)
	}

	return nil
}

// ListHealthRange answers the Health values whose date falls from the date of from to
// the date of to, both included, the latest date first, with the prompt and the config
// of their question.
func (r *Value) ListHealthRange(
	ctx context.Context,
	from time.Time,
	to time.Time,
	limit int,
) ([]model.HealthEvent, error) {
	var entities []model.HealthEvent

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT v.id, v.question_id, v.occurred_at, CAST(v.number_value AS float8) AS number_value,
		       q.prompt, q.config
		FROM question_values v
		JOIN questions q ON q.id = v.question_id
		WHERE v.source = :source
		  AND CAST(v.occurred_at AT TIME ZONE 'UTC' AS date)
		      BETWEEN CAST(:from AS date) AND CAST(:to AS date)
		ORDER BY v.occurred_at DESC, v.id DESC
		LIMIT :limit;`,
		map[string]any{
			paramSource: model.SourceAppleHealth,
			paramFrom:   from.Format(time.DateOnly),
			"to":        to.Format(time.DateOnly),
			paramLimit:  limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("listing the Health Values of the range: %w", err)
	}

	return entities, nil
}

// HasHealth reports whether the person holds a Health value.
func (r *Value) HasHealth(ctx context.Context) (bool, error) {
	var found bool

	err := getNamed(ctx, r.tx, &found,
		"SELECT EXISTS (SELECT 1 FROM question_values WHERE source = :source);",
		map[string]any{paramSource: model.SourceAppleHealth})
	if err != nil {
		return false, fmt.Errorf("reading whether a Health Value exists: %w", err)
	}

	return found, nil
}
