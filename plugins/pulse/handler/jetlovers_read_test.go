package handler_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	targetFlights   = "/jetlovers/flights"
	sourceJetLovers = "jetlovers"
)

type airportBody struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	City        *string `json:"city"`
	Country     *string `json:"country"`
	CountryCode *string `json:"country_code"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type flightBody struct {
	ID        string      `json:"id"`
	Date      string      `json:"date"`
	Departure airportBody `json:"departure"`
	Arrival   airportBody `json:"arrival"`
	Airline   *struct {
		Name string  `json:"name"`
		IATA *string `json:"iata"`
		ICAO *string `json:"icao"`
	} `json:"airline"`
	FlightNumber *int `json:"flight_number"`
	Aircraft     *struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"aircraft"`
	Registration *string `json:"registration"`
	Seat         *string `json:"seat"`
	DistanceKM   int     `json:"distance_km"`
	Class        *string `json:"class"`
	Reason       *string `json:"reason"`
	SeatType     *string `json:"seat_type"`
}

type flightEventBody struct {
	ID       string      `json:"id"`
	Type     string      `json:"type"`
	Source   string      `json:"source"`
	StartsAt string      `json:"starts_at"`
	AllDay   bool        `json:"all_day"`
	Date     string      `json:"date"`
	Title    string      `json:"title"`
	Flight   *flightBody `json:"flight"`
}

func (app *api) flights(t *testing.T, user, target string) page[flightBody] {
	t.Helper()

	recorder := app.send(t, user, http.MethodGet, target, "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	return decode[page[flightBody]](t, recorder)
}

func flightOn(id int64, day time.Time) model.JetLoversFlight {
	flight := pulsetest.FlightC()
	flight.JetLoversID = id
	flight.FlownOn = day

	return flight
}

// PULSE-SC-138: The flights of Nina are hers alone.
func TestTheFlightListOfAPersonIsTheirsAlone(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	pulsetest.StoreFlights(t, app.DB, nina, pulsetest.FlightA(), pulsetest.FlightB())

	assert.Len(t, app.flights(t, nina, targetFlights).Items, 2)
	assert.Empty(t, app.flights(t, beka, targetFlights).Items)
}

// PULSE-SC-146: The date of a flight never moves with the zone of the person.
func TestTheDateOfAFlightKeepsNoZone(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	pulsetest.StoreFlights(t, app.DB, nina, pulsetest.FlightA())

	items := app.flights(t, nina, targetFlights).Items
	require.Len(t, items, 1)
	assert.Equal(t, "2026-03-04", items[0].Date)

	honolulu, err := time.LoadLocation("Pacific/Honolulu")
	require.NoError(t, err)

	for _, zone := range []*time.Location{pulsetest.Tbilisi(), honolulu} {
		recorder := app.eventsIn(t, nina, zone, "2026-03-04", "2026-03-04")
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

		events := decode[struct {
			Items []flightEventBody `json:"items"`
		}](t, recorder).Items
		require.Len(t, events, 1, zone.String())
		assert.Equal(t, "2026-03-04", events[0].Date, zone.String())
		require.NotNil(t, events[0].Flight)
		assert.Equal(t, "2026-03-04", events[0].Flight.Date, zone.String())
	}
}

// PULSE-SC-147: The flights read the latest date first in pages of 50, and each holds
// its airports, its airline, its number, its aircraft, and its distance in km.
func TestTheFlightsReadTheLatestFirst(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	const earlier = 49

	flights := make([]model.JetLoversFlight, 0, earlier+2)
	flights = append(flights, pulsetest.FlightA(), flightOn(8000, pulsetest.FlightA().FlownOn))

	for i := range earlier {
		flights = append(flights,
			flightOn(int64(7000+i), time.Date(2026, time.January, 1+i, 0, 0, 0, 0, time.UTC)))
	}

	pulsetest.StoreFlights(t, app.DB, nina, flights...)

	first := app.flights(t, nina, targetFlights+"?limit=50")
	require.Len(t, first.Items, 50)
	require.NotNil(t, first.Next)

	assert.True(t, slices.IsSortedFunc(first.Items, func(a, b flightBody) int {
		if order := strings.Compare(b.Date, a.Date); order != 0 {
			return order
		}

		return strings.Compare(b.ID, a.ID)
	}), "the latest date first, then the latest id")
	assert.Equal(t, "2026-03-04", first.Items[0].Date)
	assert.Equal(t, "2026-03-04", first.Items[1].Date)

	rest := app.flights(t, nina, *first.Next)
	require.Len(t, rest.Items, 1)
	assert.Equal(t, "2026-01-01", rest.Items[0].Date)

	var flightA *flightBody

	for i := range first.Items {
		if first.Items[i].Departure.Code == "TBS" {
			flightA = &first.Items[i]
		}
	}

	require.NotNil(t, flightA)
	assert.Equal(t, 2092, flightA.DistanceKM)
	require.NotNil(t, flightA.Airline)
	assert.Equal(t, "LO", *flightA.Airline.IATA)
	assert.Equal(t, 722, *flightA.FlightNumber)
	require.NotNil(t, flightA.Aircraft)
	assert.Equal(t, "Embraer 195", flightA.Aircraft.Name)
	assert.Equal(t, "WAW", flightA.Arrival.Code)
	assert.Equal(t, "Warsaw", *flightA.Arrival.City)
	assert.Equal(t, model.FlightReasonLeisure, *flightA.Reason)
	assert.Nil(t, flightA.Registration)
}

// PULSE-SC-149: The locations of a range hold its flights, and the flights share the
// bound of 10,000 with the values.
func TestTheLocationsHoldTheFlightsOfTheRange(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	pulsetest.StoreFlights(
		t,
		app.DB,
		nina,
		pulsetest.FlightA(),
		pulsetest.FlightB(),
		pulsetest.FlightC(),
	)
	app.addLocations(t, nina, "2026-03-15T00:00:00+04:00", 9_998)

	recorder := app.locations(t, "2026-03-01", "2026-03-07")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	body := decode[struct {
		Items   []locationItem `json:"items"`
		Flights []flightBody   `json:"flights"`
	}](t, recorder)
	assert.Empty(t, body.Items)
	require.Len(t, body.Flights, 1)
	assert.Equal(t, "TBS", body.Flights[0].Departure.Code)

	tooMany := app.locations(t, "2026-03-01", "2026-03-31")
	assert.Equal(t, http.StatusUnprocessableEntity, tooMany.Code)
	assert.Equal(t, []string{pointerTo}, pointers(t, tooMany))
}

// PULSE-SC-152: The events of a week hold a flight as an all-day event, beside the
// round, and the sources hold jetlovers.
func TestTheEventsHoldAFlightAllDay(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	pulsetest.StoreFlights(t, app.DB, nina, pulsetest.FlightA())
	app.addRound(t, nina, "Morning", "2026-03-04T09:00:00+04:00", "done", answered)

	recorder := app.send(t, nina, http.MethodGet, "/events?from=2026-03-02&to=2026-03-08", "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	body := decode[struct {
		Items   []flightEventBody `json:"items"`
		Sources []string          `json:"sources"`
	}](t, recorder)
	require.Len(t, body.Items, 2)

	flight, round := body.Items[0], body.Items[1]
	assert.Equal(t, "flight", flight.Type)
	assert.Equal(t, sourceJetLovers, flight.Source)
	assert.True(t, flight.AllDay)
	assert.Equal(t, "2026-03-04", flight.Date)
	assert.Equal(t, "2026-03-03T20:00:00Z", flight.StartsAt)
	assert.Equal(t, "TBS → WAW LO722", flight.Title)
	require.NotNil(t, flight.Flight)
	assert.Equal(t, flight.ID, flight.Flight.ID)

	assert.Equal(t, "round", round.Type)
	assert.False(t, round.AllDay)
	assert.NotContains(t, recorder.Body.String(), `"all_day":false`)
	assert.Contains(t, body.Sources, sourceJetLovers)
}

