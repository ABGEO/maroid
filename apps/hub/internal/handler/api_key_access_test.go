package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	hubdatabase "github.com/abgeo/maroid/apps/hub/internal/database"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/problem"
)

const (
	refusedKeyChallenge = `Bearer realm="maroid", error="invalid_token"`
	absentKeyChallenge  = `Bearer realm="maroid"`
	challengeHeader     = "WWW-Authenticate"
	permissionsMember   = "permissions"
	expiryWait          = 1100 * time.Millisecond
)

// keyFor creates a key of the person for the workspace, the way the deck does.
func (f *workspaceFixture) keyFor(t *testing.T, who person, workspaceID string) *apikey.Created {
	t.Helper()

	created, err := apikey.NewService(slog.New(slog.DiscardHandler), f.database).Create(
		pluginapi.ContextWithActingUser(t.Context(), who.id),
		model.APIKeyInput{Name: keyLabel, WorkspaceID: workspaceID},
	)
	require.NoError(t, err)

	return created
}

// withKey sends one request that carries the key and no cookie.
func (f *workspaceFixture) withKey(
	t *testing.T,
	value string,
	method string,
	path string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()

	request := f.keyRequest(t, value, method, path, body)

	return f.serve(request)
}

func (f *workspaceFixture) keyRequest(
	t *testing.T,
	value string,
	method string,
	path string,
	body any,
) *http.Request {
	t.Helper()

	reader := bytes.NewReader(nil)

	if body != nil {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)

		reader = bytes.NewReader(encoded)
	}

	request := httptest.NewRequestWithContext(t.Context(), method, path, reader)
	request.Header.Set("Authorization", "Bearer "+value)

	if method == http.MethodPatch {
		request.Header.Set("Content-Type", "application/merge-patch+json")
	} else if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	return request
}

// execAs runs a statement in the scope of the person, so the policy of the keys
// shows their rows.
func (f *workspaceFixture) execAs(t *testing.T, who person, query string, args ...any) {
	t.Helper()

	ctx := pluginapi.ContextWithActingUser(t.Context(), who.id)
	require.NoError(t, hubdatabase.WithScopeTx(ctx, f.database, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return fmt.Errorf("running the statement: %w", err)
		}

		return nil
	}))
}

func requireKeyRefused(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()

	require.Equal(t, http.StatusUnauthorized, recorder.Code, recorder.Body.String())
	assert.Equal(t, refusedKeyChallenge, recorder.Header().Get(challengeHeader))
	assert.Equal(t, problem.TypeAccessDenied, decode(t, recorder)["type"])
}

func requireType(t *testing.T, recorder *httptest.ResponseRecorder, status int, kind string) {
	t.Helper()

	require.Equal(t, status, recorder.Code, recorder.Body.String())
	assert.Equal(t, kind, decode(t, recorder)["type"])
}

func actorPath(workspaceID string) string {
	return "/workspaces/" + workspaceID + "/plugins/" + probePluginID + "/api/actor"
}

// APIKEY-SC-013: A key acts as its user in its workspace.
func TestAKeyActsAsItsUserInItsWorkspace(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	key := fixture.keyFor(t, fixture.beka, fixture.h)

	response := fixture.withKey(t, key.Value.Text(), http.MethodGet, actorPath(fixture.h), nil)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	assert.Equal(t, fixture.beka.id, decode(t, response)["user"])
	assert.Equal(t, fixture.h, decode(t, response)["workspace"])

	notes := fixture.withKey(t, key.Value.Text(), http.MethodGet, notesPath(fixture.h), nil)
	assert.Equal(t, http.StatusOK, notes.Code, notes.Body.String())
}

// APIKEY-SC-014: A key reaches what the current role of its user reaches.
func TestAKeyFollowsTheCurrentRole(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	value := fixture.keyFor(t, fixture.beka, fixture.h).Value.Text()

	written := fixture.withKey(t, value, http.MethodPost, notesPath(fixture.h), nil)
	require.Equal(t, http.StatusCreated, written.Code, written.Body.String())

	lowered := fixture.call(t, fixture.ana, http.MethodPatch,
		"/workspaces/"+fixture.h+"/members/"+fixture.beka.id,
		map[string]any{memberRole: roleViewer}, "")
	require.Equal(t, http.StatusOK, lowered.Code, lowered.Body.String())

	refused := fixture.withKey(t, value, http.MethodPost, notesPath(fixture.h), nil)
	requireType(t, refused, http.StatusForbidden, problem.TypePermissionDenied)
	assert.Equal(t,
		registry.PermissionName(pluginapi.ParsePluginID(probePluginID), notesWrite),
		decode(t, refused)["permission"])
	assert.Equal(t, roleEditor, decode(t, refused)["required_role"])

	read := fixture.withKey(t, value, http.MethodGet, notesPath(fixture.h), nil)
	assert.Equal(t, http.StatusOK, read.Code, read.Body.String())
}

