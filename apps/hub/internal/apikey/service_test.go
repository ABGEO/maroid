package apikey_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/db"
	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/database"
	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/repository"
	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/page"
	"github.com/abgeo/maroid/libs/testdb"
)

const (
	keyName            = "Script"
	parallelRequests   = 20
	sequentialRequests = 30
	pageLimit          = 10
)

// fixture holds workspace H with Ana as manager, Beka as editor, and Gio as viewer,
// and workspace O with Beka as manager.
type fixture struct {
	instance *testdb.Instance
	service  *apikey.Service
	ana      string
	beka     string
	gio      string
	home     string
	office   string
}

func newFixture(t *testing.T, now func() time.Time) *fixture {
	t.Helper()

	instance := testdb.Start(t)

	migrations, err := fs.Sub(db.GetMigrationsFS(), "migrations")
	require.NoError(t, err)

	instance.Migrate(t, "public", migrations)

	built := &fixture{instance: instance}
	built.ana = built.insertUser(t, "Ana")
	built.beka = built.insertUser(t, "Beka")
	built.gio = built.insertUser(t, "Gio")
	built.home = built.createWorkspace(t, "H", built.ana)
	built.addMember(t, built.home, built.beka, pluginapi.RoleEditor)
	built.addMember(t, built.home, built.gio, pluginapi.RoleViewer)
	built.office = built.createWorkspace(t, "O", built.beka)

	options := []apikey.Option{}
	if now != nil {
		options = append(options, apikey.WithClock(now))
	}

	built.service = apikey.NewService(slog.New(slog.DiscardHandler), instance.DB, options...)

	return built
}

func (f *fixture) insertUser(t *testing.T, firstName string) string {
	t.Helper()

	var id string

	require.NoError(t, f.instance.DB.Get(
		&id, `INSERT INTO public.users (first_name) VALUES ($1) RETURNING id;`, firstName,
	))

	return id
}

func (f *fixture) createWorkspace(t *testing.T, name string, manager string) string {
	t.Helper()

	var id string

	require.NoError(t, database.WithTx(t.Context(), f.instance.DB, func(tx *sqlx.Tx) error {
		workspace, err := repository.NewWorkspace(tx).Create(t.Context(), name)
		if err != nil {
			return fmt.Errorf("creating the workspace: %w", err)
		}

		id = workspace.ID

		_, err = repository.NewWorkspaceMember(tx).
			Add(t.Context(), id, manager, pluginapi.RoleManager)
		if err != nil {
			return fmt.Errorf("adding the manager: %w", err)
		}

		return nil
	}))

	return id
}

func (f *fixture) addMember(t *testing.T, workspaceID, userID string, role pluginapi.Role) {
	t.Helper()

	require.NoError(t, database.WithTx(t.Context(), f.instance.DB, func(tx *sqlx.Tx) error {
		_, err := repository.NewWorkspaceMember(tx).Add(t.Context(), workspaceID, userID, role)
		if err != nil {
			return fmt.Errorf("adding the member: %w", err)
		}

		return nil
	}))
}

func (f *fixture) removeMember(t *testing.T, workspaceID, userID string) {
	t.Helper()

	require.NoError(t, database.WithTx(t.Context(), f.instance.DB, func(tx *sqlx.Tx) error {
		return repository.NewWorkspaceMember(tx).
			Remove(t.Context(), workspaceID, userID)
	}))
}

func actingAs(t *testing.T, user string, zone *time.Location) context.Context {
	t.Helper()

	ctx := pluginapi.ContextWithActingUser(t.Context(), user)
	if zone != nil {
		ctx = pluginapi.ContextWithActingTimeZone(ctx, zone)
	}

	return ctx
}

func (f *fixture) create(t *testing.T, user, workspace string) *apikey.Created {
	t.Helper()

	created, err := f.service.Create(actingAs(t, user, nil), model.APIKeyInput{
		Name:        keyName,
		WorkspaceID: workspace,
	})
	require.NoError(t, err)

	return created
}

