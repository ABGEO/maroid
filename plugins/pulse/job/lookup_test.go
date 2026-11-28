package job_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	vakeLat = 41.7151
	vakeLng = 44.8271
)

// recorded is the place and the day weather of one value, as the tables hold them.
type recorded struct {
	PlaceState   model.LookupState `db:"place_state"`
	WeatherState model.LookupState `db:"weather_state"`
	Found        *bool             `db:"found"`
	City         *string           `db:"city"`
	Region       *string           `db:"region"`
	Country      *string           `db:"country"`
	CountryCode  *string           `db:"country_code"`
	Condition    *model.Condition  `db:"condition"`
	Sunshine     *float64          `db:"sunshine_hours"`
	LocalDate    time.Time         `db:"local_date"`
}

func recordOf(t *testing.T, pulse *pulsetest.Pulse, valueID string) recorded {
	t.Helper()

	var row recorded

	require.NoError(t, pulse.DB.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return tx.Get(&row, `
			SELECT l.place_state, l.weather_state, l.local_date, p.found, p.city, p.region,
			       p.country, p.country_code, w.condition,
			       CAST(w.sunshine_hours AS float8) AS sunshine_hours
			FROM location_lookups l
			LEFT JOIN places p ON p.id = l.place_id
			LEFT JOIN day_weathers w ON w.id = l.weather_id
			WHERE l.value_id = $1`, valueID)
	}))

	return row
}

func lookups(t *testing.T, pulse *pulsetest.Pulse) int {
	t.Helper()

	return pulsetest.Count(t, pulse.DB, nina, "SELECT count(*) FROM location_lookups")
}

// december answers the local time of Nina at minute 5 of the hour, on the day of
// December 2026, when the lookup runs.
func december(day int, hour int) time.Time {
	return time.Date(2026, time.December, day, hour, 5, 0, 0, pulsetest.Tbilisi())
}

// PULSE-SC-055: The run at 00:05 after the evening of 24 November records Tbilisi and
// a day of rain, within 65 minutes of the local midnight.
func TestTheRunAfterMidnightRecordsThePlaceAndTheWeather(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)
	value := pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, vakeLng)

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))

	assert.Equal(t, recorded{
		PlaceState:   model.LookupDone,
		WeatherState: model.LookupDone,
		Found:        new(true),
		City:         new("Tbilisi"),
		Region:       new("Tbilisi"),
		Country:      new("Georgia"),
		CountryCode:  new("GE"),
		Condition:    new(model.ConditionRain),
		Sunshine:     new(5.0),
		LocalDate:    time.Date(2026, time.November, 24, 0, 0, 0, 0, time.UTC),
	}, recordOf(t, pulse, value))
}

// PULSE-SC-056: A cell with no place records no place once, and its day weather still
// records.
func TestACellWithNoPlaceIsAskedOnce(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)
	pulse.Places.Answer = func(model.Cell) (model.Place, error) {
		return model.Place{}, errs.ErrNoPlace
	}
	value := pulse.AddLocation(t, pulsetest.At(24, 22, 0), 42.50, 34.00)

	pulse.LookupAt(t, nina, pulsetest.At(25, 6, 5))
	pulse.LookupAt(t, nina, pulsetest.At(25, 7, 5))

	row := recordOf(t, pulse, value)
	assert.Equal(t, model.LookupDone, row.PlaceState)
	assert.Equal(t, new(false), row.Found)
	assert.Nil(t, row.City)
	assert.Equal(t, model.LookupDone, row.WeatherState)
	assert.Equal(t, 1, pulse.Places.Calls())
}

// PULSE-SC-058: A run before the local midnight writes nothing and calls no source.
// The run after it adopts the value.
func TestNoLookupBeforeTheDayEnds(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)
	pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, vakeLng)

	pulse.LookupAt(t, nina, pulsetest.At(24, 23, 5))

	assert.Zero(t, lookups(t, pulse))
	assert.Zero(t, pulse.Places.Calls())
	assert.Zero(t, pulse.Weathers.Calls())

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))

	assert.Equal(t, 1, lookups(t, pulse))
}

