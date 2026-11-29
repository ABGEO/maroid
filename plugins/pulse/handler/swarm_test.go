package handler_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	targetConnection    = "/swarm/connection"
	targetAuthorization = "/swarm/authorization"
	secretToken         = "swarm.token"
	secretState         = "swarm.state"
	callbackAddress     = pulsetest.RouteBase + "/swarm/callback"
	swarmCode           = "abc"
	queryCode           = "code"
	queryState          = "state"
)

type connectionBody struct {
	Available bool       `json:"available"`
	State     string     `json:"state"`
	SyncedAt  *time.Time `json:"synced_at"`
	FailedAt  *time.Time `json:"failed_at"`
	Failure   *string    `json:"failure"`
}

// start begins a connect as Nina, and answers the address of Swarm to open.
func (app *api) start(t *testing.T) *url.URL {
	t.Helper()

	recorder := app.send(t, nina, http.MethodPost, targetAuthorization, "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var body struct {
		URL string `json:"url"`
	}

	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

	address, err := url.Parse(body.URL)
	require.NoError(t, err)

	return address
}

// callback returns from Swarm to Nina with the query, and answers the outcome of the address
// that the route sends the browser to.
func (app *api) callback(t *testing.T, query url.Values) string {
	t.Helper()

	recorder := app.send(t, nina, http.MethodGet, "/swarm/callback?"+query.Encode(), "", "")
	require.Equal(t, http.StatusFound, recorder.Code, recorder.Body.String())

	location, err := url.Parse(recorder.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(
		t,
		pulsetest.DeckBase+"/preferences",
		location.Scheme+"://"+location.Host+location.Path,
	)

	return location.Query().Get("swarm")
}

// connect runs a whole connect as Nina.
func (app *api) connect(t *testing.T) string {
	t.Helper()

	state := app.start(t).Query().Get(queryState)

	return app.callback(t, url.Values{queryCode: {swarmCode}, queryState: {state}})
}

func (app *api) connection(t *testing.T, user string) (connectionBody, string) {
	t.Helper()

	recorder := app.send(t, user, http.MethodGet, targetConnection, "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var body connectionBody

	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))

	return body, recorder.Body.String()
}

// PULSE-SC-112: A connect opens Swarm with the return address of the route, then the
// callback stores the token and the connection.
func TestAConnectStoresTheTokenAndTheConnection(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	address := app.start(t)
	query := address.Query()

	assert.Equal(
		t,
		pulsetest.AuthURL+"/oauth2/authenticate",
		address.Scheme+"://"+address.Host+address.Path,
	)
	assert.Equal(t, pulsetest.ClientID, query.Get("client_id"))
	assert.Equal(t, "code", query.Get("response_type"))
	assert.Equal(t, callbackAddress, query.Get("redirect_uri"))
	assert.Len(t, query.Get("state"), 43)

	outcome := app.callback(t, url.Values{queryCode: {swarmCode}, queryState: {query.Get("state")}})

	assert.Equal(t, "connected", outcome)
	assert.Equal(
		t,
		[]pulsetest.Exchange{{Code: swarmCode, Redirect: callbackAddress}},
		app.Swarm.Exchanges(),
	)

	token, stored := app.Secrets.Value(nina, secretToken)
	assert.True(t, stored)
	assert.Equal(t, pulsetest.SwarmToken, token)

	_, stateLives := app.Secrets.Value(nina, secretState)
	assert.False(t, stateLives)

	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina, `
		SELECT count(*) FROM swarm_connections
		WHERE state = 'connected' AND swarm_user_id = $1 AND connected_at = $2`,
		pulsetest.NinaSwarmID, app.Clock.Now()))
}

