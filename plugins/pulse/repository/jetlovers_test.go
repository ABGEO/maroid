package repository_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

// connectJetLovers connects the account for Nina at the moment.
func connectJetLovers(
	t *testing.T,
	database pluginapi.PluginDB,
	account int64,
	now time.Time,
) error {
	t.Helper()

	err := database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return repository.NewJetLoversConnection(tx).Connect(t.Context(), account, now)
	})
	if err != nil {
		return fmt.Errorf("connecting: %w", err)
	}

	return nil
}

func listFlights(t *testing.T, database pluginapi.PluginDB, user string) []model.JetLoversItem {
	t.Helper()

	var items []model.JetLoversItem

	require.NoError(t, database.WithTx(pulsetest.ActingAs(user), func(tx *sqlx.Tx) error {
		var err error

		items, err = repository.NewJetLoversFlight(tx).List(t.Context(), page.Seek{Limit: 50})
		if err != nil {
			return fmt.Errorf("listing: %w", err)
		}

		return nil
	}))

	return items
}

// PULSE-SC-138: The flights and the airports of Nina are visible to her alone.
func TestTheFlightsOfAPersonAreTheirsAlone(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	require.NoError(t, connectJetLovers(t, database, pulsetest.NinaJetLoversID, march(1)))
	pulsetest.StoreFlights(t, database, nina, pulsetest.FlightA(), pulsetest.FlightB())

	for _, table := range []string{"jetlovers_connections", "jetlovers_airports", "jetlovers_flights"} {
		assert.Positive(t, pulsetest.Count(t, database, nina, "SELECT count(*) FROM "+table), table)
		assert.Zero(t, pulsetest.Count(t, database, beka, "SELECT count(*) FROM "+table), table)
	}

	assert.Len(t, listFlights(t, database, nina), 2)
	assert.Empty(t, listFlights(t, database, beka))
}

// PULSE-SC-144: The airline and the aircraft are shared rows, while each person holds
// their own airports, and a flight holds every field that JetLovers gave.
func TestAFlightRefersToSharedTypesAndToItsOwnAirports(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	assert.Equal(
		t,
		2,
		pulsetest.StoreFlights(t, database, nina, pulsetest.FlightA(), pulsetest.FlightB()),
	)
	assert.Equal(t, 1, pulsetest.StoreFlights(t, database, beka, pulsetest.FlightA()))

	assert.Equal(
		t,
		1,
		pulsetest.Count(t, database, nina, "SELECT count(*) FROM jetlovers_airlines"),
	)
	assert.Equal(
		t,
		1,
		pulsetest.Count(t, database, nina, "SELECT count(*) FROM jetlovers_aircraft"),
	)
	assert.Equal(
		t,
		3,
		pulsetest.Count(t, database, nina, "SELECT count(*) FROM jetlovers_airports"),
	)
	assert.Equal(
		t,
		2,
		pulsetest.Count(t, database, beka, "SELECT count(*) FROM jetlovers_airports"),
	)

	items := listFlights(t, database, nina)
	require.Len(t, items, 2)

	flightB, flightA := items[0], items[1]

	assert.Equal(t, "2026-03-04", flightA.FlownOn.Format(time.DateOnly))
	assert.Equal(t, "TBS", flightA.Departure.Code)
	assert.Equal(t, "Tbilisi", *flightA.Departure.City)
	assert.InDelta(t, 41.669167, flightA.Departure.Latitude, 1e-9)
	assert.Equal(t, "WAW", flightA.Arrival.Code)
	assert.Equal(t, "LOT Polish Airlines", *flightA.AirlineName)
	assert.Equal(t, "LO", *flightA.AirlineIATA)
	assert.Equal(t, "LOT", *flightA.AirlineICAO)
	assert.Equal(t, "E195", *flightA.AircraftCode)
	assert.Equal(t, "Embraer 195", *flightA.AircraftName)
	assert.Equal(t, 722, *flightA.FlightNumber)
	assert.Equal(t, 1300, flightA.DistanceMiles)
	assert.Equal(t, model.FlightClassEconomy, *flightA.Class)
	assert.Equal(t, model.FlightReasonLeisure, *flightA.Reason)
	assert.Equal(t, model.SeatTypeWindow, *flightA.SeatType)
	assert.Equal(t, "12A", *flightA.Seat)

	assert.Equal(t, "2026-03-08", flightB.FlownOn.Format(time.DateOnly))
	assert.Nil(t, flightB.AircraftCode)
	assert.Nil(t, flightB.Seat)
	assert.Nil(t, flightB.Class)
}

// PULSE-SC-145: A flight that Nina holds records nothing, and a direct update of a
// flight, an airport, an airline, or an aircraft fails.
func TestARecordedFlightNeverChanges(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	pulsetest.StoreFlights(t, database, nina, pulsetest.FlightA())

	again := pulsetest.FlightA()
	registration, reason := "SP-LIA", model.FlightReasonBusiness
	again.Registration, again.Reason = &registration, &reason

	assert.Zero(t, pulsetest.StoreFlights(t, database, nina, again))
	assert.Equal(t, 1, pulsetest.Count(t, database, nina, `
		SELECT count(*) FROM jetlovers_flights WHERE registration IS NULL AND reason = 'leisure'`))

	for _, statement := range []string{
		"UPDATE jetlovers_flights SET seat = '1A'",
		"UPDATE jetlovers_airports SET name = 'Other' WHERE code = 'TBS'",
		"UPDATE jetlovers_airlines SET name = 'Other'",
		"UPDATE jetlovers_aircraft SET name = 'Other'",
	} {
		err := database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
			_, execErr := tx.Exec(statement)

			return fmt.Errorf("updating: %w", execErr)
		})

		var pgErr *pgconn.PgError

		require.ErrorAs(t, err, &pgErr, statement)
		assert.Equal(t, checkViolation, pgErr.Code, statement)
	}
}

// PULSE-SC-139: A row of another JetLovers account refuses the connect, and keeps the
// first connection.
func TestAJetLoversConnectionOfAnotherAccountChangesNothing(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)
	first := march(1)

	require.NoError(t, connectJetLovers(t, database, pulsetest.NinaJetLoversID, first))
	pulsetest.Exec(t, database, nina, "UPDATE jetlovers_connections SET state = 'disconnected'")

	require.ErrorIs(
		t,
		connectJetLovers(t, database, 502, march(5)),
		errs.ErrJetLoversAccountDiffers,
	)
	require.NoError(t, connectJetLovers(t, database, pulsetest.NinaJetLoversID, march(8)))

	assert.Equal(t, 1, pulsetest.Count(t, database, nina, `
		SELECT count(*) FROM jetlovers_connections
		WHERE state = 'connected' AND jetlovers_user_id = 501 AND connected_at = $1`, first))
}
