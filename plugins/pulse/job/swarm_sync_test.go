package job_test

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/job"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

const swarmToken = "swarm.token"

func syncAt(t *testing.T, pulse *pulsetest.Pulse, user string, moment time.Time) {
	t.Helper()

	pulse.Clock.Set(moment)

	sync := job.NewSwarmSync(slog.New(slog.NewJSONHandler(pulse.Logs, nil)), pulse.SwarmService)
	require.NoError(t, sync.Run(pulsetest.ActingAs(user)))
}

func connection(t *testing.T, pulse *pulsetest.Pulse) model.SwarmConnection {
	t.Helper()

	row, err := pulse.SwarmService.Connection(pulsetest.ActingAs(pulsetest.Nina))
	require.NoError(t, err)
	require.NotNil(t, row)

	return *row
}

func checkins(t *testing.T, pulse *pulsetest.Pulse) int {
	t.Helper()

	return pulsetest.Count(t, pulse.DB, pulsetest.Nina, "SELECT count(*) FROM swarm_checkins")
}

// connectedAt turns pulse on and connects Swarm for Nina at the moment.
func connectedAt(t *testing.T, moment time.Time) *pulsetest.Pulse {
	t.Helper()

	pulse := pulsetest.New(t)
	pulse.Clock.Set(moment)
	pulse.TurnOn(t, pulsetest.Nina)
	pulse.ConnectSwarm(t, pulsetest.Nina)

	return pulse
}

// PULSE-SC-119: The first sync reads oldest first from the connection, and records
// the public and the private Swarm check-in.
func TestTheFirstSyncReadsFromTheConnection(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(24, 10, 20))
	pulse.Swarm.Hold(
		pulsetest.Checkin("public", pulsetest.At(24, 10, 50)),
		pulsetest.Checkin("private", pulsetest.At(24, 11, 5)))

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 11, 30))

	windows := pulse.Swarm.Windows()
	require.Len(t, windows, 1)
	assert.WithinDuration(t, pulsetest.At(24, 10, 19).Add(59*time.Second), windows[0].After, 0)
	assert.Nil(t, windows[0].Before)
	assert.Zero(t, windows[0].Offset)

	assert.Equal(t, 2, checkins(t, pulse))
	assert.Equal(
		t,
		1,
		pulsetest.Count(t, pulse.DB, pulsetest.Nina, "SELECT count(*) FROM swarm_venues"),
	)

	row := connection(t, pulse)
	require.NotNil(t, row.SyncedAt)
	assert.True(t, pulsetest.At(24, 11, 30).Equal(*row.SyncedAt))
}

// PULSE-SC-120: A sync after a pause of the worker catches up from the latest Swarm
// check-in in pages, and never reads before the connection.
func TestASyncCatchesUpFromTheLatestSwarmCheckin(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(1, 10, 20))
	latest := pulsetest.Checkin("latest", pulsetest.At(3, 18, 0))
	pulsetest.StoreSwarm(t, pulse.DB, pulsetest.Nina, latest)

	pulse.Swarm.Hold(latest, pulsetest.Checkin("before", pulsetest.At(1, 9, 0)))

	for i := range 600 {
		pulse.Swarm.Hold(pulsetest.Checkin(fmt.Sprintf("later-%d", i),
			pulsetest.At(4, 0, 0).Add(time.Duration(i)*time.Minute)))
	}

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(6, 12, 30))

	windows := pulse.Swarm.Windows()
	require.Len(t, windows, 3)

	for i, window := range windows {
		assert.WithinDuration(t, pulsetest.At(3, 17, 59).Add(59*time.Second), window.After, 0)
		assert.Equal(t, i*service.SwarmPageSize, window.Offset)
	}

	assert.Equal(t, 601, checkins(t, pulse))
	assert.Zero(t, pulsetest.Count(t, pulse.DB, pulsetest.Nina,
		"SELECT count(*) FROM swarm_checkins WHERE swarm_id = 'before'"))
}

// PULSE-SC-120: One run reads at most 20 pages, and the next run goes on.
func TestARunReadsAtMostTwentyPages(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(1, 10, 20))

	for i := range 21 * service.SwarmPageSize {
		pulse.Swarm.Hold(pulsetest.Checkin(fmt.Sprintf("c-%d", i),
			pulsetest.At(2, 0, 0).Add(time.Duration(i)*time.Minute)))
	}

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(20, 12, 30))
	assert.Len(t, pulse.Swarm.Windows(), 20)
	assert.Equal(t, 20*service.SwarmPageSize, checkins(t, pulse))

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(20, 13, 30))
	assert.Equal(t, 21*service.SwarmPageSize, checkins(t, pulse))
}