// PULSE-SC-059: After no run for three days, one run looks up every waiting value.
func TestOneRunCatchesUpEveryWaitingValue(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)

	values := []string{
		pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, vakeLng),
		pulse.AddLocation(t, pulsetest.At(25, 22, 0), vakeLat, vakeLng),
		pulse.AddLocation(t, pulsetest.At(26, 22, 0), vakeLat, vakeLng),
	}

	pulse.LookupAt(t, nina, pulsetest.At(27, 12, 5))

	for _, value := range values {
		row := recordOf(t, pulse, value)
		assert.Equal(t, model.LookupDone, row.PlaceState, value)
		assert.Equal(t, model.LookupDone, row.WeatherState, value)
	}
}

// PULSE-SC-060: A value of a day that ended more than 90 days ago gets a place and an
// unknown day weather, with no weather request.
func TestAnOldDayHasAnUnknownWeather(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)
	value := pulse.AddLocation(
		t, time.Date(2026, time.May, 1, 20, 0, 0, 0, pulsetest.Tbilisi()), vakeLat, vakeLng,
	)

	pulse.LookupAt(t, nina, pulsetest.At(29, 0, 5))

	row := recordOf(t, pulse, value)
	assert.Equal(t, model.LookupDone, row.PlaceState)
	assert.Equal(t, model.LookupUnknown, row.WeatherState)
	assert.Zero(t, pulse.Weathers.Calls())
}

// PULSE-SC-061: A place source that fails for a week is retried after 1, 2, 4, 8, 16,
// then 24 hours, and the place is unknown at the first due run after 7 days. The day
// weather does not wait, and no warning carries a coordinate.
func TestAFailingPlaceRetriesThenTurnsUnknown(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)

	var calls []time.Time

	pulse.Places.Answer = func(model.Cell) (model.Place, error) {
		calls = append(calls, pulse.Clock.Now())

		return model.Place{}, fmt.Errorf("%w: [503] busy", errs.ErrPlaceSource)
	}
	value := pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, vakeLng)

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))
	assert.Equal(t, model.LookupDone, recordOf(t, pulse, value).WeatherState)

	for moment := pulsetest.At(25, 1, 5); !moment.After(december(2, 23)); moment = moment.Add(time.Hour) {
		pulse.LookupAt(t, nina, moment)

		if moment.Equal(december(1, 23)) {
			assert.Equal(t, model.LookupPending, recordOf(t, pulse, value).PlaceState)
		}
	}

	assert.Equal(t, []time.Time{
		pulsetest.At(25, 0, 5), pulsetest.At(25, 1, 5), pulsetest.At(25, 3, 5),
		pulsetest.At(25, 7, 5), pulsetest.At(25, 15, 5), pulsetest.At(26, 7, 5),
		pulsetest.At(27, 7, 5), pulsetest.At(28, 7, 5), pulsetest.At(29, 7, 5),
		pulsetest.At(30, 7, 5), december(1, 7), december(2, 7),
	}, calls)
	assert.Equal(t, model.LookupUnknown, recordOf(t, pulse, value).PlaceState)

	logs := pulse.Logs.String()
	lines := strings.Split(strings.TrimSpace(logs), "\n")
	assert.Len(t, lines, len(calls))

	for _, line := range lines {
		assert.Contains(t, line, value)
		assert.Contains(t, line, `"source":"place"`)
	}

	assert.Contains(t, lines[len(lines)-1], "7 days")
	assert.NotContains(t, logs, "41.7")
	assert.NotContains(t, logs, "44.8")
}

