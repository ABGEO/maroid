package repository_test

import (
	"fmt"
	"strings"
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

const restaurantID = "4d4b7105d754a06374d81259"

func restaurant(name string) *model.SwarmCategory {
	code := 13065
	prefix := "https://ss3.4sqi.net/img/categories_v2/food/default_"
	suffix := ".png"

	return &model.SwarmCategory{
		SwarmID: restaurantID, Code: &code, Name: name, IconPrefix: &prefix, IconSuffix: &suffix,
	}
}

func palmebi(swarmID string, occurred time.Time, category *model.SwarmCategory) model.SwarmCheckin {
	city, region, country, code := "Tbilisi", "City of Tbilisi", "Georgia", "GE"

	return model.SwarmCheckin{
		SwarmID: swarmID,
		Venue: model.SwarmVenue{
			SwarmID: "palmebi", Name: "Palmebi", Category: category,
			Latitude: 41.717039, Longitude: 44.797151,
			City: &city, Region: &region, Country: &country, CountryCode: &code,
		},
		OccurredAt:    occurred,
		OffsetMinutes: 240,
	}
}

func store(
	t *testing.T,
	database pluginapi.PluginDB,
	user string,
	checkins ...model.SwarmCheckin,
) int {
	t.Helper()

	var recorded int

	require.NoError(t, database.WithTx(pulsetest.ActingAs(user), func(tx *sqlx.Tx) error {
		var err error

		recorded, err = repository.NewSwarmCheckin(tx).Store(t.Context(), checkins)
		if err != nil {
			return fmt.Errorf("storing: %w", err)
		}

		return nil
	}))

	return recorded
}

func march(day int) time.Time {
	return time.Date(2024, time.March, day, 10, 0, 0, 0, time.UTC)
}

// PULSE-SC-114: The Swarm data of Nina is visible to her alone, in every workspace.
func TestTheSwarmDataOfAPersonIsTheirsAlone(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	require.NoError(t, database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return repository.NewSwarmConnection(tx).Connect(t.Context(), "1415872141", march(1))
	}))
	store(t, database, nina,
		palmebi("a", march(1), restaurant("Restaurant")),
		palmebi("b", march(2), restaurant("Restaurant")),
		palmebi("c", march(3), restaurant("Restaurant")))
	pulsetest.Exec(t, database, nina, `
		INSERT INTO swarm_lookups (checkin_id, cell_lat, cell_lng, zone, local_date,
		                           weather_state, weather_next_at)
		SELECT id, 41.72, 44.80, 'Asia/Tbilisi', '2024-03-01', 'pending', now()
		FROM swarm_checkins`)

	for _, table := range []string{"swarm_connections", "swarm_venues", "swarm_checkins", "swarm_lookups"} {
		assert.Positive(t, pulsetest.Count(t, database, nina, "SELECT count(*) FROM "+table), table)
		assert.Zero(t, pulsetest.Count(t, database, beka, "SELECT count(*) FROM "+table), table)
	}

	var items []model.SwarmItem

	require.NoError(t, database.WithTx(pulsetest.ActingAs(beka), func(tx *sqlx.Tx) error {
		var err error

		items, err = repository.NewSwarmCheckin(tx).List(t.Context(), page.Seek{Limit: 50})
		if err != nil {
			return fmt.Errorf("listing: %w", err)
		}

		return nil
	}))
	assert.Empty(t, items)
}

// PULSE-SC-125: A Swarm check-in that the person holds records nothing, so an overlap
// of two reads records each Swarm check-in once.
func TestASwarmCheckinRecordsOnce(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	assert.Equal(
		t,
		2,
		store(t, database, nina, palmebi("a", march(1), nil), palmebi("b", march(2), nil)),
	)
	assert.Equal(
		t,
		1,
		store(t, database, nina, palmebi("b", march(2), nil), palmebi("c", march(3), nil)),
	)
	assert.Equal(t, 3, pulsetest.Count(t, database, nina, "SELECT count(*) FROM swarm_checkins"))
	assert.Equal(t, 1, pulsetest.Count(t, database, nina, "SELECT count(*) FROM swarm_venues"))
	assert.Equal(t, 1, store(t, database, beka, palmebi("a", march(1), nil)))
}

