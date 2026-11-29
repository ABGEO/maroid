package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	paramNow = "now"

	halfPlace   = "place"
	halfWeather = "weather"

	lookupColumns = `id, value_id, ` + cellColumns + `, zone, local_date,
	       place_state, place_id, place_failures, place_failed_since, place_next_at,
	       weather_state, weather_id, weather_failures, weather_failed_since, weather_next_at,
	       created_at, updated_at`
)

// LookupRepository defines the data access contract for Lookup entities.
type LookupRepository interface {
	ListUnadopted(ctx context.Context, limit int) ([]model.Value, error)
	Insert(ctx context.Context, entity *model.Lookup) error
	ListDuePlaces(ctx context.Context, now time.Time, limit int) ([]model.Lookup, error)
	ListDueWeathers(ctx context.Context, now time.Time, limit int) ([]model.Lookup, error)
	SetPlace(ctx context.Context, id string, placeID string) error
	SetWeather(ctx context.Context, id string, weatherID string) error
	FailPlace(ctx context.Context, id string, now time.Time) (*model.Lookup, error)
	FailWeather(ctx context.Context, id string, now time.Time) (*model.Lookup, error)
}

// Lookup reads and writes the lookups of the location values of the acting user.
type Lookup struct {
	tx *sqlx.Tx
}

var _ LookupRepository = (*Lookup)(nil)

// NewLookup creates a Lookup repository over the transaction.
func NewLookup(tx *sqlx.Tx) *Lookup {
	return &Lookup{tx: tx}
}

