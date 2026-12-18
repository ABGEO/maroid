package handler_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/handler"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/rest/problem"
)

const (
	instancePath     = "/instance"
	instanceSession  = "instance-session-token"
	instanceVersion  = "1.4.0"
	instanceRevision = "eedc650e0d449840a57f6b7b0b5831de8be9d662"
)

// sessionVerifier accepts the one token that the test signs, and names a federated
// account in it.
type sessionVerifier struct{}

var _ auth.TokenVerifier = sessionVerifier{}

func (sessionVerifier) Verify(_ context.Context, rawToken string) (*auth.Claims, error) {
	if rawToken != instanceSession {
		return nil, assert.AnError
	}

	return &auth.Claims{
		Subject:   "instance-subject",
		Federated: auth.FederatedClaims{ConnectorID: "google", UserID: account},
	}, nil
}

// pluginCounter answers the entries that the test gives it.
type pluginCounter []registry.PluginEntry

func (c pluginCounter) Entries() []registry.PluginEntry {
	return c
}

type instanceBody struct {
	Version     string `json:"version"`
	Revision    string `json:"revision"`
	StartedAt   string `json:"started_at"`
	PluginCount int    `json:"plugin_count"`
}

func instanceRouter(build handler.InstanceBuild, plugins handler.PluginCounter) *chi.Mux {
	viewer := &model.User{ID: recordID, Status: model.StatusActive}

	router := chi.NewRouter()
	handler.NewInstance(
		slog.New(slog.DiscardHandler),
		sessionVerifier{},
		&stubResolver{user: viewer},
		plugins,
		build,
	).Register(router)

	return router
}

func buildOf(version string, startedAt time.Time) handler.InstanceBuild {
	return handler.InstanceBuild{Version: version, Revision: instanceRevision, StartedAt: startedAt}
}

func readInstance(
	t *testing.T,
	router http.Handler,
	prepare func(*http.Request),
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		instancePath,
		http.NoBody,
	)
	if prepare != nil {
		prepare(request)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func withSession(request *http.Request) {
	request.AddCookie(&http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    instanceSession,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func decodeInstance(t *testing.T, recorder *httptest.ResponseRecorder) instanceBody {
	t.Helper()

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var body instanceBody
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

	return body
}

// SHELL-SC-001: A session of a viewer of one workspace reads the version, the start,
// and the count of the loaded plugins.
func TestASessionReadsTheInstanceStatus(t *testing.T) {
	t.Parallel()

	router := instanceRouter(buildOf(instanceVersion, time.Now()), pluginCounter{{ID: probeID}})

	recorder := readInstance(t, router, withSession)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var members map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &members))
	assert.ElementsMatch(
		t,
		[]string{"version", "revision", "started_at", "plugin_count"},
		keysOf(members),
	)
}

// SHELL-SC-002: A request with no credential reads no version.
func TestARequestWithNoCredentialReadsNoInstanceStatus(t *testing.T) {
	t.Parallel()

	router := instanceRouter(buildOf(instanceVersion, time.Now()), pluginCounter{})

	recorder := readInstance(t, router, nil)

	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, problem.TypeAccessDenied, typeOfProblem(t, recorder))
	assert.NotContains(t, recorder.Body.String(), instanceVersion)
}

// SHELL-SC-003: An API key reaches no route outside the routes of its workspace.
func TestAnAPIKeyReadsNoInstanceStatus(t *testing.T) {
	t.Parallel()

	router := instanceRouter(buildOf(instanceVersion, time.Now()), pluginCounter{})

	recorder := readInstance(t, router, func(request *http.Request) {
		request.Header.Set(auth.AuthorizationHeader, "Bearer maroid_0123456789abcdef")
	})

	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Equal(t, problem.TypeAccessDenied, typeOfProblem(t, recorder))
}

// SHELL-SC-004: The answer holds the version that the hub carries, and `dev` for a
// build that stamped none.
func TestTheInstanceStatusHoldsTheVersionOfTheHub(t *testing.T) {
	t.Parallel()

	for _, version := range []string{instanceVersion, "dev"} {
		router := instanceRouter(buildOf(version, time.Now()), pluginCounter{})

		assert.Equal(t, version, decodeInstance(t, readInstance(t, router, withSession)).Version)
	}
}

// SHELL-SC-026: The answer holds the commit that the build stamped on the hub, and
// `unknown` for a build that stamped none.
func TestTheInstanceStatusHoldsTheCommitOfTheHub(t *testing.T) {
	t.Parallel()

	for _, revision := range []string{instanceRevision, "unknown"} {
		build := handler.InstanceBuild{
			Version:   instanceVersion,
			Revision:  revision,
			StartedAt: time.Now(),
		}
		router := instanceRouter(build, pluginCounter{})

		assert.Equal(t, revision, decodeInstance(t, readInstance(t, router, withSession)).Revision)
	}
}

// SHELL-SC-005: The start of the process answers in UTC, and two reads answer the
// same start.
func TestTheInstanceStatusHoldsTheStartOfTheProcessInUTC(t *testing.T) {
	t.Parallel()

	started, err := time.Parse(time.RFC3339, "2026-12-05T12:12:44+04:00")
	require.NoError(t, err)

	router := instanceRouter(buildOf(instanceVersion, started), pluginCounter{})

	first := decodeInstance(t, readInstance(t, router, withSession))

	time.Sleep(time.Second)

	second := decodeInstance(t, readInstance(t, router, withSession))

	assert.Equal(t, "2026-12-05T08:12:44Z", first.StartedAt)
	assert.Equal(t, first.StartedAt, second.StartedAt)
}

// SHELL-SC-006: The count holds every loaded plugin, one that no workspace enables
// among them.
func TestTheInstanceStatusCountsEveryLoadedPlugin(t *testing.T) {
	t.Parallel()

	loaded := pluginCounter{{ID: probeID}, {ID: beaconID}, {ID: "dev.maroid.unused"}}
	router := instanceRouter(buildOf(instanceVersion, time.Now()), loaded)

	assert.Equal(t, 3, decodeInstance(t, readInstance(t, router, withSession)).PluginCount)
}

// SHELL-SC-008: The handler answers the instance status in less than 100
// milliseconds at the 99th percentile.
//
//nolint:paralleltest // a measure of time runs alone, not beside the other tests of the package.
func TestTheInstanceStatusAnswersInLessThanAHundredMilliseconds(t *testing.T) {
	const (
		calls = 1000
		limit = 100 * time.Millisecond
	)

	router := instanceRouter(buildOf(instanceVersion, time.Now()), pluginCounter{{ID: probeID}})
	taken := make([]time.Duration, 0, calls)

	for range calls {
		started := time.Now()
		recorder := readInstance(t, router, withSession)

		taken = append(taken, time.Since(started))

		require.Equal(t, http.StatusOK, recorder.Code)
	}

	slices.Sort(taken)

	percentile := taken[calls*99/100-1]
	assert.Less(t, percentile, limit, "the 99th percentile is %s", percentile)
}

func keysOf(members map[string]any) []string {
	keys := make([]string, 0, len(members))
	for key := range members {
		keys = append(keys, key)
	}

	return keys
}

func typeOfProblem(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var body struct {
		Type string `json:"type"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

	return body.Type
}
