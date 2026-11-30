package job_test

import (
	"log/slog"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/job"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const jetLoversToken = "jetlovers.token"

func runJetLovers(t *testing.T, pulse *pulsetest.Pulse, user string, moment time.Time) {
	t.Helper()

	pulse.Clock.Set(moment)

	sync := job.NewJetLoversSync(
		slog.New(slog.NewJSONHandler(pulse.Logs, nil)),
		pulse.JetLoversService,
	)
	require.NoError(t, sync.Run(pulsetest.ActingAs(user)))
}

func jetLoversConnection(
	t *testing.T,
	pulse *pulsetest.Pulse,
	user string,
) model.JetLoversConnection {
	t.Helper()

	row, err := pulse.JetLoversService.Connection(pulsetest.ActingAs(user))
	require.NoError(t, err)
	require.NotNil(t, row)

	return *row
}

func flights(t *testing.T, pulse *pulsetest.Pulse) int {
	t.Helper()

	return pulsetest.Count(t, pulse.DB, pulsetest.Nina, "SELECT count(*) FROM jetlovers_flights")
}

// jetLoversConnectedAt turns pulse on and connects JetLovers for Nina at the moment.
func jetLoversConnectedAt(t *testing.T, moment time.Time) *pulsetest.Pulse {
	t.Helper()

	pulse := pulsetest.New(t)
	pulse.Clock.Set(moment)
	pulse.TurnOn(t, pulsetest.Nina)
	pulse.ConnectJetLovers(t, pulsetest.Nina)

	return pulse
}

func flightReads(pulse *pulsetest.Pulse) []pulsetest.JetLoversRequest {
	var reads []pulsetest.JetLoversRequest

	for _, request := range pulse.JetLovers.Requests() {
		if request.Method == http.MethodGet {
			reads = append(reads, request)
		}
	}

	return reads
}

// PULSE-SC-141: Each run reads every page the oldest date first, and records the
// flights that pulse does not hold, each once.
func TestEachJetLoversRunReadsEveryPage(t *testing.T) {
	t.Parallel()

	pulse := jetLoversConnectedAt(t, pulsetest.At(24, 10, 0))
	pulse.JetLovers.Hold(append(pulsetest.Flights(20), pulsetest.Item(pulsetest.FlightA()))...)

	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(25, 3, 15))

	reads := flightReads(pulse)
	require.Len(t, reads, 2)

	for i, read := range reads {
		assert.Equal(t, strconv.Itoa(i+1), read.Query.Get("page"))
		assert.Equal(t, "dt", read.Query.Get("order_by"))
		assert.Equal(t, "asc", read.Query.Get("order_dir"))
	}

	assert.Equal(t, 21, flights(t, pulse))

	row := jetLoversConnection(t, pulse, pulsetest.Nina)
	require.NotNil(t, row.SyncedAt)
	assert.True(t, pulsetest.At(25, 3, 15).Equal(*row.SyncedAt))

	early := pulsetest.FlightB()
	early.JetLoversID = 8001
	early.FlownOn = time.Date(2019, time.May, 2, 0, 0, 0, 0, time.UTC)
	pulse.JetLovers.Hold(pulsetest.Item(early))

	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(28, 3, 15))

	assert.Len(t, flightReads(pulse), 4)
	assert.Equal(t, 22, flights(t, pulse))
	assert.Equal(t, 1, pulsetest.Count(t, pulse.DB, pulsetest.Nina,
		"SELECT count(*) FROM jetlovers_flights WHERE jetlovers_id = $1", pulsetest.FlightAID))
}

// PULSE-SC-142: A failed read stays until a read succeeds, and a refused token needs
// a reconnect and stops the later runs.
func TestAJetLoversFailureStaysUntilARunSucceeds(t *testing.T) {
	t.Parallel()

	pulse := jetLoversConnectedAt(t, pulsetest.At(24, 10, 0))
	pulse.JetLovers.Hold(pulsetest.Item(pulsetest.FlightA()))

	pulse.JetLovers.FlightsStatuses = []int{http.StatusServiceUnavailable}
	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(25, 3, 15))

	row := jetLoversConnection(t, pulse, pulsetest.Nina)
	assert.Equal(t, model.ConnectionConnected, row.State)
	require.NotNil(t, row.Failure)
	assert.Contains(t, *row.Failure, "503")
	assert.True(t, pulsetest.At(25, 3, 15).Equal(*row.FailedAt))
	assert.Contains(t, pulse.Logs.String(), `"level":"WARN"`)
	assert.Contains(t, pulse.Logs.String(), `"user_id":"`+pulsetest.Nina+`"`)
	assert.Contains(t, pulse.Logs.String(), `"error":`)

	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(26, 3, 15))

	row = jetLoversConnection(t, pulse, pulsetest.Nina)
	assert.Nil(t, row.Failure)
	assert.Nil(t, row.FailedAt)

	pulse.JetLovers.FlightsStatuses = []int{http.StatusForbidden}
	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(27, 3, 15))

	row = jetLoversConnection(t, pulse, pulsetest.Nina)
	assert.Equal(t, model.ConnectionNeedsReconnect, row.State)
	require.NotNil(t, row.Failure)
	assert.Equal(t, "JetLovers refused the token", *row.Failure)

	_, stored := pulse.Secrets.Value(pulsetest.Nina, jetLoversToken)
	assert.False(t, stored)

	before := len(pulse.JetLovers.Requests())
	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(28, 3, 15))
	assert.Len(t, pulse.JetLovers.Requests(), before)
}

// PULSE-SC-143: No row, or pulse off, sends no request, and a pause still syncs.
func TestAJetLoversRunSkipsAPersonWithPulseOff(t *testing.T) {
	t.Parallel()

	pulse := jetLoversConnectedAt(t, pulsetest.At(24, 10, 0))
	pulse.JetLovers.Hold(pulsetest.Item(pulsetest.FlightA()))

	_, err := pulse.Settings.Put(pulsetest.ActingAs(pulsetest.Nina), false, nil, nil)
	require.NoError(t, err)

	pulse.TurnOn(t, pulsetest.Lia)
	pulse.ConnectJetLovers(t, pulsetest.Lia)

	pausedUntil := pulsetest.At(30, 0, 0)
	_, err = pulse.Settings.Put(pulsetest.ActingAs(pulsetest.Lia), true, &pausedUntil, nil)
	require.NoError(t, err)

	ninaBefore := jetLoversConnection(t, pulse, pulsetest.Nina)
	before := len(pulse.JetLovers.Requests())

	runJetLovers(t, pulse, pulsetest.Beka, pulsetest.At(25, 3, 15))
	runJetLovers(t, pulse, pulsetest.Nina, pulsetest.At(25, 3, 15))

	assert.Len(t, pulse.JetLovers.Requests(), before)
	assert.Equal(t, ninaBefore, jetLoversConnection(t, pulse, pulsetest.Nina))
	assert.Zero(
		t,
		pulsetest.Count(t, pulse.DB, pulsetest.Beka, "SELECT count(*) FROM jetlovers_connections"),
	)

	runJetLovers(t, pulse, pulsetest.Lia, pulsetest.At(25, 3, 15))

	assert.Len(t, pulse.JetLovers.Requests(), before+1)
	assert.Equal(
		t,
		1,
		pulsetest.Count(t, pulse.DB, pulsetest.Lia, "SELECT count(*) FROM jetlovers_flights"),
	)
	assert.NotNil(t, jetLoversConnection(t, pulse, pulsetest.Lia).SyncedAt)
}