// APIKEY-SC-015: Each failure of a key answers the same 401, so the answer tells
// nothing about a key that existed.
func TestEveryFailureOfAKeyAnswersAlike(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)

	unknown, err := apikey.Generate()
	require.NoError(t, err)

	revoked := fixture.keyFor(t, fixture.ana, fixture.h)
	fixture.execAs(t, fixture.ana, `DELETE FROM public.api_keys WHERE id = $1;`, revoked.Key.ID)

	expired := fixture.keyFor(t, fixture.ana, fixture.h)
	fixture.execAs(t, fixture.ana, `UPDATE public.api_keys
		SET expires_on = '2026-01-01', expires_at = '2026-01-02T00:00:00Z' WHERE id = $1;`,
		expired.Key.ID)

	changed := []byte(fixture.keyFor(t, fixture.ana, fixture.h).Value.Text())
	changed[10] ^= 1

	refused := []string{
		unknown.Text(), revoked.Value.Text(), expired.Value.Text(), string(changed),
	}
	bodies := make([]map[string]any, 0, len(refused))

	for _, value := range refused {
		response := fixture.withKey(t, value, http.MethodGet, notesPath(fixture.h), nil)
		requireKeyRefused(t, response)

		body := decode(t, response)
		delete(body, "instance")
		bodies = append(bodies, body)
	}

	for _, body := range bodies[1:] {
		assert.Equal(t, bodies[0], body)
	}

	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		notesPath(fixture.h),
		nil,
	)
	bare := fixture.serve(request)
	require.Equal(t, http.StatusUnauthorized, bare.Code)
	assert.Equal(t, absentKeyChallenge, bare.Header().Get(challengeHeader))
}

// APIKEY-SC-016: The key of a blocked user reaches nothing.
func TestTheKeyOfABlockedUserIsRefused(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	value := fixture.keyFor(t, fixture.gio, fixture.h).Value.Text()

	_, err := fixture.database.ExecContext(t.Context(),
		`UPDATE public.users SET status = 'blocked' WHERE id = $1;`, fixture.gio.id)
	require.NoError(t, err)

	requireKeyRefused(t, fixture.withKey(t, value, http.MethodGet, notesPath(fixture.h), nil))
}

// APIKEY-SC-017: A key reaches its own workspace alone.
func TestAKeyReachesItsWorkspaceAlone(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	office := fixture.create(t, fixture.beka, "O")
	fixture.enable(t, office, probePluginID)
	value := fixture.keyFor(t, fixture.beka, fixture.h).Value.Text()

	home := fixture.withKey(t, value, http.MethodGet, notesPath(fixture.h), nil)
	assert.Equal(t, http.StatusOK, home.Code, home.Body.String())

	other := fixture.withKey(t, value, http.MethodGet, notesPath(office), nil)
	requireType(t, other, http.StatusNotFound, problem.TypeNotFound)
}

// APIKEY-SC-018: A route outside the workspace refuses a key.
func TestARouteOutsideTheWorkspaceRefusesAKey(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	value := fixture.keyFor(t, fixture.ana, fixture.h).Value.Text()

	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/workspaces"},
		{http.MethodGet, "/users/self"},
		{http.MethodGet, keysRoute},
		{http.MethodPost, keysRoute},
		{http.MethodGet, "/plugins"},
	} {
		response := fixture.withKey(t, value, route.method, route.path, nil)
		requireType(t, response, http.StatusUnauthorized, problem.TypeAccessDenied)
		assert.Empty(t, response.Header().Get(challengeHeader), route.path)
	}

	settings := fixture.withKey(t, value, http.MethodGet,
		"/workspaces/"+fixture.h+"/plugins/"+probePluginID+"/settings", nil)
	assert.Equal(t, http.StatusOK, settings.Code, settings.Body.String())
}

// APIKEY-SC-020: A key changes no membership and removes no workspace.
func TestAKeyChangesNoMembership(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	ana := fixture.keyFor(t, fixture.ana, fixture.h).Value.Text()
	gio := fixture.keyFor(t, fixture.gio, fixture.h).Value.Text()
	base := "/workspaces/" + fixture.h
	members := fixture.memberIDs(t, fixture.ana, fixture.h)

	for _, change := range []struct {
		value, method, path string
		body                any
	}{
		{
			ana, http.MethodPost, base + "/members",
			map[string]any{memberUserID: fixture.nino.id, memberRole: roleViewer},
		},
		{
			ana, http.MethodPatch, base + "/members/" + fixture.beka.id,
			map[string]any{memberRole: roleViewer},
		},
		{ana, http.MethodDelete, base + "/members/" + fixture.beka.id, nil},
		{ana, http.MethodGet, base + "/member-candidates", nil},
		{ana, http.MethodDelete, base, nil},
		{gio, http.MethodDelete, base + "/members/" + fixture.gio.id, nil},
	} {
		requireKeyRefused(
			t,
			fixture.withKey(t, change.value, change.method, change.path, change.body),
		)
	}

	assert.ElementsMatch(t, members, fixture.memberIDs(t, fixture.ana, fixture.h))

	listed := fixture.withKey(t, ana, http.MethodGet, base+"/members", nil)
	assert.Equal(t, http.StatusOK, listed.Code, listed.Body.String())

	read := fixture.withKey(t, ana, http.MethodGet, base, nil)
	require.Equal(t, http.StatusOK, read.Code, read.Body.String())

	held, ok := decode(t, read)[permissionsMember].([]any)
	require.True(t, ok)
	assert.NotEmpty(t, held)

	for _, withheld := range []string{"members.write", "membership.leave", "workspace.remove"} {
		assert.NotContains(t, held, withheld)
	}

	session := fixture.call(t, fixture.ana, http.MethodGet, base, nil, "")
	assert.Contains(t, decode(t, session)[permissionsMember], "members.write")
}

