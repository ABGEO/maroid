package server_test

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/handler"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const workspacePrefix = "/workspaces/{workspaceId}"

// lockedBuffer collects the log of handlers that write from several goroutines.
type lockedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buffer.Write(p) //nolint:wrapcheck // a bytes.Buffer never fails.
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buffer.String()
}

// APIKEY-SC-019: Only the routes of a workspace take a key.
func TestOnlyTheRoutesOfAWorkspaceTakeAKey(t *testing.T) {
	t.Parallel()

	fixture := hubUnderTest(t)
	router, ok := fixture.router.(*chi.Mux)
	require.True(t, ok)

	logger := slog.New(slog.DiscardHandler)
	access := handler.WorkspaceAccess{}

	for _, more := range []handler.Handler{
		handler.NewUser(logger, nil, nil, nil, nil, deckAddress, nil, nil),
		handler.NewProvider(logger, nil, nil, nil, nil),
		handler.NewNotification(logger, nil, nil, nil, access, nil),
		handler.NewWidget(logger, nil, nil, access, nil, registry.NewWidgetRegistry(), nil),
		handler.NewFile(logger, nil, nil, nil, access, nil),
		handler.NewHealth(logger, nil),
	} {
		more.Register(router)
	}

	credential := reflect.ValueOf(auth.Credential(logger, nil, nil, nil)).Pointer()
	taking := 0

	require.NoError(t, chi.Walk(router, func(
		method string,
		route string,
		_ http.Handler,
		middlewares ...func(http.Handler) http.Handler,
	) error {
		for _, middleware := range middlewares {
			if reflect.ValueOf(middleware).Pointer() != credential {
				continue
			}

			taking++

			assert.True(t,
				route == workspacePrefix || route == workspacePrefix+"/" ||
					strings.HasPrefix(route, workspacePrefix+"/"),
				"%s %s takes a key", method, route)
		}

		return nil
	}))

	assert.Positive(t, taking)
}

// APIKEY-SC-026: The access record names the key, and no record holds a value or a
// digest.
func TestTheAccessRecordNamesTheKey(t *testing.T) {
	t.Parallel()

	lines := &lockedBuffer{}
	fixture := hubLogging(t, slog.New(slog.NewJSONHandler(lines, nil)))

	created, err := apikey.NewService(slog.New(slog.DiscardHandler), fixture.database).Create(
		pluginapi.ContextWithActingUser(t.Context(), fixture.person),
		model.APIKeyInput{Name: "Script", WorkspaceID: fixture.workspace},
	)
	require.NoError(t, err)

	unknown, err := apikey.Generate()
	require.NoError(t, err)

	records := pluginPath(fixture, "/api/records")

	for value, status := range map[apikey.Value]int{
		created.Value: http.StatusOK,
		unknown:       http.StatusUnauthorized,
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, records, nil)
		request.Header.Set("Authorization", "Bearer "+value.Text())

		recorder := httptest.NewRecorder()
		fixture.router.ServeHTTP(recorder, request)
		require.Equal(t, status, recorder.Code, recorder.Body.String())
	}

	log := lines.String()

	for _, value := range []apikey.Value{created.Value, unknown} {
		assert.NotContains(t, log, value.Text())
		assert.NotContains(t, strings.ToLower(log), hex.EncodeToString(value.Digest()))
	}

	named := 0

	scanner := bufio.NewScanner(strings.NewReader(log))
	for scanner.Scan() {
		var record map[string]any

		require.NoError(t, json.Unmarshal(scanner.Bytes(), &record))

		if record["middleware"] == "access" && record["api_key_id"] == created.Key.ID {
			named++
		}
	}

	assert.Equal(t, 1, named, log)
}
