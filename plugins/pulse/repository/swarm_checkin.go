package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	// swarmItemColumns reads the place from the venue, so the place is known when the
	// venue names one part of it.
	swarmItemColumns = `c.id, c.occurred_at, c.offset_minutes, c.shout,
	v.name AS venue_name, k.name AS category, v.latitude, v.longitude,
	CAST('done' AS text) AS place_state,
	num_nonnulls(v.city, v.region, v.country, v.country_code) > 0 AS place_found,
	v.city, v.region, v.country, v.country_code,
	l.weather_state, w.local_date AS weather_date, w.condition,
	CAST(w.temperature_max AS float8) AS temperature_max,
	CAST(w.temperature_min AS float8) AS temperature_min,
	CAST(w.temperature_mean AS float8) AS temperature_mean,
	CAST(w.precipitation_mm AS float8) AS precipitation_mm,
	CAST(w.snowfall_cm AS float8) AS snowfall_cm,
	CAST(w.sunshine_hours AS float8) AS sunshine_hours,
	CAST(w.wind_speed_max_kmh AS float8) AS wind_speed_max_kmh`

	swarmItemSource = `swarm_checkins c
	JOIN swarm_venues v ON v.id = c.venue_id
	LEFT JOIN swarm_categories k ON k.swarm_id = v.category_id
	LEFT JOIN swarm_lookups l ON l.checkin_id = c.id
	LEFT JOIN day_weathers w ON w.id = l.weather_id`
)

// SwarmCheckinRepository defines the data access contract for SwarmCheckin entities.
type SwarmCheckinRepository interface {
	Store(ctx context.Context, checkins []model.SwarmCheckin) (int, error)
	Latest(ctx context.Context) (*time.Time, error)
	List(ctx context.Context, seek page.Seek) ([]model.SwarmItem, error)
	ListRange(ctx context.Context, from, to time.Time, limit int) ([]model.SwarmItem, error)
	HasAny(ctx context.Context) (bool, error)
}

// SwarmCheckin reads and writes the Swarm check-ins of the acting user, with their
// venues and the shared categories. It never changes a Swarm check-in.
type SwarmCheckin struct {
	tx *sqlx.Tx
}

var _ SwarmCheckinRepository = (*SwarmCheckin)(nil)

// NewSwarmCheckin creates a SwarmCheckin repository over the transaction.
func NewSwarmCheckin(tx *sqlx.Tx) *SwarmCheckin {
	return &SwarmCheckin{tx: tx}
}

// Store writes the categories, then the venues, then the Swarm check-ins, and answers
// the count of Swarm check-ins that it recorded. A venue and a category take the
// latest read.
//
// PULSE-INV-010: a Swarm check-in that the person holds records nothing.
func (r *SwarmCheckin) Store(ctx context.Context, checkins []model.SwarmCheckin) (int, error) {
	recorded := 0

	for i := range checkins {
		checkin := &checkins[i]

		if checkin.Venue.Category != nil {
			if err := r.storeCategory(ctx, checkin.Venue.Category); err != nil {
				return 0, err
			}
		}

		if err := r.storeVenue(ctx, &checkin.Venue); err != nil {
			return 0, err
		}

		affected, err := execNamed(ctx, r.tx, `
			INSERT INTO swarm_checkins (swarm_id, venue_id, occurred_at, offset_minutes, shout)
			VALUES (:swarm_id, :venue_id, :occurred_at, :offset_minutes, :shout)
			ON CONFLICT ON CONSTRAINT swarm_checkins_swarm_key DO NOTHING;`,
			map[string]any{
				"swarm_id":       checkin.SwarmID,
				"venue_id":       checkin.Venue.ID,
				"occurred_at":    checkin.OccurredAt,
				"offset_minutes": checkin.OffsetMinutes,
				"shout":          checkin.Shout,
			})
		if err != nil {
			return 0, fmt.Errorf("inserting SwarmCheckin: %w", err)
		}

		recorded += int(affected)
	}

	return recorded, nil
}

// Latest answers the moment of the newest Swarm check-in, or nil when the person holds
// none.
func (r *SwarmCheckin) Latest(ctx context.Context) (*time.Time, error) {
	var latest *time.Time

	if err := getNamed(ctx, r.tx, &latest,
		"SELECT max(occurred_at) FROM swarm_checkins;", map[string]any{}); err != nil {
		return nil, fmt.Errorf("reading the latest SwarmCheckin: %w", err)
	}

	return latest, nil
}

