package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	swarmLookupsTable = "swarm_lookups"

	swarmLookupColumns = `id, checkin_id, ` + cellColumns + `, zone, local_date,
	       weather_state, weather_id, weather_failures, weather_failed_since, weather_next_at,
	       created_at, updated_at`
)

// SwarmLookupRepository defines the data access contract for SwarmLookup entities.
type SwarmLookupRepository interface {
	ListUnadopted(ctx context.Context, limit int) ([]model.SwarmCheckin, error)
	Insert(ctx context.Context, entity *model.SwarmLookup) error
	ListDue(ctx context.Context, now time.Time, limit int) ([]model.SwarmLookup, error)
	SetWeather(ctx context.Context, id string, weatherID string) error
	FailWeather(ctx context.Context, id string, now time.Time) (*model.SwarmLookup, error)
}

// SwarmLookup reads and writes the day weather lookups of the Swarm check-ins of the
// acting user.
type SwarmLookup struct {
	tx *sqlx.Tx
}

var _ SwarmLookupRepository = (*SwarmLookup)(nil)

// NewSwarmLookup creates a SwarmLookup repository over the transaction.
func NewSwarmLookup(tx *sqlx.Tx) *SwarmLookup {
	return &SwarmLookup{tx: tx}
}

type unadoptedCheckin struct {
	model.SwarmCheckin

	Latitude  float64 `db:"latitude"`
	Longitude float64 `db:"longitude"`
}

// ListUnadopted answers the Swarm check-ins that have no lookup, oldest first. Each
// holds its moment, its offset, and the coordinate of its venue.
func (r *SwarmLookup) ListUnadopted(ctx context.Context, limit int) ([]model.SwarmCheckin, error) {
	var rows []unadoptedCheckin

	err := selectNamed(ctx, r.tx, &rows, `
		SELECT c.id, c.swarm_id, c.occurred_at, c.offset_minutes, c.shout,
		       v.latitude, v.longitude
		FROM swarm_checkins c
		JOIN swarm_venues v ON v.id = c.venue_id
		WHERE NOT EXISTS (SELECT 1 FROM swarm_lookups l WHERE l.checkin_id = c.id)
		ORDER BY c.occurred_at, c.id
		LIMIT :limit;`,
		map[string]any{paramLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("listing the unadopted SwarmCheckins: %w", err)
	}

	checkins := make([]model.SwarmCheckin, len(rows))
	for i, row := range rows {
		checkins[i] = row.SwarmCheckin
		checkins[i].Venue.Latitude = row.Latitude
		checkins[i].Venue.Longitude = row.Longitude
	}

	return checkins, nil
}

// Insert stores the lookup of a Swarm check-in that has none, and does nothing for one
// that another run adopted first.
func (r *SwarmLookup) Insert(ctx context.Context, entity *model.SwarmLookup) error {
	_, err := execNamed(ctx, r.tx, `
		INSERT INTO swarm_lookups (
			checkin_id, cell_lat, cell_lng, zone, local_date, weather_state, weather_next_at
		)
		VALUES (
			:checkin_id, :cell_lat, :cell_lng, :zone, CAST(:local_date AS date),
			:weather_state, :weather_next_at
		)
		ON CONFLICT ON CONSTRAINT swarm_lookups_checkin_key DO NOTHING;`,
		map[string]any{
			"checkin_id":      entity.CheckinID,
			paramCellLat:      entity.Latitude,
			paramCellLng:      entity.Longitude,
			paramZone:         entity.Zone,
			paramLocalDate:    entity.LocalDate.Format(time.DateOnly),
			"weather_state":   entity.WeatherState,
			"weather_next_at": entity.WeatherNextAt,
		})
	if err != nil {
		return fmt.Errorf("inserting SwarmLookup: %w", err)
	}

	return nil
}

// ListDue answers the lookups whose day weather waits and is due at the moment, oldest
// first.
func (r *SwarmLookup) ListDue(
	ctx context.Context,
	now time.Time,
	limit int,
) ([]model.SwarmLookup, error) {
	var entities []model.SwarmLookup

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+swarmLookupColumns+` FROM swarm_lookups
		WHERE weather_state = 'pending' AND weather_next_at <= :now
		ORDER BY weather_next_at, id
		LIMIT :limit;`,
		map[string]any{paramNow: now, paramLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("listing the due SwarmLookups: %w", err)
	}

	return entities, nil
}

// SetWeather records the day weather of the lookup.
func (r *SwarmLookup) SetWeather(ctx context.Context, id string, weatherID string) error {
	return setHalf(ctx, r.tx, swarmLookupsTable, halfWeather, id, weatherID)
}

// FailWeather records a failed weather lookup and answers the lookup after it.
func (r *SwarmLookup) FailWeather(
	ctx context.Context,
	id string,
	now time.Time,
) (*model.SwarmLookup, error) {
	var entity model.SwarmLookup

	err := failHalf(ctx, r.tx, swarmLookupsTable, halfWeather, id, now, swarmLookupColumns, &entity)
	if err != nil {
		return nil, err
	}

	return &entity, nil
}
