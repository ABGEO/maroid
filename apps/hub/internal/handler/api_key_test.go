package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/auth"
	hubdatabase "github.com/abgeo/maroid/apps/hub/internal/database"
	"github.com/abgeo/maroid/apps/hub/internal/handler"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/repository"
	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/problem"
)

const (
	keysRoute         = "/auth/api-keys"
	keyAnaAccount     = "601"
	keyBekaAccount    = "602"
	keyLabel          = "Home Assistant"
	keyNameField      = "/name"
	keyExpiryField    = "/expires_on"
	keyValueField     = "value"
	keyWorkspaceField = "workspace_id"
	keyLongNameSize   = 101
)

var keyValuePattern = regexp.MustCompile(`^maroid_[0-9A-Za-z]{49}$`)

// keysFixture holds Ana, manager of H, in Asia/Tbilisi, and Beka, editor of H and
// manager of O.
type keysFixture struct {
	*authFixture

	service *apikey.Service
	ana     string
	beka    string
	home    string
	office  string
}

func keysUnderTest(t *testing.T, now func() time.Time) *keysFixture {
	t.Helper()

	base := authUnderTest(t)
	ctx := t.Context()

	options := []apikey.Option{}
	if now != nil {
		options = append(options, apikey.WithClock(now))
	}

	built := &keysFixture{
		authFixture: base,
		service:     apikey.NewService(slog.New(slog.DiscardHandler), base.database, options...),
		ana:         addUserRecord(t, base.database, "Ana"),
		beka:        addUserRecord(t, base.database, "Beka"),
	}

	require.NoError(t, base.service.Attach(
		ctx, built.ana, auth.ProviderTelegram, keyAnaAccount, model.Profile{},
	))
	require.NoError(t, base.service.Attach(
		ctx, built.beka, auth.ProviderTelegram, keyBekaAccount, model.Profile{},
	))

	_, err := base.database.ExecContext(ctx,
		`UPDATE public.users SET time_zone = 'Asia/Tbilisi' WHERE id = $1;`, built.ana,
	)
	require.NoError(t, err)

	built.home = built.workspace(t, "H", built.ana)
	built.office = built.workspace(t, "O", built.beka)
	built.member(t, built.home, built.beka, pluginapi.RoleEditor)

	handler.NewAPIKey(
		slog.New(slog.DiscardHandler), base.verifier, base.resolver, built.service,
	).Register(base.router)

	return built
}

func (f *keysFixture) workspace(t *testing.T, name string, manager string) string {
	t.Helper()

	var id string

	require.NoError(t, hubdatabase.WithTx(t.Context(), f.database, func(tx *sqlx.Tx) error {
		created, err := repository.NewWorkspace(tx).Create(t.Context(), name)
		if err != nil {
			return fmt.Errorf("creating the workspace: %w", err)
		}

		id = created.ID

		if _, err = repository.NewWorkspaceMember(tx).
			Add(t.Context(), id, manager, pluginapi.RoleManager); err != nil {
			return fmt.Errorf("adding the manager: %w", err)
		}

		return nil
	}))

	return id
}

func (f *keysFixture) member(t *testing.T, workspaceID, userID string, role pluginapi.Role) {
	t.Helper()

	require.NoError(t, hubdatabase.WithTx(t.Context(), f.database, func(tx *sqlx.Tx) error {
		if _, err := repository.NewWorkspaceMember(tx).
			Add(t.Context(), workspaceID, userID, role); err != nil {
			return fmt.Errorf("adding the member: %w", err)
		}

		return nil
	}))
}

// call sends one request with the session of the account.
func (f *keysFixture) call(
	t *testing.T,
	method string,
	path string,
	account string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()

	var reader *bytes.Reader

	if body != nil {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)

		reader = bytes.NewReader(encoded)
	} else {
		reader = bytes.NewReader(nil)
	}

	request := httptest.NewRequestWithContext(t.Context(), method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(
		requestCookie(sessionCookie, f.provider.Sign(t, auth.ProviderTelegram, account)),
	)

	recorder := httptest.NewRecorder()
	f.router.ServeHTTP(recorder, request)

	return recorder
}

