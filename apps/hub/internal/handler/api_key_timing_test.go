package handler_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/timezone"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	storedKeys     = 1000
	timedRequests  = 1000
	keyAllowance   = 5 * time.Millisecond
	percentileRank = 95
)

// percentile answers the duration below which the rank of the samples falls.
func percentile(samples []time.Duration, rank int) time.Duration {
	sorted := slices.Clone(samples)
	slices.Sort(sorted)

	return sorted[(len(sorted)*rank+99)/100-1]
}

// timed answers the time that the router takes for each of the requests.
func timed(t *testing.T, router http.Handler, build func() *http.Request) []time.Duration {
	t.Helper()

	samples := make([]time.Duration, 0, timedRequests)

	for range timedRequests {
		request := build()
		recorder := httptest.NewRecorder()

		start := time.Now()

		router.ServeHTTP(recorder, request)

		samples = append(samples, time.Since(start))

		require.Equal(t, http.StatusNoContent, recorder.Code, recorder.Body.String())
	}

	return samples
}

// APIKEY-SC-030: A key costs no more than 5 milliseconds above the cookie at the 95th
// percentile, with 1 000 keys in the table.
func TestAKeyCostsAboutAsMuchAsTheSession(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("skipping the measurement, it needs Docker")
	}

	fixture := workspaceUnderTest(t)
	logger := slog.New(slog.DiscardHandler)
	keys := apikey.NewService(logger, fixture.database)
	acting := pluginapi.ContextWithActingUser(t.Context(), fixture.ana.id)

	var value string

	for index := range storedKeys {
		created, err := keys.Create(
			acting,
			model.APIKeyInput{Name: keyLabel, WorkspaceID: fixture.h},
		)
		require.NoError(t, err)

		if index == storedKeys/2 {
			value = created.Value.Text()
		}
	}

	router := chi.NewRouter()
	router.Use(auth.Credential(
		logger,
		workspaceVerifier(t, fixture.provider),
		auth.NewResolver(fixture.database, timezone.New(logger)),
		keys,
	))
	router.Get("/probe", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	byKey := timed(t, router, func() *http.Request {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/probe", nil)
		request.Header.Set("Authorization", "Bearer "+value)

		return request
	})

	session := fixture.provider.Sign(t, auth.ProviderTelegram, fixture.ana.account)
	byCookie := timed(t, router, func() *http.Request {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/probe", nil)
		request.AddCookie(requestCookie(sessionCookie, session))

		return request
	})

	keyP95, cookieP95 := percentile(byKey, percentileRank), percentile(byCookie, percentileRank)
	t.Logf("95th percentile: key %s, cookie %s", keyP95, cookieP95)

	assert.LessOrEqual(t, keyP95, cookieP95+keyAllowance)
}
