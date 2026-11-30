package handler_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	targetJetLovers   = "/jetlovers/connection"
	jetLoversSecret   = "jetlovers.token"
	jetLoversSignInOK = `{"email":"` + pulsetest.NinaEmail + `","password":"` + pulsetest.JetLoversPassword + `"}`
)

type jetLoversConnection struct {
	State    string     `json:"state"`
	SyncedAt *time.Time `json:"synced_at"`
	FailedAt *time.Time `json:"failed_at"`
	Failure  *string    `json:"failure"`
}

func (app *api) jetLoversState(t *testing.T, user string) string {
	t.Helper()

	recorder := app.send(t, user, http.MethodGet, targetJetLovers, "", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	return decode[jetLoversConnection](t, recorder).State
}

func (app *api) signOuts() []string {
	var tokens []string

	for _, request := range app.JetLovers.Requests() {
		if request.Method == http.MethodDelete && request.Path == "/login" {
			tokens = append(tokens, request.Authorization)
		}
	}

	return tokens
}

// PULSE-SC-136: A connect signs in once, stores the token and a connected row, and
// reads no flight.
func TestAJetLoversConnectStoresTheTokenAndTheConnection(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	recorder := app.as(t, http.MethodPut, targetJetLovers, jetLoversSignInOK)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	body := decode[jetLoversConnection](t, recorder)
	assert.Equal(t, "connected", body.State)
	assert.Nil(t, body.SyncedAt)

	requests := app.JetLovers.Requests()
	require.Len(t, requests, 1)
	assert.Equal(t, "/login/email", requests[0].Path)
	assert.Contains(t, requests[0].Body, pulsetest.NinaEmail)
	assert.Contains(t, requests[0].Body, pulsetest.JetLoversPassword)

	token, stored := app.Secrets.Value(nina, jetLoversSecret)
	assert.True(t, stored)
	assert.Equal(t, pulsetest.JetLoversToken, token)

	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina, `
		SELECT count(*) FROM jetlovers_connections
		WHERE state = 'connected' AND jetlovers_user_id = 501 AND connected_at = $1`,
		app.Clock.Now()))
}

// PULSE-SC-137: A refused sign in, a failed sign in, and an empty password write
// nothing, and the empty password sends no request.
func TestARejectedJetLoversConnectWritesNothing(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	app.JetLovers.SignInStatus = http.StatusUnauthorized
	recorder := app.as(t, http.MethodPut, targetJetLovers, jetLoversSignInOK)
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(
		t,
		"/problems/dev.maroid.pulse/jetlovers-refused",
		decode[failure](t, recorder).Type,
	)

	app.JetLovers.SignInStatus = http.StatusServiceUnavailable
	recorder = app.as(t, http.MethodPut, targetJetLovers, jetLoversSignInOK)
	assert.Equal(t, http.StatusBadGateway, recorder.Code)
	assert.Equal(
		t,
		"/problems/dev.maroid.pulse/jetlovers-failed",
		decode[failure](t, recorder).Type,
	)

	recorder = app.as(t, http.MethodPut, targetJetLovers,
		`{"email":"`+pulsetest.NinaEmail+`","password":""}`)
	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, []string{"#/password"}, pointers(t, recorder))

	assert.Len(t, app.JetLovers.Requests(), 2)
	assert.Empty(t, app.Secrets.Values())
	assert.Zero(t, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM jetlovers_connections"))
}

// PULSE-SC-138: The connection of Nina is hers alone.
func TestTheJetLoversConnectionOfAPersonIsTheirsAlone(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.ConnectJetLovers(t, nina)

	assert.Equal(t, "connected", app.jetLoversState(t, nina))
	assert.Equal(t, "not_connected", app.jetLoversState(t, beka))
}

