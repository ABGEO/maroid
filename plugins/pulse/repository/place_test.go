package repository_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

// ninaLookup gives Nina a location value with a recorded place and day weather.
const ninaLookup = `
WITH question AS (
    INSERT INTO questions (type, prompt) VALUES ('location', 'Where are you?') RETURNING id
), value_row AS (
    INSERT INTO question_values (question_id, type, occurred_at, answered_at, source, latitude, longitude)
    SELECT id, 'location', '2026-11-24T18:00:00Z', '2026-11-24T18:02:00Z', 'telegram', 41.7151, 44.8271
    FROM question RETURNING id
), place AS (
    INSERT INTO places (cell_lat, cell_lng, found, city, region, country, country_code)
    VALUES (41.72, 44.83, true, 'Tbilisi', 'Tbilisi', 'Georgia', 'GE') RETURNING id
), weather AS (
    INSERT INTO day_weathers (
        cell_lat, cell_lng, local_date, temperature_max, temperature_min, temperature_mean,
        precipitation_mm, snowfall_cm, sunshine_hours, wind_speed_max_kmh, condition
    )
    VALUES (41.72, 44.83, '2026-11-24', 12.1, 4.3, 8.0, 3.2, 0, 5.0, 14.4, 'rain') RETURNING id
)
INSERT INTO location_lookups (
    value_id, cell_lat, cell_lng, zone, local_date,
    place_state, place_id, place_next_at, weather_state, weather_id, weather_next_at
)
SELECT value_row.id, 41.72, 44.83, 'Asia/Tbilisi', '2026-11-24',
       'done', place.id, now(), 'done', weather.id, now()
FROM value_row, place, weather;`

// PULSE-SC-069: A recorded lookup and a place refuse a change, and Beka reads no
// place, no day weather, and no lookup of Nina.
func TestARecordedPlaceNeverChanges(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)
	pulsetest.Exec(t, database, nina, ninaLookup)

	updates := []string{
		`UPDATE location_lookups SET place_state = 'pending', place_id = NULL`,
		`UPDATE location_lookups SET weather_state = 'unknown', weather_id = NULL`,
		`UPDATE places SET city = 'Mtskheta'`,
		`UPDATE day_weathers SET condition = 'clear'`,
	}

	for _, update := range updates {
		assertCheckViolation(t, database, update)
	}

	assert.Equal(t, 1, count(
		t,
		database,
		nina,
		`SELECT count(*) FROM location_lookups WHERE place_state = 'done' AND weather_state = 'done'`,
	))
	assert.Equal(
		t,
		1,
		count(t, database, nina, `SELECT count(*) FROM places WHERE city = 'Tbilisi'`),
	)

	for _, table := range []string{"places", "day_weathers", "location_lookups"} {
		query := `SELECT count(*) FROM ` + table
		assert.Equal(t, 1, count(t, database, nina, query), table)
		assert.Equal(t, 0, count(t, database, beka, query), table)
	}
}

func assertCheckViolation(t *testing.T, database pluginapi.PluginDB, statement string) {
	t.Helper()

	err := database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		_, err := tx.Exec(statement)

		return err //nolint:wrapcheck // the test reads the code of the database error.
	})

	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr, statement)
	assert.Equal(t, checkViolation, pgErr.Code, statement)
}
