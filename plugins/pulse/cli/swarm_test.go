package cli_test

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/cli"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

func backfill(t *testing.T, pulse *pulsetest.Pulse, arguments ...string) (string, error) {
	t.Helper()

	logger := slog.New(slog.NewJSONHandler(pulse.Logs, nil))
	command := cli.NewSwarmBackfill(logger, pulse.SwarmService).Command()
	output := new(bytes.Buffer)
	command.SetOut(output)
	command.SetErr(io.Discard)
	command.SetArgs(arguments)

	err := command.ExecuteContext(t.Context())

	return output.String(), err
}

func of2024(day int) time.Time {
	return time.Date(2024, time.January, 1, 12, 0, 0, 0, time.UTC).AddDate(0, 0, day)
}

func swarmCheckins(t *testing.T, pulse *pulsetest.Pulse) int {
	t.Helper()

	return pulsetest.Count(t, pulse.DB, pulsetest.Nina, "SELECT count(*) FROM swarm_checkins")
}

// PULSE-SC-125: The backfill reads the UTC days of the period, stops at the first
// failure with the count, and a second run records the rest once.
func TestTheBackfillRecordsThePeriodOnce(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.ConnectSwarm(t, pulsetest.Nina)

	for i := range 300 {
		checkin := pulsetest.Checkin(fmt.Sprintf("c-%d", i), of2024(i))
		pulse.Swarm.Hold(checkin)

		if i >= 60 && i < 70 {
			pulsetest.StoreSwarm(t, pulse.DB, pulsetest.Nina, checkin)
		}
	}

	pulse.Swarm.Hold(
		pulsetest.Checkin("2023", time.Date(2023, time.December, 31, 23, 59, 0, 0, time.UTC)),
		pulsetest.Checkin("2025", time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)))
	pulse.Swarm.CheckinsErrs = []error{nil, fmt.Errorf("%w: [503] ", errs.ErrSwarmSource)}

	arguments := []string{"--user", pulsetest.Nina, "--from", "2024-01-01", "--to", "2024-12-31"}

	_, err := backfill(t, pulse, arguments...)
	require.ErrorIs(t, err, errs.ErrSwarmSource)
	assert.Contains(t, err.Error(), "240")
	assert.Contains(t, pulse.Logs.String(), "503")

	windows := pulse.Swarm.Windows()
	require.Len(t, windows, 2)
	assert.Equal(t, int64(1704067199), windows[0].After.Unix())
	require.NotNil(t, windows[0].Before)
	assert.Equal(t, int64(1735689600), windows[0].Before.Unix())

	output, err := backfill(t, pulse, arguments...)
	require.NoError(t, err)
	assert.Equal(t, "Recorded 50 Swarm check-ins of 2024-01-01 to 2024-12-31 (300 read).\n", output)
	assert.Equal(t, 300, swarmCheckins(t, pulse))
}

// PULSE-SC-125: Reversed days, a bad user, and a user with no connection fail with no
// request.
func TestAWrongBackfillSendsNoRequest(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.ConnectSwarm(t, pulsetest.Nina)

	before := pulse.Swarm.Requests()

	_, err := backfill(
		t,
		pulse,
		"--user",
		pulsetest.Nina,
		"--from",
		"2024-12-31",
		"--to",
		"2024-01-01",
	)
	require.Error(t, err)

	_, err = backfill(t, pulse, "--user", "nina", "--from", "2024-01-01", "--to", "2024-12-31")
	require.Error(t, err)

	_, err = backfill(
		t,
		pulse,
		"--user",
		pulsetest.Beka,
		"--from",
		"2024-01-01",
		"--to",
		"2024-12-31",
	)
	require.ErrorIs(t, err, errs.ErrNotConnected)

	assert.Equal(t, before, pulse.Swarm.Requests())
}

// PULSE-SC-121: A refused token during a backfill needs a reconnect.
func TestARefusedBackfillNeedsAReconnect(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.ConnectSwarm(t, pulsetest.Nina)
	pulse.Swarm.CheckinsErrs = []error{errs.ErrSwarmRefused}

	_, err := backfill(
		t,
		pulse,
		"--user",
		pulsetest.Nina,
		"--from",
		"2024-01-01",
		"--to",
		"2024-12-31",
	)
	require.ErrorIs(t, err, errs.ErrSwarmRefused)

	row, err := pulse.SwarmService.Connection(pulsetest.ActingAs(pulsetest.Nina))
	require.NoError(t, err)
	assert.Equal(t, "needs_reconnect", string(row.State))

	_, stored := pulse.Secrets.Value(pulsetest.Nina, "swarm.token")
	assert.False(t, stored)
}