// PULSE-SC-113: A refusal, a state that differs, and a state after its 10 minutes
// call Swarm never and store nothing.
func TestAFailedReturnStoresNothing(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	state := app.start(t).Query().Get(queryState)
	assert.Equal(t, "refused", app.callback(t,
		url.Values{"error": {"access_denied"}, queryState: {state}}))

	app.start(t)
	assert.Equal(t, "invalid", app.callback(t,
		url.Values{queryCode: {swarmCode}, queryState: {"forged"}}))

	state = app.start(t).Query().Get(queryState)
	app.Clock.Set(app.Clock.Now().Add(10*time.Minute + time.Second))
	assert.Equal(t, "invalid", app.callback(t,
		url.Values{queryCode: {swarmCode}, queryState: {state}}))

	assert.Zero(t, app.Swarm.Requests())
	assert.Zero(t, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM swarm_connections"))

	_, stored := app.Secrets.Value(nina, secretToken)
	assert.False(t, stored)
}

// PULSE-SC-113: The state serves once.
func TestTheStateServesOnce(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	state := app.start(t).Query().Get(queryState)

	assert.Equal(
		t,
		"connected",
		app.callback(t, url.Values{queryCode: {swarmCode}, queryState: {state}}),
	)
	assert.Equal(
		t,
		"invalid",
		app.callback(t, url.Values{queryCode: {swarmCode}, queryState: {state}}),
	)
}

// PULSE-SC-114: The connection of Nina is hers alone.
func TestTheConnectionOfAPersonIsTheirsAlone(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	require.Equal(t, "connected", app.connect(t))

	ninas, _ := app.connection(t, nina)
	bekas, _ := app.connection(t, beka)

	assert.Equal(t, "connected", ninas.State)
	assert.Equal(t, "not_connected", bekas.State)

	_, stored := app.Secrets.Value(beka, secretToken)
	assert.False(t, stored)
}

// PULSE-SC-115: Another Swarm account is refused, and the first account connects
// again with its first connection.
func TestAnotherSwarmAccountIsRefused(t *testing.T) {
	t.Parallel()

	for _, state := range []string{"needs_reconnect", "disconnected"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()

			app := newAPI(t)
			first := app.Clock.Now()

			require.Equal(t, "connected", app.connect(t))
			pulsetest.Exec(t, app.DB, nina, "UPDATE swarm_connections SET state = $1", state)
			require.NoError(t, app.Secrets.Delete(pulsetest.ActingAs(nina), "user", secretToken))
			app.Clock.Set(first.Add(time.Hour))

			app.Swarm.UserID = "999"
			assert.Equal(t, "account_differs", app.connect(t))

			_, stored := app.Secrets.Value(nina, secretToken)
			assert.False(t, stored)
			assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina,
				"SELECT count(*) FROM swarm_connections WHERE state = $1", state))

			app.Swarm.UserID = pulsetest.NinaSwarmID
			assert.Equal(t, "connected", app.connect(t))

			_, stored = app.Secrets.Value(nina, secretToken)
			assert.True(t, stored)
			assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina, `
				SELECT count(*) FROM swarm_connections
				WHERE state = 'connected' AND connected_at = $1`, first))
		})
	}
}

// PULSE-SC-116: The connection reads its state, its last sync, and its last failure,
// and never the token.
func TestTheConnectionReadsItsState(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	none, _ := app.connection(t, nina)
	assert.Equal(t, connectionBody{Available: true, State: "not_connected"}, none)

	require.Equal(t, "connected", app.connect(t))

	synced := time.Date(2026, time.November, 24, 7, 30, 0, 0, time.UTC)
	pulsetest.Exec(t, app.DB, nina, "UPDATE swarm_connections SET synced_at = $1", synced)

	connected, raw := app.connection(t, nina)
	assert.Equal(t, "connected", connected.State)
	require.NotNil(t, connected.SyncedAt)
	assert.Equal(t, synced, connected.SyncedAt.UTC())
	assert.Nil(t, connected.Failure)
	assert.NotContains(t, raw, pulsetest.SwarmToken)

	pulsetest.Exec(t, app.DB, nina,
		"UPDATE swarm_connections SET failed_at = $1, failure = '[503]'", synced.Add(time.Hour))

	failed, _ := app.connection(t, nina)
	assert.Equal(t, "connected", failed.State)
	require.NotNil(t, failed.Failure)
	assert.Equal(t, "[503]", *failed.Failure)
	require.NotNil(t, failed.FailedAt)

	pulsetest.Exec(t, app.DB, nina,
		"UPDATE swarm_connections SET state = 'disconnected', failed_at = NULL, failure = NULL")

	disconnected, _ := app.connection(t, nina)
	assert.Equal(t, "not_connected", disconnected.State)
}