// PULSE-SC-153: Two flights of one day reach the calendar side by side, in the order
// that the sync recorded them, as the answer of the events is oldest first.
func TestTheFlightsOfOneDayKeepTheOrderOfTheSync(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	pulsetest.StoreFlights(
		t,
		app.DB,
		nina,
		pulsetest.FlightA(),
		flightOn(9101, pulsetest.FlightA().FlownOn),
	)

	recorder := app.send(t, nina, http.MethodGet, "/events?from=2026-03-02&to=2026-03-08", "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	items := decode[struct {
		Items []flightEventBody `json:"items"`
	}](t, recorder).Items
	require.Len(t, items, 2)
	assert.Equal(t, "TBS → WAW LO722", items[0].Title)
	assert.Equal(t, "AMS", items[1].Flight.Departure.Code)
}

// PULSE-SC-154: The sources name the attribution of JetLovers.
func TestTheSourcesNameJetLovers(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	recorder := app.send(t, nina, http.MethodGet, "/sources", "", "")
	require.Equal(t, http.StatusOK, recorder.Code)

	body := decode[struct {
		JetLovers struct {
			Attribution string `json:"attribution"`
			URL         string `json:"url"`
		} `json:"jetlovers"`
	}](t, recorder)

	assert.Equal(t, "Data from JetLovers", body.JetLovers.Attribution)
	assert.Equal(t, "https://www.jetlovers.com", body.JetLovers.URL)
}