// exec runs a statement in the scope of the user, which the policy of the table needs.
func (f *fixture) exec(t *testing.T, user string, query string, args ...any) {
	t.Helper()

	require.NoError(
		t,
		database.WithScopeTx(actingAs(t, user, nil), f.instance.DB, func(tx *sqlx.Tx) error {
			if _, err := tx.ExecContext(t.Context(), query, args...); err != nil {
				return fmt.Errorf("running the statement: %w", err)
			}

			return nil
		}),
	)
}

func (f *fixture) expire(t *testing.T, user string, id string) {
	t.Helper()

	f.exec(t, user, `UPDATE public.api_keys
		SET expires_on = current_date - 1, expires_at = now() - interval '1 hour'
		WHERE id = $1;`, id)
}

func (f *fixture) list(t *testing.T, user string) []model.APIKey {
	t.Helper()

	window, err := f.service.List(actingAs(t, user, nil), page.Request{Limit: pageLimit})
	require.NoError(t, err)

	return window.Items
}

func (f *fixture) countKeys(t *testing.T) int {
	t.Helper()

	var count int

	f.pastPolicies(t, func(tx *sqlx.Tx) {
		require.NoError(
			t,
			tx.GetContext(t.Context(), &count, `SELECT count(*) FROM public.api_keys;`),
		)
	})

	return count
}

// pastPolicies runs read inside a transaction that lifts the forced policy of every
// table, so the owner reads every row. The transaction rolls back, and the policies
// return.
func (f *fixture) pastPolicies(t *testing.T, read func(tx *sqlx.Tx)) {
	t.Helper()

	tx, err := f.instance.DB.BeginTxx(t.Context(), nil)
	require.NoError(t, err)

	defer func() { _ = tx.Rollback() }()

	var tables []string

	require.NoError(t, tx.SelectContext(t.Context(), &tables, `
		SELECT format('%I.%I', n.nspname, c.relname)
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relforcerowsecurity;`))

	for _, table := range tables {
		_, err = tx.ExecContext(t.Context(), `ALTER TABLE `+table+` NO FORCE ROW LEVEL SECURITY;`)
		require.NoError(t, err)
	}

	read(tx)
}

// countUpdates installs a trigger that counts each update of a key, and answers the
// reader of the count.
func (f *fixture) countUpdates(t *testing.T) func() int {
	t.Helper()

	_, err := f.instance.DB.Exec(`
		CREATE TABLE public.api_key_updates (n integer);
		CREATE FUNCTION public.count_api_key_update() RETURNS trigger AS $$
		BEGIN INSERT INTO public.api_key_updates VALUES (1); RETURN NEW; END $$ LANGUAGE plpgsql;
		CREATE TRIGGER count_api_key_update AFTER UPDATE ON public.api_keys
			FOR EACH ROW EXECUTE FUNCTION public.count_api_key_update();`)
	require.NoError(t, err)

	return func() int {
		var count int

		require.NoError(
			t,
			f.instance.DB.Get(&count, `SELECT count(*) FROM public.api_key_updates;`),
		)

		return count
	}
}

func fixedClock(moment string) func() time.Time {
	parsed, err := time.Parse(time.RFC3339, moment)
	if err != nil {
		panic(err)
	}

	return func() time.Time { return parsed }
}

func date(value string) *time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return &parsed
}

func tbilisi(t *testing.T) *time.Location {
	t.Helper()

	zone, err := time.LoadLocation("Asia/Tbilisi")
	require.NoError(t, err)

	return zone
}

func fieldOf(err error) string {
	if field, ok := errors.AsType[*apikey.FieldError](err); ok {
		return field.Field
	}

	return ""
}

// APIKEY-SC-013: A key resolves to its user and its workspace, under forced row
// security, and a transaction that holds no digest reads no key.
func TestResolveFindsTheKeyByItsDigest(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	created := env.create(t, env.beka, env.home)

	grant, user, err := env.service.ResolveAPIKey(t.Context(), created.Value.Text())
	require.NoError(t, err)
	assert.Equal(t, env.beka, grant.UserID)
	assert.Equal(t, env.home, grant.WorkspaceID)
	assert.Equal(t, created.Key.ID, grant.ID)
	assert.Equal(t, env.beka, user.ID)

	var visible int

	require.NoError(t, database.WithScopeTx(t.Context(), env.instance.DB, func(tx *sqlx.Tx) error {
		return tx.GetContext(
			t.Context(),
			&visible,
			`SELECT count(*) FROM public.api_keys;`,
		)
	}))
	assert.Zero(t, visible)
}

