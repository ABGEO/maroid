package service_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

func jetLoversClient(t *testing.T) (*pulsetest.JetLovers, *service.JetLoversClient) {
	t.Helper()

	fake, address := pulsetest.NewJetLovers(t)

	return fake, service.NewJetLoversClient(
		config.JetLoversConfig{APIURL: address, Timeout: time.Second},
	)
}

// PULSE-SC-136: The sign in posts the email and the password, and answers the token
// and the JetLovers user id.
func TestTheSignInAnswersTheTokenAndTheAccount(t *testing.T) {
	t.Parallel()

	fake, client := jetLoversClient(t)

	token, account, err := client.SignIn(
		t.Context(),
		pulsetest.NinaEmail,
		pulsetest.JetLoversPassword,
	)
	require.NoError(t, err)
	assert.Equal(t, pulsetest.JetLoversToken, token)
	assert.Equal(t, int64(pulsetest.NinaJetLoversID), account)

	requests := fake.Requests()
	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/login/email", requests[0].Path)

	var body map[string]string
	require.NoError(t, json.Unmarshal([]byte(requests[0].Body), &body))
	assert.Equal(t, map[string]string{
		"email": pulsetest.NinaEmail, "password": pulsetest.JetLoversPassword,
	}, body)
}

// PULSE-SC-137: A sign in that JetLovers answers with 401 or 422 is refused, and
// another status is a failure of the source.
func TestASignInThatJetLoversRejectsAnswersRefused(t *testing.T) {
	t.Parallel()

	for status, want := range map[int]error{
		http.StatusUnauthorized:        errs.ErrJetLoversRefused,
		http.StatusUnprocessableEntity: errs.ErrJetLoversRefused,
		http.StatusServiceUnavailable:  errs.ErrJetLoversSource,
	} {
		fake, client := jetLoversClient(t)
		fake.SignInStatus = status

		_, _, err := client.SignIn(t.Context(), pulsetest.NinaEmail, pulsetest.JetLoversPassword)

		require.ErrorIs(t, err, want, status)
		assert.NotContains(t, err.Error(), pulsetest.JetLoversPassword)
		assert.NotContains(t, err.Error(), pulsetest.NinaEmail)
	}
}

// PULSE-SC-141: A page asks the oldest date first, with the token in the header and no
// scheme, and answers the count of pages.
func TestAPageOfFlightsAsksTheOldestFirst(t *testing.T) {
	t.Parallel()

	fake, client := jetLoversClient(t)
	fake.Hold(pulsetest.Flights(21)...)

	got, err := client.Flights(t.Context(), pulsetest.JetLoversToken, pulsetest.NinaJetLoversID, 2)
	require.NoError(t, err)

	request := fake.Requests()[0]
	assert.Equal(t, "/users/501/flights", request.Path)
	assert.Equal(t, pulsetest.JetLoversToken, request.Authorization)
	assert.Equal(t, "2", request.Query.Get("page"))
	assert.Equal(t, "dt", request.Query.Get("order_by"))
	assert.Equal(t, "asc", request.Query.Get("order_dir"))
	assert.NotContains(t, request.Query.Encode(), pulsetest.JetLoversToken)

	assert.Equal(t, 2, got.TotalPages)
	assert.Equal(t, 1, got.Read)
	require.Len(t, got.Flights, 1)
	assert.Equal(t, int64(10_020), got.Flights[0].JetLoversID)
}

// PULSE-SC-142: A read that JetLovers answers with 403 is refused, and a 503 is a
// failure of the source that names the status and no token.
func TestAReadAnswersRefusedOrTheSource(t *testing.T) {
	t.Parallel()

	fake, client := jetLoversClient(t)
	fake.FlightsStatuses = []int{http.StatusServiceUnavailable, http.StatusForbidden}

	_, err := client.Flights(t.Context(), pulsetest.JetLoversToken, pulsetest.NinaJetLoversID, 1)
	require.ErrorIs(t, err, errs.ErrJetLoversSource)
	require.NotErrorIs(t, err, errs.ErrJetLoversRefused)
	assert.Contains(t, err.Error(), "503")
	assert.NotContains(t, err.Error(), pulsetest.JetLoversToken)

	_, err = client.Flights(t.Context(), pulsetest.JetLoversToken, pulsetest.NinaJetLoversID, 1)
	require.ErrorIs(t, err, errs.ErrJetLoversRefused)
}

// PULSE-SC-156: Five reads arrive at JetLovers at least one second apart.
func TestTheReadsOfJetLoversWaitOneSecond(t *testing.T) {
	t.Parallel()

	fake, client := jetLoversClient(t)
	fake.Hold(pulsetest.Flights(100)...)

	for page := 1; page <= 5; page++ {
		_, err := client.Flights(
			t.Context(),
			pulsetest.JetLoversToken,
			pulsetest.NinaJetLoversID,
			page,
		)
		require.NoError(t, err)
	}

	requests := fake.Requests()
	require.Len(t, requests, 5)

	const tolerance = 10 * time.Millisecond

	for i := 1; i < len(requests); i++ {
		assert.GreaterOrEqual(t, requests[i].At.Sub(requests[i-1].At), time.Second-tolerance, i)
	}
}