func (f *keysFixture) createKey(
	t *testing.T,
	account string,
	name string,
	workspaceID string,
	expiresOn any,
) *httptest.ResponseRecorder {
	t.Helper()

	return f.call(t, http.MethodPost, keysRoute, account, map[string]any{
		memberName: name, keyWorkspaceField: workspaceID, "expires_on": expiresOn,
	})
}

func (f *keysFixture) created(t *testing.T, account string, workspaceID string) map[string]any {
	t.Helper()

	recorder := f.createKey(t, account, keyLabel, workspaceID, nil)
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())

	return decodeMap(t, recorder)
}

func (f *keysFixture) listKeys(t *testing.T, account string) []map[string]any {
	t.Helper()

	recorder := f.call(t, http.MethodGet, keysRoute, account, nil)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var body struct {
		Items []map[string]any `json:"items"`
	}

	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

	return body.Items
}

func decodeMap(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any

	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

	return body
}

func keyPath(t *testing.T, key map[string]any) string {
	t.Helper()

	id, ok := key["id"].(string)
	require.True(t, ok)

	return keysRoute + "/" + id
}

func requireNotFound(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()

	require.Equal(t, http.StatusNotFound, recorder.Code, recorder.Body.String())

	var body problem.Problem

	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, problem.TypeNotFound, body.Type)
}

// APIKEY-SC-002: A name holds 1 to 100 characters, and two keys may share one.
func TestAKeyNameHoldsOneToAHundredCharacters(t *testing.T) {
	t.Parallel()

	fixture := keysUnderTest(t, nil)

	for range 2 {
		recorder := fixture.createKey(t, keyAnaAccount, keyLabel, fixture.home, nil)
		require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
	}

	requireFieldFailure(t,
		fixture.createKey(t, keyAnaAccount, "", fixture.home, nil), keyNameField)
	requireFieldFailure(
		t,
		fixture.createKey(
			t,
			keyAnaAccount,
			strings.Repeat("a", keyLongNameSize),
			fixture.home,
			nil,
		),
		keyNameField,
	)
}

// APIKEY-SC-003: A key names a workspace that its user is a member of.
func TestAKeyNeedsAMembershipOfItsWorkspace(t *testing.T) {
	t.Parallel()

	fixture := keysUnderTest(t, nil)

	home := fixture.createKey(t, keyAnaAccount, keyLabel, fixture.home, nil)
	require.Equal(t, http.StatusCreated, home.Code, home.Body.String())

	office := fixture.createKey(t, keyAnaAccount, keyLabel, fixture.office, nil)
	requireNotFound(t, office)

	assert.Len(t, fixture.listKeys(t, keyAnaAccount), 1)
	assert.Empty(t, fixture.listKeys(t, keyBekaAccount))
}

// APIKEY-SC-006: The expiry is a date after today in the zone of the acting user.
func TestAKeyExpiresAfterToday(t *testing.T) {
	t.Parallel()

	// 23:30 in Asia/Tbilisi, so the date of Ana is already 2026-12-01 there.
	fixture := keysUnderTest(t, func() time.Time {
		return time.Date(2026, time.December, 1, 19, 30, 0, 0, time.UTC)
	})

	requireFieldFailure(t,
		fixture.createKey(t, keyAnaAccount, keyLabel, fixture.home, "2026-12-01"), keyExpiryField)

	for _, expiresOn := range []any{"2026-12-02", nil} {
		recorder := fixture.createKey(t, keyAnaAccount, keyLabel, fixture.home, expiresOn)
		require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
		assert.Equal(t, expiresOn, decodeMap(t, recorder)["expires_on"])
	}

	requireFieldFailure(t,
		fixture.createKey(t, keyAnaAccount, keyLabel, fixture.home, "next week"), keyExpiryField)
	requireFieldFailure(t,
		fixture.call(t, http.MethodPost, keysRoute, keyAnaAccount,
			map[string]any{memberName: keyLabel, keyWorkspaceField: fixture.home}),
		keyExpiryField)
}

