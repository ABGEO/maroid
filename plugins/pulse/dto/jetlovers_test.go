package dto_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/dto"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

// member answers the object member of the item.
func member(t *testing.T, item map[string]any, key string) map[string]any {
	t.Helper()

	found, isObject := item[key].(map[string]any)
	require.True(t, isObject, key)

	return found
}

func decodeFlight(t *testing.T, item map[string]any) dto.JetLoversFlightDTO {
	t.Helper()

	data, err := json.Marshal(item)
	require.NoError(t, err)

	var flight dto.JetLoversFlightDTO
	require.NoError(t, json.Unmarshal(data, &flight))

	return flight
}

// PULSE-SC-144: Flight A holds every field, flight B holds no aircraft, no seat, and
// no class, and an item whose arrival has no position is skipped.
func TestTheConversionKeepsWhatPassesTheChecks(t *testing.T) {
	t.Parallel()

	flightA := decodeFlight(t, pulsetest.Item(pulsetest.FlightA()))
	got, kept := flightA.Model()
	require.True(t, kept)

	want := pulsetest.FlightA()
	assert.Equal(t, want, got)
	assert.Equal(t, model.FlightReasonLeisure, *got.Reason)

	itemB := pulsetest.Item(pulsetest.FlightB())
	itemB["class"] = "X"
	flightB := decodeFlight(t, itemB)
	got, kept = flightB.Model()
	require.True(t, kept)
	assert.Nil(t, got.Aircraft)
	assert.Nil(t, got.Seat)
	assert.Nil(t, got.Class)

	unplaced := pulsetest.Item(pulsetest.FlightC())
	member(t, unplaced, "arrival")["geo"] = nil
	flightC := decodeFlight(t, unplaced)
	_, kept = flightC.Model()
	assert.False(t, kept)
}

// PULSE-SC-144: A value that fails the check of its column stores empty, and an item
// with no id, no date, or no distance is skipped.
func TestTheConversionDropsWhatFailsTheChecks(t *testing.T) {
	t.Parallel()

	item := pulsetest.Item(pulsetest.FlightA())
	item["flightnum"] = "LO722"
	item["aircraft_reg"] = "a registration longer than sixteen"
	item["aircraft"] = map[string]any{"code": "a long code", "name": "Unknown"}
	member(t, item, "airline")["iata"] = "LOT1"
	member(t, item, "departure")["code"] = "tbs"
	item["reason"] = "Z"
	item["miles"] = 1299.6

	flight := decodeFlight(t, item)
	got, kept := flight.Model()
	require.True(t, kept)
	assert.Nil(t, got.FlightNumber)
	assert.Nil(t, got.Registration)
	assert.Nil(t, got.Aircraft)
	assert.Nil(t, got.Airline.IATA)
	assert.Equal(t, "LOT", *got.Airline.ICAO)
	assert.Equal(t, "TBS", got.Departure.Code)
	assert.Nil(t, got.Reason)
	assert.Equal(t, 1300, got.DistanceMiles)

	numbered := pulsetest.Item(pulsetest.FlightA())
	numbered["flightnum"] = "722"
	flight = decodeFlight(t, numbered)
	got, _ = flight.Model()
	assert.Equal(t, 722, *got.FlightNumber)

	for name, change := range map[string]func(map[string]any){
		"no id":       func(m map[string]any) { delete(m, "id") },
		"no date":     func(m map[string]any) { m["dt"] = "4 March" },
		"no distance": func(m map[string]any) { delete(m, "miles") },
		"no code":     func(m map[string]any) { member(t, m, "departure")["code"] = "" },
	} {
		broken := pulsetest.Item(pulsetest.FlightA())
		change(broken)

		flight = decodeFlight(t, broken)
		_, kept = flight.Model()
		assert.False(t, kept, name)
	}

	assert.Equal(t, time.UTC, got.FlownOn.Location())
}

// PULSE-SC-144: A name, a city, or a country longer than 200 characters stores empty,
// and an airport keeps its code as its name.
func TestTheConversionDropsALongText(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", 201)

	item := pulsetest.Item(pulsetest.FlightA())
	departure := member(t, item, "departure")
	departure["name"], departure["city"] = long, long
	member(t, departure, "country")["name"] = long
	member(t, item, "airline")["country"] = long

	flight := decodeFlight(t, item)
	got, kept := flight.Model()
	require.True(t, kept)

	assert.Equal(t, "TBS", got.Departure.Name)
	assert.Nil(t, got.Departure.City)
	assert.Nil(t, got.Departure.Country)
	require.NotNil(t, got.Airline)
	assert.Nil(t, got.Airline.Country)
}