// PULSE-SC-139: A connect of another JetLovers account signs its token out and
// changes nothing.
func TestAJetLoversConnectOfAnotherAccountSignsOut(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.ConnectJetLovers(t, nina)
	require.Equal(t, http.StatusNoContent, app.as(t, http.MethodDelete, targetJetLovers, "").Code)

	app.JetLovers.UserID = 502
	before := app.JetLovers.Requests()

	recorder := app.as(t, http.MethodPut, targetJetLovers, jetLoversSignInOK)
	assert.Equal(t, http.StatusConflict, recorder.Code)
	assert.Equal(
		t,
		"/problems/dev.maroid.pulse/jetlovers-account-differs",
		decode[failure](t, recorder).Type,
	)

	after := app.JetLovers.Requests()[len(before):]
	require.Len(t, after, 2)
	assert.Equal(t, http.MethodDelete, after[1].Method)
	assert.Equal(t, "/login", after[1].Path)
	assert.Equal(t, pulsetest.JetLoversToken, after[1].Authorization)

	_, stored := app.Secrets.Value(nina, jetLoversSecret)
	assert.False(t, stored)
	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina, `
		SELECT count(*) FROM jetlovers_connections
		WHERE state = 'disconnected' AND jetlovers_user_id = 501`))
}

// PULSE-SC-140: A disconnect deletes the token, signs it out, and keeps the flights,
// and a connect of the same account keeps the first connection.
func TestAJetLoversDisconnectKeepsTheFlights(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	first := app.Clock.Now()
	app.ConnectJetLovers(t, nina)
	pulsetest.StoreFlights(t, app.DB, nina, pulsetest.FlightA())

	app.Clock.Set(first.Add(time.Hour))
	require.Equal(t, http.StatusNoContent, app.as(t, http.MethodDelete, targetJetLovers, "").Code)

	_, stored := app.Secrets.Value(nina, jetLoversSecret)
	assert.False(t, stored)
	assert.Equal(t, []string{pulsetest.JetLoversToken}, app.signOuts())
	assert.Equal(t, "not_connected", app.jetLoversState(t, nina))
	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina, "SELECT count(*) FROM jetlovers_flights"))

	app.Clock.Set(first.Add(2 * time.Hour))
	recorder := app.as(t, http.MethodPut, targetJetLovers, jetLoversSignInOK)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Equal(t, "connected", decode[jetLoversConnection](t, recorder).State)
	assert.Equal(t, 1, pulsetest.Count(t, app.DB, nina,
		"SELECT count(*) FROM jetlovers_connections WHERE connected_at = $1", first))

	assert.Equal(t, http.StatusNoContent,
		app.send(t, beka, http.MethodDelete, targetJetLovers, "", "").Code)
}

// PULSE-SC-157: No log line, no failure, no answer, and no secret holds the password,
// and none but the secret holds the token.
func TestNoLineHoldsThePasswordOrTheToken(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)

	connect := app.as(t, http.MethodPut, targetJetLovers, jetLoversSignInOK)
	require.Equal(t, http.StatusOK, connect.Code, connect.Body.String())

	app.JetLovers.FlightsStatuses = []int{http.StatusServiceUnavailable}
	require.NoError(t, app.JetLoversService.Sync(pulsetest.ActingAs(nina), app.Logger()))

	failed := app.as(t, http.MethodGet, targetJetLovers, "")
	require.NotNil(t, decode[jetLoversConnection](t, failed).Failure)

	app.JetLovers.FlightsStatuses = []int{http.StatusForbidden}
	require.NoError(t, app.JetLoversService.Sync(pulsetest.ActingAs(nina), app.Logger()))

	refused := app.as(t, http.MethodGet, targetJetLovers, "")

	everything := strings.Join([]string{
		app.Logs.String(), connect.Body.String(), failed.Body.String(), refused.Body.String(),
		strings.Join(app.Secrets.Values(), " "),
	}, " ")

	assert.NotContains(t, everything, pulsetest.JetLoversPassword)
	assert.NotContains(t, app.Logs.String(), pulsetest.JetLoversToken)
	assert.NotContains(t, app.Logs.String(), pulsetest.NinaEmail)
	assert.NotContains(t, refused.Body.String(), pulsetest.JetLoversToken)
	assert.Zero(t, pulsetest.Count(t, app.DB, nina, `
		SELECT count(*) FROM jetlovers_connections
		WHERE failure LIKE '%' || $1 || '%' OR failure LIKE '%' || $2 || '%'`,
		pulsetest.JetLoversPassword, pulsetest.JetLoversToken))
}