// APIKEY-SC-002: A name holds 1 to 100 characters, and two keys may share one.
func TestCreateChecksTheName(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	ctx := actingAs(t, env.ana, nil)

	for _, name := range []string{"Home Assistant", "Home Assistant", strings.Repeat("ა", 100)} {
		_, err := env.service.Create(ctx, model.APIKeyInput{Name: name, WorkspaceID: env.home})
		require.NoError(t, err, name)
	}

	for _, name := range []string{"", strings.Repeat("a", 101)} {
		_, err := env.service.Create(ctx, model.APIKeyInput{Name: name, WorkspaceID: env.home})
		assert.Equal(t, "name", fieldOf(err), name)
	}

	assert.Equal(t, 3, env.countKeys(t))
}

// APIKEY-SC-003: A key names a workspace that its user is a member of.
func TestCreateNeedsAMembership(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	ctx := actingAs(t, env.ana, nil)

	_, err := env.service.Create(ctx, model.APIKeyInput{Name: keyName, WorkspaceID: env.office})
	require.ErrorIs(t, err, errs.ErrMemberNotFound)

	_, err = env.service.Create(ctx, model.APIKeyInput{Name: keyName, WorkspaceID: "not a uuid"})
	assert.Equal(t, "workspace_id", fieldOf(err))

	assert.Zero(t, env.countKeys(t))
}

// APIKEY-SC-006: The expiry date lies after today in the time zone of the user.
func TestCreateRefusesAnExpiryOfToday(t *testing.T) {
	t.Parallel()

	env := newFixture(t, fixedClock("2026-12-01T19:30:00Z"))
	ctx := actingAs(t, env.ana, tbilisi(t))

	_, err := env.service.Create(ctx, model.APIKeyInput{
		Name: "Today", WorkspaceID: env.home, ExpiresOn: date("2026-12-01"),
	})
	assert.Equal(t, "expires_on", fieldOf(err))

	_, err = env.service.Create(ctx, model.APIKeyInput{
		Name: "Tomorrow", WorkspaceID: env.home, ExpiresOn: date("2026-12-02"),
	})
	require.NoError(t, err)

	_, err = env.service.Create(ctx, model.APIKeyInput{Name: "Never", WorkspaceID: env.home})
	require.NoError(t, err)
}

// APIKEY-SC-007: The key works until the end of its date in the zone of the creation,
// and a later change of the zone moves nothing.
func TestCreateFixesTheMomentOfTheExpiry(t *testing.T) {
	t.Parallel()

	env := newFixture(t, fixedClock("2026-12-01T08:00:00Z"))

	created, err := env.service.Create(actingAs(t, env.ana, tbilisi(t)), model.APIKeyInput{
		Name: "Week", WorkspaceID: env.home, ExpiresOn: date("2026-12-08"),
	})
	require.NoError(t, err)

	env.exec(
		t,
		env.ana,
		`UPDATE public.users SET time_zone = 'Europe/Lisbon' WHERE id = $1;`,
		env.ana,
	)

	var expiresAt time.Time

	require.NoError(
		t,
		database.WithScopeTx(actingAs(t, env.ana, nil), env.instance.DB, func(tx *sqlx.Tx) error {
			return tx.GetContext(t.Context(), &expiresAt,
				`SELECT expires_at FROM public.api_keys WHERE id = $1;`, created.Key.ID)
		}),
	)

	assert.True(t, expiresAt.Equal(time.Date(2026, 12, 8, 20, 0, 0, 0, time.UTC)), expiresAt)
	assert.Equal(t, "2026-12-08", created.Key.ExpiresOn.Format(time.DateOnly))
}