// APIKEY-SC-008: The create answers the value once, and the list never holds it.
func TestTheValueLeavesTheHubOnce(t *testing.T) {
	t.Parallel()

	fixture := keysUnderTest(t, nil)

	created := fixture.created(t, keyAnaAccount, fixture.home)
	value, ok := created[keyValueField].(string)
	require.True(t, ok)
	assert.Regexp(t, keyValuePattern, value)

	recorder := fixture.call(t, http.MethodGet, keysRoute, keyAnaAccount, nil)
	require.Equal(t, http.StatusOK, recorder.Code)
	assert.NotContains(t, recorder.Body.String(), value)

	for _, item := range fixture.listKeys(t, keyAnaAccount) {
		assert.NotContains(t, item, keyValueField)
	}
}

// APIKEY-SC-010: Each item names the key, its workspace, its expiry, and its state.
func TestTheListNamesTheStateOfEachKey(t *testing.T) {
	t.Parallel()

	fixture := keysUnderTest(t, nil)

	fresh := fixture.created(t, keyAnaAccount, fixture.home)

	stale := fixture.createKey(t, keyAnaAccount, keyLabel, fixture.home, "2099-01-01")
	require.Equal(t, http.StatusCreated, stale.Code, stale.Body.String())

	staleID, ok := decodeMap(t, stale)["id"].(string)
	require.True(t, ok)

	ctx := pluginapi.ContextWithActingUser(t.Context(), fixture.ana)
	require.NoError(t, hubdatabase.WithScopeTx(ctx, fixture.database, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE public.api_keys
			SET expires_at = now() - interval '1 second' WHERE id = $1;`, staleID); err != nil {
			return fmt.Errorf("ending the key: %w", err)
		}

		return nil
	}))

	items := fixture.listKeys(t, keyAnaAccount)
	require.Len(t, items, 2)

	for _, item := range items {
		for _, field := range []string{
			"id", memberName, keyWorkspaceField, "last_four", "created_at",
			"expires_on", "last_used_at", "state",
		} {
			assert.Contains(t, item, field)
		}
	}

	assert.Equal(t, fresh["id"], items[0]["id"])
	assert.Equal(t, "active", items[0]["state"])
	assert.Nil(t, items[0]["expires_on"])
	assert.Nil(t, items[0]["last_used_at"])
	assert.Equal(t, fixture.home, items[0][keyWorkspaceField])

	value, ok := fresh[keyValueField].(string)
	require.True(t, ok)
	assert.Equal(t, value[len(value)-4:], items[0]["last_four"])

	assert.Equal(t, staleID, items[1]["id"])
	assert.Equal(t, "expired", items[1]["state"])
	assert.Equal(t, "2099-01-01", items[1]["expires_on"])
}

// APIKEY-SC-011: A person revokes their own keys, and only their own.
func TestAPersonRevokesTheirOwnKeys(t *testing.T) {
	t.Parallel()

	fixture := keysUnderTest(t, nil)

	active := fixture.created(t, keyAnaAccount, fixture.home)
	ended := fixture.created(t, keyAnaAccount, fixture.home)
	bekas := fixture.created(t, keyBekaAccount, fixture.office)

	ctx := pluginapi.ContextWithActingUser(t.Context(), fixture.ana)
	require.NoError(t, hubdatabase.WithScopeTx(ctx, fixture.database, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE public.api_keys
			SET expires_on = '2026-01-01', expires_at = '2026-01-02T00:00:00Z' WHERE id = $1;`,
			ended["id"]); err != nil {
			return fmt.Errorf("ending the key: %w", err)
		}

		return nil
	}))

	for _, key := range []map[string]any{active, ended} {
		recorder := fixture.call(t, http.MethodDelete, keyPath(t, key), keyAnaAccount, nil)
		require.Equal(t, http.StatusNoContent, recorder.Code, recorder.Body.String())
	}

	assert.Empty(t, fixture.listKeys(t, keyAnaAccount))

	requireNotFound(t, fixture.call(t, http.MethodDelete, keyPath(t, bekas), keyAnaAccount, nil))
	requireNotFound(t, fixture.call(t, http.MethodDelete,
		keysRoute+"/not-a-uuid", keyAnaAccount, nil))

	value, ok := bekas[keyValueField].(string)
	require.True(t, ok)

	_, _, err := fixture.service.ResolveAPIKey(t.Context(), value)
	require.NoError(t, err)
}