// PULSE-SC-121: A refused token marks the connection, deletes the token, and stops the
// later runs.
func TestARefusedTokenNeedsAReconnect(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(24, 10, 20))
	pulse.Swarm.CheckinsErrs = []error{errs.ErrSwarmRefused}

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 11, 30))

	row := connection(t, pulse)
	assert.Equal(t, model.ConnectionNeedsReconnect, row.State)
	require.NotNil(t, row.Failure)
	assert.Equal(t, "Swarm refused the token", *row.Failure)

	_, stored := pulse.Secrets.Value(pulsetest.Nina, swarmToken)
	assert.False(t, stored)

	logs := pulse.Logs.String()
	assert.Equal(t, 1, strings.Count(logs, `"level":"WARN"`))
	assert.Contains(t, logs, pulsetest.Nina)
	assert.Contains(t, logs, "swarm-sync")

	requests := pulse.Swarm.Requests()

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 12, 30))
	assert.Equal(t, requests, pulse.Swarm.Requests())
}

// PULSE-SC-122: Another failure keeps the connection, and the next sync that succeeds
// clears it.
func TestAFailureLastsUntilASync(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(24, 10, 20))
	pulse.Swarm.CheckinsErrs = []error{fmt.Errorf("%w: [503] ", errs.ErrSwarmSource)}

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 11, 30))

	failed := connection(t, pulse)
	assert.Equal(t, model.ConnectionConnected, failed.State)
	require.NotNil(t, failed.Failure)
	assert.Contains(t, *failed.Failure, "503")
	require.NotNil(t, failed.FailedAt)
	assert.True(t, pulsetest.At(24, 11, 30).Equal(*failed.FailedAt))

	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 12, 30))

	synced := connection(t, pulse)
	assert.Nil(t, synced.Failure)
	assert.Nil(t, synced.FailedAt)
	require.NotNil(t, synced.SyncedAt)
	assert.True(t, pulsetest.At(24, 12, 30).Equal(*synced.SyncedAt))
}

// PULSE-SC-123: Pulse off, and no connection, send no request. A pause does not stop
// the sync.
func TestOffStopsTheSyncAndAPauseDoesNot(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(24, 10, 20))
	pulse.Swarm.Hold(pulsetest.Checkin("a", pulsetest.At(24, 10, 50)))
	before := pulse.Swarm.Requests()

	_, err := pulse.Settings.Put(pulsetest.ActingAs(pulsetest.Nina), false, nil, nil)
	require.NoError(t, err)
	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 11, 30))
	syncAt(t, pulse, pulsetest.Beka, pulsetest.At(24, 11, 30))

	assert.Equal(t, before, pulse.Swarm.Requests())
	assert.Zero(t, checkins(t, pulse))

	tomorrow := pulsetest.At(25, 12, 0)
	_, err = pulse.Settings.Put(pulsetest.ActingAs(pulsetest.Nina), true, &tomorrow, nil)
	require.NoError(t, err)
	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(24, 12, 30))

	assert.Equal(t, 1, checkins(t, pulse))
}

// PULSE-SC-117: A sync after a reconnect reads the gap after the latest Swarm
// check-in.
func TestASyncAfterAReconnectReadsTheGap(t *testing.T) {
	t.Parallel()

	pulse := connectedAt(t, pulsetest.At(1, 9, 0))
	pulsetest.StoreSwarm(t, pulse.DB, pulsetest.Nina,
		pulsetest.Checkin("a", pulsetest.At(1, 10, 0)),
		pulsetest.Checkin("b", pulsetest.At(1, 11, 0)),
		pulsetest.Checkin("c", pulsetest.At(1, 12, 0)))
	require.NoError(t, pulse.SwarmService.Disconnect(pulsetest.ActingAs(pulsetest.Nina)))

	pulse.Clock.Set(pulsetest.At(8, 9, 0))
	pulse.ConnectSwarm(t, pulsetest.Nina)
	syncAt(t, pulse, pulsetest.Nina, pulsetest.At(8, 9, 30))

	windows := pulse.Swarm.Windows()
	require.Len(t, windows, 1)
	assert.WithinDuration(t, pulsetest.At(1, 11, 59).Add(59*time.Second), windows[0].After, 0)
}