// APIKEY-SC-010: The list answers every field of a key, and the state of each.
func TestListAnswersTheStateOfEachKey(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	active := env.create(t, env.ana, env.home)
	expired := env.create(t, env.ana, env.home)
	env.create(t, env.beka, env.home)
	env.expire(t, env.ana, expired.Key.ID)

	keys := env.list(t, env.ana)
	require.Len(t, keys, 2)

	assert.Equal(t, active.Key.ID, keys[0].ID)
	assert.Equal(t, model.APIKeyStateActive, keys[0].State)
	assert.Equal(t, env.home, keys[0].WorkspaceID)
	assert.Equal(t, active.Value.LastFour(), keys[0].LastFour)
	assert.Nil(t, keys[0].ExpiresOn)
	assert.Nil(t, keys[0].LastUsedAt)
	assert.False(t, keys[0].CreatedAt.IsZero())
	assert.Equal(t, model.APIKeyStateExpired, keys[1].State)
}

// APIKEY-SC-011: A user revokes an active key and an expired key of their own, and
// never a key of another user.
func TestRevokeRemovesOwnKeysAlone(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	active := env.create(t, env.ana, env.home)
	expired := env.create(t, env.ana, env.home)
	other := env.create(t, env.beka, env.home)
	env.expire(t, env.ana, expired.Key.ID)

	ctx := actingAs(t, env.ana, nil)
	require.NoError(t, env.service.Revoke(ctx, active.Key.ID))
	require.NoError(t, env.service.Revoke(ctx, expired.Key.ID))
	require.ErrorIs(t, env.service.Revoke(ctx, other.Key.ID), errs.ErrAPIKeyNotFound)
	require.ErrorIs(t, env.service.Revoke(ctx, "not a uuid"), errs.ErrAPIKeyNotFound)

	assert.Empty(t, env.list(t, env.ana))

	_, _, err := env.service.ResolveAPIKey(t.Context(), other.Value.Text())
	require.NoError(t, err)
}

// APIKEY-SC-015: An unknown, a revoked, an expired, and a malformed key fail in one way.
func TestResolveRefusesEachDeadKeyInOneWay(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)

	unknown, err := apikey.Generate()
	require.NoError(t, err)

	revoked := env.create(t, env.ana, env.home)
	require.NoError(t, env.service.Revoke(actingAs(t, env.ana, nil), revoked.Key.ID))

	expired := env.create(t, env.ana, env.home)
	env.expire(t, env.ana, expired.Key.ID)

	malformed := []byte(unknown.Text())
	malformed[10] ^= 1

	for name, raw := range map[string]string{
		"unknown":   unknown.Text(),
		"revoked":   revoked.Value.Text(),
		"expired":   expired.Value.Text(),
		"malformed": string(malformed),
	} {
		_, _, err := env.service.ResolveAPIKey(t.Context(), raw)
		assert.ErrorIs(t, err, errs.ErrAPIKeyNotFound, name)
	}
}

// APIKEY-SC-016: The key of a blocked user resolves to nobody.
func TestResolveRefusesABlockedUser(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	created := env.create(t, env.gio, env.home)

	_, err := env.instance.DB.Exec(
		`UPDATE public.users SET status = 'blocked' WHERE id = $1;`,
		env.gio,
	)
	require.NoError(t, err)

	_, _, err = env.service.ResolveAPIKey(t.Context(), created.Value.Text())
	require.Error(t, err)
}

// APIKEY-SC-023: A member who leaves or whom a manager removes loses the keys of that
// workspace, and a return does not bring them back.
func TestRemovalOfAMemberDeletesTheKeys(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	bekaHome := env.create(t, env.beka, env.home)
	bekaOffice := env.create(t, env.beka, env.office)
	env.create(t, env.gio, env.home)

	env.removeMember(t, env.home, env.beka)
	env.removeMember(t, env.home, env.gio)
	env.addMember(t, env.home, env.beka, pluginapi.RoleEditor)

	_, _, err := env.service.ResolveAPIKey(t.Context(), bekaHome.Value.Text())
	require.ErrorIs(t, err, errs.ErrAPIKeyNotFound)

	_, _, err = env.service.ResolveAPIKey(t.Context(), bekaOffice.Value.Text())
	require.NoError(t, err)

	assert.Empty(t, env.list(t, env.gio))
	assert.Equal(t, 1, env.countKeys(t))
}