// List answers one page of the Swarm check-ins, newest first.
func (r *SwarmCheckin) List(ctx context.Context, seek page.Seek) ([]model.SwarmItem, error) {
	condition, order := everyRow, "c.occurred_at DESC, c.id DESC"

	const boundary = "(SELECT b.occurred_at, b.id FROM swarm_checkins b WHERE b.id = CAST(:boundary AS uuid))"

	switch {
	case seek.Direction == page.DirectionBackward:
		condition, order = "(c.occurred_at, c.id) > "+boundary, "c.occurred_at, c.id"
	case seek.Boundary != "":
		condition = "(c.occurred_at, c.id) < " + boundary
	}

	var entities []model.SwarmItem

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+swarmItemColumns+` FROM `+swarmItemSource+`
		WHERE `+condition+`
		ORDER BY `+order+` LIMIT :limit;`,
		map[string]any{paramBoundary: nullable(seek.Boundary), paramLimit: seek.Limit},
	)
	if err != nil {
		return nil, fmt.Errorf("listing SwarmCheckins: %w", err)
	}

	if seek.Direction == page.DirectionBackward {
		slices.Reverse(entities)
	}

	return entities, nil
}

// ListRange answers at most limit Swarm check-ins from the moment from, before the
// moment to, newest first.
func (r *SwarmCheckin) ListRange(
	ctx context.Context,
	from time.Time,
	to time.Time,
	limit int,
) ([]model.SwarmItem, error) {
	var entities []model.SwarmItem

	err := selectNamed(ctx, r.tx, &entities, `
		SELECT `+swarmItemColumns+` FROM `+swarmItemSource+`
		WHERE c.occurred_at >= :from AND c.occurred_at < :to
		ORDER BY c.occurred_at DESC, c.id DESC
		LIMIT :limit;`,
		map[string]any{paramFrom: from, "to": to, paramLimit: limit},
	)
	if err != nil {
		return nil, fmt.Errorf("listing the SwarmCheckins of the range: %w", err)
	}

	return entities, nil
}

// HasAny reports whether the person holds a Swarm check-in.
func (r *SwarmCheckin) HasAny(ctx context.Context) (bool, error) {
	var found bool

	if err := getNamed(ctx, r.tx, &found,
		"SELECT EXISTS (SELECT 1 FROM swarm_checkins);", map[string]any{}); err != nil {
		return false, fmt.Errorf("finding a SwarmCheckin: %w", err)
	}

	return found, nil
}

func (r *SwarmCheckin) storeCategory(ctx context.Context, category *model.SwarmCategory) error {
	_, err := execNamed(ctx, r.tx, `
		INSERT INTO swarm_categories (
			swarm_id, code, name, plural_name, short_name, icon_prefix, icon_suffix
		)
		VALUES (
			:swarm_id, :code, :name, :plural_name, :short_name, :icon_prefix, :icon_suffix
		)
		ON CONFLICT ON CONSTRAINT swarm_categories_swarm_key DO UPDATE
		SET code = EXCLUDED.code, name = EXCLUDED.name, plural_name = EXCLUDED.plural_name,
		    short_name = EXCLUDED.short_name, icon_prefix = EXCLUDED.icon_prefix,
		    icon_suffix = EXCLUDED.icon_suffix
		WHERE (swarm_categories.code, swarm_categories.name, swarm_categories.plural_name,
		       swarm_categories.short_name, swarm_categories.icon_prefix,
		       swarm_categories.icon_suffix)
		      IS DISTINCT FROM
		      (EXCLUDED.code, EXCLUDED.name, EXCLUDED.plural_name, EXCLUDED.short_name,
		       EXCLUDED.icon_prefix, EXCLUDED.icon_suffix);`,
		category)
	if err != nil {
		return fmt.Errorf("storing SwarmCategory: %w", err)
	}

	return nil
}

func (r *SwarmCheckin) storeVenue(ctx context.Context, venue *model.SwarmVenue) error {
	var categoryID *string
	if venue.Category != nil {
		categoryID = &venue.Category.SwarmID
	}

	err := getNamed(ctx, r.tx, &venue.ID, `
		INSERT INTO swarm_venues (
			swarm_id, name, category_id, latitude, longitude, city, region, country, country_code
		)
		VALUES (
			:swarm_id, :name, :category_id, :latitude, :longitude,
			:city, :region, :country, :country_code
		)
		ON CONFLICT ON CONSTRAINT swarm_venues_swarm_key DO UPDATE
		SET name = EXCLUDED.name, category_id = EXCLUDED.category_id,
		    latitude = EXCLUDED.latitude, longitude = EXCLUDED.longitude,
		    city = EXCLUDED.city, region = EXCLUDED.region, country = EXCLUDED.country,
		    country_code = EXCLUDED.country_code
		RETURNING id;`,
		map[string]any{
			"swarm_id":     venue.SwarmID,
			"name":         venue.Name,
			"category_id":  categoryID,
			"latitude":     venue.Latitude,
			"longitude":    venue.Longitude,
			"city":         venue.City,
			"region":       venue.Region,
			"country":      venue.Country,
			"country_code": venue.CountryCode,
		})
	if err != nil {
		return fmt.Errorf("storing SwarmVenue: %w", err)
	}

	return nil
}