// APIKEY-SC-021: The key of an administrator holds no right of an administrator.
func TestAKeyOfAnAdministratorIsNoAdministrator(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	fixture.add(t, fixture.ana, fixture.h, fixture.nino, roleViewer)
	office := fixture.create(t, fixture.beka, "O")

	_, err := fixture.database.ExecContext(t.Context(),
		`UPDATE public.users SET is_administrator = true WHERE id = $1;`, fixture.nino.id)
	require.NoError(t, err)

	value := fixture.keyFor(t, fixture.nino, fixture.h).Value.Text()

	users := fixture.withKey(t, value, http.MethodGet, "/users", nil)
	requireType(t, users, http.StatusUnauthorized, problem.TypeAccessDenied)

	renamed := fixture.withKey(t, value, http.MethodPatch, "/workspaces/"+fixture.h,
		map[string]any{memberName: "Renamed by a key"})
	requireType(t, renamed, http.StatusForbidden, problem.TypePermissionDenied)

	other := fixture.withKey(t, value, http.MethodGet, "/workspaces/"+office, nil)
	requireType(t, other, http.StatusNotFound, problem.TypeNotFound)
}

// APIKEY-SC-022: A request carries one credential.
func TestARequestCarriesOneCredential(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	value := fixture.keyFor(t, fixture.ana, fixture.h).Value.Text()

	for _, path := range []string{notesPath(fixture.h), "/users/self"} {
		request := fixture.request(t, fixture.ana, http.MethodGet, path, nil, "")
		request.Header.Set("Authorization", "Bearer "+value)

		requireType(t, fixture.serve(request), http.StatusBadRequest, problem.TypeRequestInvalid)
	}
}

// APIKEY-SC-025: The list shows the last use of a key.
func TestTheListShowsTheLastUseOfAKey(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	value := fixture.keyFor(t, fixture.ana, fixture.h).Value.Text()

	lastUse := func() any {
		listed := fixture.call(t, fixture.ana, http.MethodGet, keysRoute, nil, "")
		require.Equal(t, http.StatusOK, listed.Code, listed.Body.String())

		items, ok := decode(t, listed)["items"].([]any)
		require.True(t, ok)
		require.Len(t, items, 1)

		item, ok := items[0].(map[string]any)
		require.True(t, ok)

		return item["last_used_at"]
	}

	assert.Nil(t, lastUse())

	before := time.Now()
	used := fixture.withKey(t, value, http.MethodGet, notesPath(fixture.h), nil)
	require.Equal(t, http.StatusOK, used.Code, used.Body.String())

	recorded, err := time.Parse(time.RFC3339Nano, stringOf(t, lastUse()))
	require.NoError(t, err)
	assert.WithinDuration(t, before, recorded, time.Second)
}

// APIKEY-SC-027: A revoke takes effect at the next request.
func TestARevokedKeyStopsAtOnce(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	key := fixture.keyFor(t, fixture.ana, fixture.h)

	used := fixture.withKey(t, key.Value.Text(), http.MethodGet, notesPath(fixture.h), nil)
	require.Equal(t, http.StatusOK, used.Code, used.Body.String())

	revoked := fixture.call(t, fixture.ana, http.MethodDelete, keysRoute+"/"+key.Key.ID, nil, "")
	require.Equal(t, http.StatusNoContent, revoked.Code, revoked.Body.String())

	requireKeyRefused(
		t,
		fixture.withKey(t, key.Value.Text(), http.MethodGet, notesPath(fixture.h), nil),
	)
}

// APIKEY-SC-028: An expiry takes effect at the next request.
func TestAnExpiredKeyStopsAtOnce(t *testing.T) {
	t.Parallel()

	fixture := workspaceUnderTest(t)
	key := fixture.keyFor(t, fixture.ana, fixture.h)

	fixture.execAs(t, fixture.ana, `UPDATE public.api_keys
		SET expires_on = current_date, expires_at = now() + interval '1 second' WHERE id = $1;`,
		key.Key.ID)

	used := fixture.withKey(t, key.Value.Text(), http.MethodGet, notesPath(fixture.h), nil)
	require.Equal(t, http.StatusOK, used.Code, used.Body.String())

	time.Sleep(expiryWait)

	requireKeyRefused(
		t,
		fixture.withKey(t, key.Value.Text(), http.MethodGet, notesPath(fixture.h), nil),
	)
}