// PULSE-SC-124: Nina and Beka share one category row, and a rename of Swarm reaches
// both.
func TestACategoryIsSharedAndTakesTheLatestRead(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	store(t, database, nina, palmebi("a", march(1), restaurant("Restaurant")))
	store(t, database, beka, palmebi("b", march(2), restaurant("Restaurant")))

	const shared = `SELECT count(*) FROM swarm_categories
		WHERE swarm_id = $1 AND code = 13065 AND icon_suffix = '.png' AND name = $2`

	assert.Equal(t, 1, pulsetest.Count(t, database, nina, "SELECT count(*) FROM swarm_categories"))
	assert.Equal(t, 1, pulsetest.Count(t, database, nina, shared, restaurantID, "Restaurant"))

	store(t, database, beka, palmebi("c", march(3), restaurant("Restaurants and bars")))

	assert.Equal(t, 1, pulsetest.Count(t, database, nina, "SELECT count(*) FROM swarm_categories"))

	for _, user := range []string{nina, beka} {
		assert.Equal(t, 1, pulsetest.Count(t, database, user, `
			SELECT count(*) FROM swarm_venues v JOIN swarm_categories k ON k.swarm_id = v.category_id
			WHERE k.name = 'Restaurants and bars'`), user)
	}
}

// PULSE-SC-115: A row of another Swarm account refuses the connect, and keeps the
// first connection.
func TestAConnectionOfAnotherAccountChangesNothing(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)
	first := march(1)

	connect := func(swarmUserID string, now time.Time) error {
		return database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
			return repository.NewSwarmConnection(tx).Connect(t.Context(), swarmUserID, now)
		})
	}

	require.NoError(t, connect("1415872141", first))
	pulsetest.Exec(t, database, nina, "UPDATE swarm_connections SET state = 'disconnected'")

	require.ErrorIs(t, connect("999", march(5)), errs.ErrSwarmAccountDiffers)
	require.NoError(t, connect("1415872141", march(8)))

	assert.Equal(t, 1, pulsetest.Count(t, database, nina, `
		SELECT count(*) FROM swarm_connections
		WHERE state = 'connected' AND swarm_user_id = '1415872141' AND connected_at = $1`, first))
}

// PULSE-SC-121: A Swarm check-in and the first connection never change.
func TestASwarmCheckinAndTheFirstConnectionNeverChange(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	store(t, database, nina, palmebi("a", march(1), nil))
	require.NoError(t, database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		return repository.NewSwarmConnection(tx).Connect(t.Context(), "1415872141", march(1))
	}))

	for _, statement := range []string{
		"UPDATE swarm_checkins SET shout = 'later'",
		"UPDATE swarm_connections SET connected_at = now()",
		"UPDATE swarm_connections SET swarm_user_id = '999'",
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

// PULSE-SC-122: A failure stays until a sync succeeds, and holds at most 200
// characters.
func TestASyncThatSucceedsClearsTheFailure(t *testing.T) {
	t.Parallel()

	database := pulsetest.Schema(t)

	var connection *model.SwarmConnection

	require.NoError(t, database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		connections := repository.NewSwarmConnection(tx)

		require.NoError(t, connections.Connect(t.Context(), "1415872141", march(1)))
		require.NoError(t, connections.Failed(t.Context(), march(2), strings.Repeat("ä", 300)))

		var err error

		connection, err = connections.Get(t.Context())
		if err != nil {
			return fmt.Errorf("getting: %w", err)
		}

		return nil
	}))
	require.NotNil(t, connection.Failure)
	assert.Len(t, []rune(*connection.Failure), 200)
	assert.Equal(t, march(2), connection.FailedAt.UTC())

	require.NoError(t, database.WithTx(pulsetest.ActingAs(nina), func(tx *sqlx.Tx) error {
		connections := repository.NewSwarmConnection(tx)

		require.NoError(t, connections.Synced(t.Context(), march(3)))

		var err error

		connection, err = connections.Get(t.Context())
		if err != nil {
			return fmt.Errorf("getting: %w", err)
		}

		return nil
	}))
	assert.Nil(t, connection.Failure)
	assert.Nil(t, connection.FailedAt)
	assert.Equal(t, march(3), connection.SyncedAt.UTC())
	assert.Equal(t, model.ConnectionConnected, connection.State)
}