// APIKEY-SC-024: The removal of a workspace deletes every key of it.
func TestRemovalOfAWorkspaceDeletesItsKeys(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	env.create(t, env.ana, env.home)
	env.create(t, env.beka, env.home)
	office := env.create(t, env.beka, env.office)

	require.NoError(t, database.WithTx(t.Context(), env.instance.DB, func(tx *sqlx.Tx) error {
		return repository.NewWorkspace(tx).Delete(t.Context(), env.home)
	}))

	keys := env.list(t, env.beka)
	require.Len(t, keys, 1)
	assert.Equal(t, office.Key.ID, keys[0].ID)
	assert.Equal(t, 1, env.countKeys(t))
}

// APIKEY-SC-025: A resolve records the time of the last use.
func TestResolveRecordsTheLastUse(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	created := env.create(t, env.ana, env.home)

	assert.Nil(t, env.list(t, env.ana)[0].LastUsedAt)

	before := time.Now()

	_, _, err := env.service.ResolveAPIKey(t.Context(), created.Value.Text())
	require.NoError(t, err)

	lastUsed := env.list(t, env.ana)[0].LastUsedAt
	require.NotNil(t, lastUsed)
	assert.WithinDuration(t, before, *lastUsed, time.Second)
}

// APIKEY-SC-029: Many requests inside one minute write the last use once, and a
// request after the minute writes it again.
func TestResolveWritesTheLastUseOnceAMinute(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	created := env.create(t, env.ana, env.home)

	updates := env.countUpdates(t)

	var group sync.WaitGroup

	for range parallelRequests {
		group.Go(func() {
			_, _, resolveErr := env.service.ResolveAPIKey(
				context.Background(),
				created.Value.Text(),
			)
			assert.NoError(t, resolveErr)
		})
	}

	group.Wait()

	for range sequentialRequests {
		_, _, err := env.service.ResolveAPIKey(t.Context(), created.Value.Text())
		require.NoError(t, err)
	}

	assert.Equal(t, 1, updates())

	// Two requests that both read no recent use reach the write together. The write
	// itself must then refuse the second.
	require.NoError(
		t,
		database.WithScopeTx(actingAs(t, env.ana, nil), env.instance.DB, func(tx *sqlx.Tx) error {
			return repository.NewAPIKey(tx).Touch(t.Context(), created.Key.ID)
		}),
	)
	assert.Equal(t, 1, updates())

	env.exec(t, env.ana, `UPDATE public.api_keys SET last_used_at = now() - interval '61 seconds';`)

	aged := updates()

	before := time.Now()

	_, _, err := env.service.ResolveAPIKey(t.Context(), created.Value.Text())
	require.NoError(t, err)

	assert.Equal(t, aged+1, updates())
	assert.WithinDuration(t, before, *env.list(t, env.ana)[0].LastUsedAt, time.Second)
}

// APIKEY-SC-031: No column of any table holds the value of a key.
func TestNoColumnHoldsTheValue(t *testing.T) {
	t.Parallel()

	env := newFixture(t, nil)
	created := env.create(t, env.ana, env.home)

	_, _, err := env.service.ResolveAPIKey(t.Context(), created.Value.Text())
	require.NoError(t, err)

	type column struct {
		Schema string `db:"table_schema"`
		Table  string `db:"table_name"`
		Name   string `db:"column_name"`
	}

	var columns []column

	require.NoError(t, env.instance.DB.Select(&columns, `
		SELECT c.table_schema, c.table_name, c.column_name
		FROM information_schema.columns c
		JOIN information_schema.tables t
			ON t.table_schema = c.table_schema AND t.table_name = c.table_name
		WHERE c.table_schema NOT IN ('pg_catalog', 'information_schema')
			AND t.table_type = 'BASE TABLE'
			AND c.data_type IN ('text', 'character varying', 'bytea', 'jsonb', 'json');`))
	require.NotEmpty(t, columns)

	secret := created.Value.Text()

	env.pastPolicies(t, func(tx *sqlx.Tx) {
		for _, col := range columns {
			var found bool

			query := fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %q.%q
				WHERE position($1 in %q::text) > 0);`, col.Schema, col.Table, col.Name)
			require.NoError(t, tx.GetContext(t.Context(), &found, query, secret),
				"%s.%s.%s", col.Schema, col.Table, col.Name)

			assert.False(t, found, "%s.%s.%s", col.Schema, col.Table, col.Name)
		}
	})
}
