package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	sourceSwarm    = "swarm"
	sourceTelegram = "telegram"
	sourceHealth   = "apple_health"
)

type swarmItemBody struct {
	ID            string  `json:"id"`
	OccurredAt    string  `json:"occurred_at"`
	OffsetMinutes int     `json:"offset_minutes"`
	Shout         *string `json:"shout"`
	Venue         struct {
		Name      string  `json:"name"`
		Category  *string `json:"category"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"venue"`
	Place   *placeBody `json:"place"`
	Weather *struct {
		State string `json:"state"`
	} `json:"weather"`
}

// addSwarm writes count Swarm check-ins of Nina at Palmebi, one minute apart from
// the moment start.
func (app *api) addSwarm(t *testing.T, start string, count int) {
	t.Helper()

	pulsetest.Exec(t, app.DB, nina, `
		WITH venue AS (
			INSERT INTO swarm_venues (swarm_id, name, latitude, longitude, city, country, country_code)
			VALUES ('palmebi', 'Palmebi', 41.717039, 44.797151, 'Tbilisi', 'Georgia', 'GE')
			ON CONFLICT ON CONSTRAINT swarm_venues_swarm_key DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		)
		INSERT INTO swarm_checkins (swarm_id, venue_id, occurred_at, offset_minutes)
		SELECT 'bulk-' || $1 || '-' || n, venue.id,
		       CAST($1 AS timestamptz) + n * interval '1 minute', 240
		FROM venue, generate_series(0, $2 - 1) AS n`,
		start, count)
}

// PULSE-SC-114: The Swarm check-ins of Nina read newest first in pages,
// each with its venue, its category, its place, and its weather, and Beka reads none.
func TestTheSwarmCheckinsReadNewestFirst(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	shout := "Lunch"
	lunch := pulsetest.Checkin("a", pulsetest.At(1, 12, 0))
	lunch.Shout = &shout
	pulsetest.StoreSwarm(t, app.DB, nina, lunch,
		pulsetest.Checkin("b", pulsetest.At(2, 12, 0)),
		pulsetest.Checkin("c", pulsetest.At(3, 12, 0)))

	recorder := app.send(t, nina, http.MethodGet, "/swarm/checkins?limit=2", "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	first := decode[page[swarmItemBody]](t, recorder)
	require.Len(t, first.Items, 2)
	assert.Equal(t, "2026-11-03T08:00:00Z", first.Items[0].OccurredAt)
	assert.Equal(t, "2026-11-02T08:00:00Z", first.Items[1].OccurredAt)
	require.NotNil(t, first.Next)

	item := first.Items[0]
	assert.Equal(t, 240, item.OffsetMinutes)
	assert.Nil(t, item.Shout)
	assert.Equal(t, "Palmebi", item.Venue.Name)
	require.NotNil(t, item.Venue.Category)
	assert.Equal(t, "Restaurant", *item.Venue.Category)
	assert.InDelta(t, pulsetest.PalmebiLat, item.Venue.Latitude, 1e-9)
	assert.Equal(t, "known", item.Place.State)
	assert.Equal(t, "Tbilisi", *item.Place.City)
	assert.Equal(t, "GE", *item.Place.CountryCode)
	assert.Equal(t, "not_yet", item.Weather.State)

	next := app.send(t, nina, http.MethodGet, *first.Next, "", "")
	require.Equal(t, http.StatusOK, next.Code, next.Body.String())

	rest := decode[page[swarmItemBody]](t, next)
	require.Len(t, rest.Items, 1)
	require.NotNil(t, rest.Items[0].Shout)
	assert.Equal(t, shout, *rest.Items[0].Shout)

	bekas := app.send(t, beka, http.MethodGet, "/swarm/checkins", "", "")
	require.Equal(t, http.StatusOK, bekas.Code)
	assert.Empty(t, decode[page[swarmItemBody]](t, bekas).Items)
}

// PULSE-SC-130: The locations of a range hold the Swarm check-ins under the source
// swarm, newest first, and the two kinds share the bound of 10,000.
func TestTheLocationsHoldTheSwarmCheckins(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.addLocations(t, nina, "2026-11-10T10:00:00+04:00", 2)
	app.addSwarm(t, "2026-11-10T10:00:30+04:00", 3)

	items := app.locationItems(t, "2026-11-10", "2026-11-10")
	require.Len(t, items, 5)

	sources := make([]string, 0, len(items))
	for _, item := range items {
		sources = append(sources, item.Source)
	}

	assert.Equal(
		t,
		[]string{sourceSwarm, sourceSwarm, sourceTelegram, sourceSwarm, sourceTelegram},
		sources,
	)
	assert.InDelta(t, pulsetest.PalmebiLat, items[0].Latitude, 1e-9)
	assert.Nil(t, items[0].RoundID)

	recorder := app.locations(t, "2026-11-10", "2026-11-10")
	assert.Contains(t, recorder.Body.String(), `"swarm_checkin":{`)

	big := newAPI(t)
	big.TurnOn(t, nina)
	big.addLocations(t, nina, "2026-11-01T00:00:00+04:00", 8_000)
	big.addSwarm(t, "2026-11-12T00:00:00+04:00", 3_000)

	tooMany := big.locations(t, "2026-11-01", "2026-11-30")
	assert.Equal(t, http.StatusUnprocessableEntity, tooMany.Code)
	assert.Equal(t, []string{pointerTo}, pointers(t, tooMany))
}

// PULSE-SC-131: The events of a day hold each Swarm check-in under the source swarm,
// titled with the venue, oldest first with the rounds.
func TestTheEventsHoldTheSwarmCheckins(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	app.addRound(t, nina, "Morning", "2026-11-24T09:00:00+04:00", "done", answered)
	app.addSwarm(t, "2026-11-24T08:00:00+04:00", 1)
	app.addSwarm(t, "2026-11-24T13:00:00+04:00", 1)

	events := app.events(t, nina, "2026-11-24", "2026-11-24")
	require.Len(t, events.Items, 3)

	types := []string{events.Items[0].Type, events.Items[1].Type, events.Items[2].Type}
	assert.Equal(t, []string{"swarm_checkin", "round", "swarm_checkin"}, types)
	assert.Equal(t, "Palmebi", events.Items[0].Title)
	assert.Equal(t, sourceSwarm, events.Items[2].Source)
	assert.ElementsMatch(t, []string{sourceTelegram, sourceSwarm}, events.Sources)

	recorder := app.send(t, nina, http.MethodGet, "/events?from=2026-11-24&to=2026-11-24", "", "")
	assert.Contains(t, recorder.Body.String(), `"swarm_checkin":{`)

	assert.Equal(
		t,
		[]string{sourceSwarm},
		app.events(t, nina, "2026-11-01", "2026-11-01").Sources[1:],
	)
}

// PULSE-SC-128: The sources name the attribution of Swarm.
func TestTheSourcesNameSwarm(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	recorder := app.send(t, nina, http.MethodGet, "/sources", "", "")
	require.Equal(t, http.StatusOK, recorder.Code)

	body := decode[struct {
		Swarm struct {
			Attribution string `json:"attribution"`
			URL         string `json:"url"`
		} `json:"swarm"`
	}](t, recorder)

	assert.Equal(t, "Powered by Foursquare", body.Swarm.Attribution)
	assert.Equal(t, "https://foursquare.com", body.Swarm.URL)
}
