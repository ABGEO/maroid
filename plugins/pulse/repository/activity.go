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

// eventDays lists one row for each event of the person with its local day and its
// source. Each event takes the day on which the calendar places it: a round and a
// Swarm check-in in :zone, a flight on its date, and a Health value on its date.
const eventDays = `
	SELECT CAST(r.occurrence_at AT TIME ZONE :zone AS date) AS day, 'telegram' AS source
	FROM rounds r
	WHERE EXISTS (SELECT 1 FROM prompts p JOIN question_values v ON v.prompt_id = p.id
	              WHERE p.round_id = r.id)
	UNION ALL
	SELECT CAST(s.occurred_at AT TIME ZONE :zone AS date), 'swarm' FROM swarm_checkins s
	UNION ALL
	SELECT f.flown_on, 'jetlovers' FROM jetlovers_flights f
	UNION ALL
	SELECT CAST(v.occurred_at AT TIME ZONE 'UTC' AS date), 'apple_health'
	FROM question_values v WHERE v.source = 'apple_health'`

// ActivityRepository defines the data access contract for the counts of events.
type ActivityRepository interface {
	Days(
		ctx context.Context,
		from, to time.Time,
		zone *time.Location,
		seek page.Seek,
	) ([]model.ActivityDay, error)
	FirstDay(ctx context.Context, zone *time.Location) (*string, error)
}

var _ ActivityRepository = (*Activity)(nil)

// Activity is the repository of the counts of events of each day.
type Activity struct {
	tx *sqlx.Tx
}

// NewActivity creates an Activity bound to the transaction.
func NewActivity(tx *sqlx.Tx) *Activity {
	return &Activity{tx: tx}
}

// Days answers one page of the days from the day from to the day to, both included,
// each with the count of events of each source.
func (r *Activity) Days(
	ctx context.Context,
	from time.Time,
	to time.Time,
	zone *time.Location,
	seek page.Seek,
) ([]model.ActivityDay, error) {
	condition, order := dayKeyset(seek, "day")

	var days []model.ActivityDay

	err := selectNamed(ctx, r.tx, &days, `
		SELECT to_char(day, 'YYYY-MM-DD') AS day, jsonb_object_agg(source, count) AS counts
		FROM (
			SELECT day, source, count(*) AS count
			FROM (`+eventDays+`) e
			WHERE day BETWEEN CAST(:from AS date) AND CAST(:to AS date)
			GROUP BY day, source
		) d
		WHERE `+condition+`
		GROUP BY day
		ORDER BY `+order+`
		LIMIT :limit;`,
		map[string]any{
			paramZone:     zone.String(),
			paramFrom:     from.Format(time.DateOnly),
			"to":          to.Format(time.DateOnly),
			paramBoundary: nullable(seek.Boundary),
			paramLimit:    seek.Limit,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("counting the events by day: %w", err)
	}

	if seek.Direction == page.DirectionBackward {
		slices.Reverse(days)
	}

	return days, nil
}

// FirstDay answers the first day with an event of the person, or nil when the person
// holds no event.
func (r *Activity) FirstDay(ctx context.Context, zone *time.Location) (*string, error) {
	var first *string

	err := getNamed(ctx, r.tx, &first,
		`SELECT to_char(min(day), 'YYYY-MM-DD') FROM (`+eventDays+`) e;`,
		map[string]any{paramZone: zone.String()},
	)
	if err != nil {
		return nil, fmt.Errorf("reading the first day of the events: %w", err)
	}

	return first, nil
}