// PULSE-SC-062: A person who never turned pulse on, and a person who turned it off,
// cost no write and no request. A pause does not stop a lookup.
func TestAPersonWhoIsOffGetsNoLookup(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.LookupAt(t, beka, pulsetest.At(25, 0, 5))

	for _, table := range append(pulsetest.Tables(), "places", "day_weathers", "location_lookups") {
		assert.Equal(t, 0, pulsetest.Count(t, pulse.DB, beka, "SELECT count(*) FROM "+table), table)
	}

	pulse.TurnOn(t, nina)
	value := pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, vakeLng)

	_, err := pulse.Settings.Put(pulsetest.ActingAs(nina), false, nil, nil)
	require.NoError(t, err)

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))

	assert.Zero(t, lookups(t, pulse))
	assert.Zero(t, pulse.Places.Calls())
	assert.Zero(t, pulse.Weathers.Calls())

	pausedUntil := pulsetest.At(30, 0, 0)
	_, err = pulse.Settings.Put(pulsetest.ActingAs(nina), true, &pausedUntil, nil)
	require.NoError(t, err)

	pulse.LookupAt(t, nina, pulsetest.At(25, 1, 5))

	assert.Equal(t, model.LookupDone, recordOf(t, pulse, value).PlaceState)
}

// PULSE-SC-066: A run waits on the limiter before each of 20 place requests, and
// leaves the rest for the next run.
func TestARunSendsAtMostTwentyPlaceRequests(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)

	for index := range 25 {
		pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, 44.0+float64(index)*0.03)
	}

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))

	assert.Equal(t, 20, pulse.Limiter.Waits())
	assert.Equal(t, 20, pulse.Places.Calls())
	assert.Equal(t, 5, pulsetest.Count(t, pulse.DB, nina,
		"SELECT count(*) FROM location_lookups WHERE place_state = 'pending'"))
}

// PULSE-SC-067: Three values in one cell cost one place request, and one weather
// request for each of their two days.
func TestOneCellCostsOneRequestForEachDay(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)
	pulse.AddLocation(t, pulsetest.At(24, 9, 0), vakeLat, vakeLng)
	pulse.AddLocation(t, pulsetest.At(24, 22, 0), 41.7190, 44.8301)
	pulse.AddLocation(t, pulsetest.At(25, 22, 0), vakeLat, vakeLng)

	pulse.LookupAt(t, nina, pulsetest.At(26, 0, 5))

	assert.Equal(t, 1, pulse.Places.Calls())
	assert.Equal(t, 2, pulse.Weathers.Calls())
	assert.Equal(t, 0, pulsetest.Count(
		t,
		pulse.DB,
		nina,
		"SELECT count(*) FROM location_lookups WHERE place_state <> 'done' OR weather_state <> 'done'",
	))
}

// PULSE-SC-071: A failure that finds its place recorded by another run changes
// nothing, fails no run, and logs no warning.
func TestAFailureAfterAnotherRunRecordedThePlaceChangesNothing(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, nina)
	value := pulse.AddLocation(t, pulsetest.At(24, 22, 0), vakeLat, vakeLng)

	pulse.Places.Answer = func(model.Cell) (model.Place, error) {
		pulsetest.Exec(t, pulse.DB, nina, `
			WITH place AS (
				INSERT INTO places (cell_lat, cell_lng, found, city, country, country_code)
				VALUES (41.72, 44.83, true, 'Tbilisi', 'Georgia', 'GE') RETURNING id
			)
			UPDATE location_lookups SET place_state = 'done', place_id = (SELECT id FROM place)`)

		return model.Place{}, fmt.Errorf("%w: [503] busy", errs.ErrPlaceSource)
	}

	pulse.LookupAt(t, nina, pulsetest.At(25, 0, 5))

	row := recordOf(t, pulse, value)
	assert.Equal(t, model.LookupDone, row.PlaceState)
	assert.Equal(t, new("Tbilisi"), row.City)
	assert.Empty(t, pulse.Logs.String())
}
