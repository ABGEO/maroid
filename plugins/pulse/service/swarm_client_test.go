package service_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

const (
	swarmToken  = "token-of-nina"
	refusedBody = `{"meta":{"code":401,"errorType":"invalid_auth",` +
		`"errorDetail":"OAuth token invalid or revoked."},"response":{}}`
	selfBody = `{"meta":{"code":200},"response":{"user":{"id":"1415872141"}}}`
)

// swarmServer serves one answer for each request and records every request.
type swarmServer struct {
	mu       sync.Mutex
	requests []*http.Request
	times    []time.Time
	status   int
	body     string
}

func (s *swarmServer) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests = append(s.requests, req.Clone(req.Context()))
	s.times = append(s.times, time.Now())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(s.status)
	_, _ = w.Write([]byte(s.body))
}

func (s *swarmServer) last() *http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.requests[len(s.requests)-1]
}

func swarmClient(t *testing.T, status int, body string) (*swarmServer, *service.SwarmClient) {
	t.Helper()

	server := &swarmServer{status: status, body: body}
	address := httptest.NewServer(server)
	t.Cleanup(address.Close)

	return server, service.NewSwarmClient(config.SwarmConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		APIURL:       address.URL,
		AuthURL:      address.URL,
		Version:      "20261129",
		Timeout:      time.Second,
	})
}

func checkinsBody(createdAts ...int64) string {
	items := make([]string, len(createdAts))
	for i, createdAt := range createdAts {
		items[i] = `{"id":"c` + strconv.Itoa(i) + `","createdAt":` +
			strconv.FormatInt(createdAt, 10) + `,"timeZoneOffset":240,` +
			`"venue":{"id":"v","name":"Palmebi","location":{"lat":41.7,"lng":44.8}}}`
	}

	return `{"meta":{"code":200},"response":{"checkins":{"count":` +
		strconv.Itoa(len(items)) + `,"items":[` + strings.Join(items, ",") + `]}}}`
}

// PULSE-SC-121: A refused token answers errs.ErrSwarmRefused, and the error holds no
// token.
func TestARefusedTokenAnswersRefused(t *testing.T) {
	t.Parallel()

	_, client := swarmClient(t, http.StatusUnauthorized, refusedBody)

	_, err := client.Checkins(t.Context(), swarmToken, service.SwarmWindow{After: day})

	require.ErrorIs(t, err, errs.ErrSwarmRefused)
	assert.NotContains(t, err.Error(), swarmToken)
}

// PULSE-SC-122: Another status answers errs.ErrSwarmSource with the status.
func TestAnotherStatusAnswersTheSource(t *testing.T) {
	t.Parallel()

	_, client := swarmClient(t, http.StatusServiceUnavailable, `{"meta":{"code":503}}`)

	_, err := client.Checkins(t.Context(), swarmToken, service.SwarmWindow{After: day})

	require.ErrorIs(t, err, errs.ErrSwarmSource)
	require.NotErrorIs(t, err, errs.ErrSwarmRefused)
	assert.Contains(t, err.Error(), "503")
}

// PULSE-SC-119: A page asks Swarm oldest first after the moment, with the token in
// the header and never in the address.
func TestAPageAsksOldestFirstAfterTheMoment(t *testing.T) {
	t.Parallel()

	after := time.Date(2026, time.November, 24, 6, 19, 59, 0, time.UTC)
	before := after.Add(time.Hour)
	server, client := swarmClient(t, http.StatusOK, checkinsBody(after.Unix(), after.Unix()+60))

	got, err := client.Checkins(t.Context(), swarmToken,
		service.SwarmWindow{After: after, Before: &before, Offset: 250})
	require.NoError(t, err)

	request := server.last()
	query := request.URL.Query()

	assert.Equal(t, "/v2/users/self/checkins", request.URL.Path)
	assert.Equal(t, "Bearer "+swarmToken, request.Header.Get("Authorization"))
	assert.NotContains(t, request.URL.RawQuery, swarmToken)
	assert.Equal(t, "20261129", query.Get("v"))
	assert.Equal(t, "250", query.Get("limit"))
	assert.Equal(t, "250", query.Get("offset"))
	assert.Equal(t, "oldestfirst", query.Get("sort"))
	assert.Equal(t, strconv.FormatInt(after.Unix(), 10), query.Get("afterTimestamp"))
	assert.Equal(t, strconv.FormatInt(before.Unix(), 10), query.Get("beforeTimestamp"))

	assert.Equal(t, 2, got.Read)
	require.Len(t, got.Checkins, 1, "the item at the moment itself is not after it")
	assert.Equal(t, "c1", got.Checkins[0].SwarmID)
}

// PULSE-SC-120: Items that Swarm answers outside the window are left out.
func TestItemsOutsideTheWindowAreLeftOut(t *testing.T) {
	t.Parallel()

	after := time.Date(2026, time.November, 3, 17, 59, 59, 0, time.UTC)
	before := after.Add(time.Hour)
	_, client := swarmClient(t, http.StatusOK,
		checkinsBody(after.Unix()-3600, after.Unix()+1, before.Unix(), before.Unix()+1))

	got, err := client.Checkins(t.Context(), swarmToken,
		service.SwarmWindow{After: after, Before: &before})
	require.NoError(t, err)

	assert.Equal(t, 4, got.Read)
	require.Len(t, got.Checkins, 1)
	assert.Equal(t, "c1", got.Checkins[0].SwarmID)
}

// PULSE-SC-112: The exchange sends the code with the same return address, and Self
// reads the Swarm user id.
func TestTheExchangeSendsTheCodeAndTheReturnAddress(t *testing.T) {
	t.Parallel()

	server, client := swarmClient(t, http.StatusOK, `{"access_token":"`+swarmToken+`"}`)
	redirect := "https://hub.example/workspaces/W/plugins/dev.maroid.pulse/api/swarm/callback"

	token, err := client.Exchange(t.Context(), "abc", redirect)
	require.NoError(t, err)
	assert.Equal(t, swarmToken, token)

	query := server.last().URL.Query()

	assert.Equal(t, "/oauth2/access_token", server.last().URL.Path)
	assert.Equal(t, "client-id", query.Get("client_id"))
	assert.Equal(t, "client-secret", query.Get("client_secret"))
	assert.Equal(t, "authorization_code", query.Get("grant_type"))
	assert.Equal(t, redirect, query.Get("redirect_uri"))
	assert.Equal(t, "abc", query.Get("code"))

	_, selfClient := swarmClient(t, http.StatusOK, selfBody)

	id, err := selfClient.Self(t.Context(), swarmToken)
	require.NoError(t, err)
	assert.Equal(t, "1415872141", id)
}

// PULSE-SC-133: The client sends at most one request a second.
func TestTheClientSendsOneRequestASecond(t *testing.T) {
	t.Parallel()

	server, client := swarmClient(t, http.StatusOK, selfBody)

	for range 5 {
		_, err := client.Self(t.Context(), swarmToken)
		require.NoError(t, err)
	}

	server.mu.Lock()
	defer server.mu.Unlock()

	require.Len(t, server.times, 5)

	for i := 1; i < len(server.times); i++ {
		assert.GreaterOrEqual(t, server.times[i].Sub(server.times[i-1]), 990*time.Millisecond)
	}

	assert.GreaterOrEqual(
		t,
		server.times[4].Sub(server.times[0]),
		4*time.Second-50*time.Millisecond,
	)
}