// ListUnadopted answers the location values that have no lookup, oldest first. Each
// value holds its identifier, its occurrence, and its coordinate.
func (r *Lookup) ListUnadopted(ctx context.Context, limit int) ([]model.Value, error) {
	var entities []model.Value

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT v.id, v.occurred_at, v.latitude, v.longitude
		FROM question_values v
		WHERE v.type = 'location'
		  AND NOT EXISTS (SELECT 1 FROM location_lookups l WHERE l.value_id = v.id)
		ORDER BY v.occurred_at, v.id
		LIMIT :limit;`,
		map[string]any{paramLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("listing the unadopted Values: %w", err)
	}

	return entities, nil
}

// Insert stores the lookup of a value that has none, and does nothing for a value
// that another run adopted first.
func (r *Lookup) Insert(ctx context.Context, entity *model.Lookup) error {
	_, err := execNamed(ctx, r.tx, `
		INSERT INTO location_lookups (
			value_id, cell_lat, cell_lng, zone, local_date,
			place_state, place_next_at, weather_state, weather_next_at
		)
		VALUES (
			:value_id, :cell_lat, :cell_lng, :zone, CAST(:local_date AS date),
			:place_state, :place_next_at, :weather_state, :weather_next_at
		)
		ON CONFLICT ON CONSTRAINT location_lookups_value_key DO NOTHING;`,
		map[string]any{
			"value_id":        entity.ValueID,
			paramCellLat:      entity.Latitude,
			paramCellLng:      entity.Longitude,
			paramZone:         entity.Zone,
			paramLocalDate:    entity.LocalDate.Format(time.DateOnly),
			"place_state":     entity.PlaceState,
			"place_next_at":   entity.PlaceNextAt,
			"weather_state":   entity.WeatherState,
			"weather_next_at": entity.WeatherNextAt,
		})
	if err != nil {
		return fmt.Errorf("inserting Lookup: %w", err)
	}

	return nil
}

// ListDuePlaces answers the lookups whose place waits and is due at the moment,
// oldest first.
func (r *Lookup) ListDuePlaces(
	ctx context.Context,
	now time.Time,
	limit int,
) ([]model.Lookup, error) {
	return r.listDue(ctx, halfPlace, now, limit)
}

// ListDueWeathers answers the lookups whose day weather waits and is due at the
// moment, oldest first.
func (r *Lookup) ListDueWeathers(
	ctx context.Context,
	now time.Time,
	limit int,
) ([]model.Lookup, error) {
	return r.listDue(ctx, halfWeather, now, limit)
}

// SetPlace records the place of the lookup.
func (r *Lookup) SetPlace(ctx context.Context, id string, placeID string) error {
	return r.set(ctx, halfPlace, id, placeID)
}

// SetWeather records the day weather of the lookup.
func (r *Lookup) SetWeather(ctx context.Context, id string, weatherID string) error {
	return r.set(ctx, halfWeather, id, weatherID)
}

// FailPlace records a failed place lookup and answers the lookup after it.
func (r *Lookup) FailPlace(ctx context.Context, id string, now time.Time) (*model.Lookup, error) {
	return r.fail(ctx, halfPlace, id, now)
}

// FailWeather records a failed weather lookup and answers the lookup after it.
func (r *Lookup) FailWeather(ctx context.Context, id string, now time.Time) (*model.Lookup, error) {
	return r.fail(ctx, halfWeather, id, now)
}

func (r *Lookup) listDue(
	ctx context.Context,
	half string,
	now time.Time,
	limit int,
) ([]model.Lookup, error) {
	var entities []model.Lookup

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+lookupColumns+` FROM location_lookups
		WHERE `+half+`_state = 'pending' AND `+half+`_next_at <= :now
		ORDER BY `+half+`_next_at, id
		LIMIT :limit;`,
		map[string]any{paramNow: now, paramLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("listing the Lookups with a due %s: %w", half, err)
	}

	return entities, nil
}

func (r *Lookup) set(ctx context.Context, half string, id string, recordID string) error {
	return setHalf(ctx, r.tx, "location_lookups", half, id, recordID)
}

func (r *Lookup) fail(
	ctx context.Context,
	half string,
	id string,
	now time.Time,
) (*model.Lookup, error) {
	var entity model.Lookup

	if err := failHalf(
		ctx,
		r.tx,
		"location_lookups",
		half,
		id,
		now,
		lookupColumns,
		&entity,
	); err != nil {
		return nil, err
	}

	return &entity, nil
}

// setHalf records the place or the day weather of a lookup of the table.
func setHalf(
	ctx context.Context,
	tx *sqlx.Tx,
	table string,
	half string,
	id string,
	recordID string,
) error {
	_, err := execNamed(ctx, tx, `
		UPDATE `+table+` SET `+half+`_state = 'done', `+half+`_id = :record_id
		WHERE id = :id AND `+half+`_state = 'pending';`,
		map[string]any{paramID: id, "record_id": recordID})
	if err != nil {
		return fmt.Errorf("recording the %s of the lookup: %w", half, err)
	}

	return nil
}

// failHalf doubles the wait from 1 hour up to 24 hours. The first failure that comes 7
// days or more after the first one stops the half as unknown. It reads the lookup
// after it into dest.
func failHalf(
	ctx context.Context,
	tx *sqlx.Tx,
	table string,
	half string,
	id string,
	now time.Time,
	columns string,
	dest any,
) error {
	err := getNamed(ctx, tx, dest, `
		UPDATE `+table+` SET
				`+half+`_failures = `+half+`_failures + 1,
				`+half+`_failed_since = COALESCE(`+half+`_failed_since, CAST(:now AS timestamptz)),
				`+half+`_state = CASE
					WHEN CAST(:now AS timestamptz)
					     - COALESCE(`+half+`_failed_since, CAST(:now AS timestamptz))
					     >= interval '7 days' THEN 'unknown'
					ELSE 'pending' END,
				`+half+`_next_at = CAST(:now AS timestamptz)
					+ least(power(2, `+half+`_failures) * interval '1 hour', interval '24 hours')
		WHERE id = :id AND `+half+`_state = 'pending'
		RETURNING `+columns+`;`,
		map[string]any{paramID: id, paramNow: now})
	if err != nil {
		return fmt.Errorf("recording a failed %s of the lookup: %w", half, err)
	}

	return nil
}