// PULSE-SC-117: A disconnect deletes the token and keeps the Swarm check-ins, twice.
func TestADisconnectKeepsTheSwarmCheckins(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	require.Equal(t, "connected", app.connect(t))
	pulsetest.StoreSwarm(t, app.DB, nina,
		pulsetest.Checkin("a", pulsetest.At(1, 10, 0)),
		pulsetest.Checkin("b", pulsetest.At(1, 11, 0)),
		pulsetest.Checkin("c", pulsetest.At(1, 12, 0)))

	for range 2 {
		recorder := app.send(t, nina, http.MethodDelete, targetConnection, "", "")
		assert.Equal(t, http.StatusNoContent, recorder.Code, recorder.Body.String())
	}

	_, stored := app.Secrets.Value(nina, secretToken)
	assert.False(t, stored)
	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina,
		"SELECT count(*) FROM swarm_connections WHERE state = 'disconnected'"))
	assert.Equal(t, 3, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM swarm_checkins"))

	recorder := app.send(t, beka, http.MethodDelete, targetConnection, "", "")
	assert.Equal(t, http.StatusNoContent, recorder.Code)
}

// PULSE-SC-118: An installation with no credentials answers not available, and
// refuses a connect.
func TestNoCredentialsRefuseAConnect(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.SwarmService = app.NewSwarmService(config.SwarmConfig{})

	body, _ := app.connection(t, nina)
	assert.False(t, body.Available)

	recorder := app.send(t, nina, http.MethodPost, targetAuthorization, "", "")
	assert.Equal(t, http.StatusConflict, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "/problems/dev.maroid.pulse/swarm-unavailable")
	assert.Zero(t, app.Swarm.Requests())
}

// PULSE-SC-134: The connect, a sync, a backfill, and a refused sync leave the token, the
// code, and the state in no log line, no answer of a route, and no failure.
func TestNoTraceHoldsTheTokenTheCodeOrTheState(t *testing.T) {
	t.Parallel()

	const code = "code-of-nina-7f3k9q"

	app := newAPI(t)
	app.TurnOn(t, nina)

	state := app.start(t).Query().Get(queryState)

	var answers strings.Builder

	callback := app.send(t, nina, http.MethodGet,
		"/swarm/callback?"+url.Values{queryCode: {code}, queryState: {state}}.Encode(), "", "")
	require.Equal(t, http.StatusFound, callback.Code)
	answers.WriteString(callback.Header().Get("Location") + callback.Body.String())

	app.Swarm.Hold(pulsetest.Checkin("a", app.Clock.Now().Add(time.Minute)))
	app.Clock.Set(app.Clock.Now().Add(time.Hour))

	ctx := pulsetest.ActingAs(nina)
	require.NoError(t, app.SwarmService.Sync(ctx, app.Logger()))

	_, err := app.SwarmService.Backfill(ctx, app.Logger(), app.Clock.Now(), app.Clock.Now())
	require.NoError(t, err)

	app.Swarm.CheckinsErrs = []error{errs.ErrSwarmRefused}
	require.NoError(t, app.SwarmService.Sync(ctx, app.Logger()))

	for _, target := range []string{targetConnection, "/swarm/checkins"} {
		recorder := app.send(t, nina, http.MethodGet, target, "", "")
		require.Equal(t, http.StatusOK, recorder.Code)
		answers.WriteString(recorder.Body.String())
	}

	failure := pulsetest.ID(t, app.DB, nina, "SELECT coalesce(failure, '') FROM swarm_connections")
	logs := app.Logs.String()

	assert.Contains(t, logs, "Swarm refused the token")
	assert.Equal(t, "Swarm refused the token", failure)

	for _, secret := range []string{pulsetest.SwarmToken, code, state} {
		assert.NotContains(t, logs, secret)
		assert.NotContains(t, answers.String(), secret)
		assert.NotContains(t, failure, secret)
	}
}
