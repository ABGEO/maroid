package service_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

const (
	tbilisiPlace = `{"place_id":1,"address":{"city":"Tbilisi","state":"Tbilisi",` +
		`"country":"Georgia","country_code":"ge"}}`
	rainyDay = `{"daily":{"time":["2026-11-24"],"temperature_2m_max":[12.1],` +
		`"temperature_2m_min":[4.3],"temperature_2m_mean":[8.0],"precipitation_sum":[3.2],` +
		`"snowfall_sum":[0.0],"sunshine_duration":[18000],"wind_speed_10m_max":[14.4],` +
		`"weather_code":[63]}}`
)

//nolint:gochecknoglobals // the cell of the scenarios.
var (
	vake = model.Cell{Latitude: 41.72, Longitude: 44.83}
	day  = time.Date(2026, time.November, 24, 0, 0, 0, 0, time.UTC)
)

// recorder serves one answer and keeps the last request.
type recorder struct {
	mu      sync.Mutex
	request *http.Request
	status  int
	body    string
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.request = req.Clone(req.Context())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(r.status)
	_, _ = w.Write([]byte(r.body))
}

func (r *recorder) last() *http.Request {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.request
}

func serve(t *testing.T, status int, body string) (*recorder, string) {
	t.Helper()

	handler := &recorder{status: status, body: body}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return handler, server.URL
}

func placeClient(address string) *service.PlaceClient {
	return service.NewPlaceClient(
		config.PlaceConfig{BaseURL: address, Timeout: time.Second},
		"0.2.0",
	)
}

func weatherClient(address string) *service.WeatherClient {
	return service.NewWeatherClient(config.WeatherConfig{BaseURL: address, Timeout: time.Second})
}

// PULSE-SC-065: The place request carries the cell at two decimals and names Maroid,
// with no cookie and no header of the hub.
func TestThePlaceRequestCarriesTheCell(t *testing.T) {
	t.Parallel()

	handler, address := serve(t, http.StatusOK, tbilisiPlace)

	place, err := placeClient(address).Reverse(t.Context(), vake)
	require.NoError(t, err)

	request := handler.last()
	assert.Equal(t, "/reverse", request.URL.Path)
	assert.Equal(t, url.Values{
		"lat": {"41.72"}, "lon": {"44.83"}, "format": {"jsonv2"}, "zoom": {"10"},
		"layer": {"address"}, "addressdetails": {"1"},
	}, request.URL.Query())
	assert.Equal(t, "Maroid/0.2.0 (pulse place lookup)", request.Header.Get("User-Agent"))
	assert.Equal(t, "en", request.Header.Get("Accept-Language"))
	assertNoIdentity(t, request)

	assert.Equal(t, model.Place{
		Cell:        vake,
		Found:       true,
		City:        new("Tbilisi"),
		Region:      new("Tbilisi"),
		Country:     new("Georgia"),
		CountryCode: new("GE"),
	}, place)
}

// PULSE-SC-065: The weather request carries the cell at two decimals, the zone, and
// one day, with no cookie and no header of the hub.
func TestTheWeatherRequestCarriesTheCell(t *testing.T) {
	t.Parallel()

	handler, address := serve(t, http.StatusOK, rainyDay)

	weather, err := weatherClient(address).Day(t.Context(), vake, "Asia/Tbilisi", day)
	require.NoError(t, err)

	request := handler.last()
	query := request.URL.Query()
	assert.Equal(t, "/v1/forecast", request.URL.Path)
	assert.Equal(t, "41.72", query.Get("latitude"))
	assert.Equal(t, "44.83", query.Get("longitude"))
	assert.Equal(t, "Asia/Tbilisi", query.Get("timezone"))
	assert.Equal(t, "2026-11-24", query.Get("start_date"))
	assert.Equal(t, "2026-11-24", query.Get("end_date"))
	assertNoIdentity(t, request)

	assert.Equal(t, model.DayWeather{
		Cell:            vake,
		LocalDate:       day,
		TemperatureMax:  12.1,
		TemperatureMin:  4.3,
		TemperatureMean: 8.0,
		PrecipitationMM: 3.2,
		SnowfallCM:      0,
		SunshineHours:   5.0,
		WindSpeedMaxKMH: 14.4,
		Condition:       model.ConditionRain,
	}, weather)
}

// PULSE-SC-065: A status 500 answers the error of the source with the status and the
// body.
func TestAFailedStatusNamesTheSource(t *testing.T) {
	t.Parallel()

	_, address := serve(t, http.StatusInternalServerError, `{"reason":"down"}`)

	_, err := placeClient(address).Reverse(t.Context(), vake)
	require.ErrorIs(t, err, errs.ErrPlaceSource)
	require.ErrorContains(t, err, "[500]")
	require.ErrorContains(t, err, `{"reason":"down"}`)

	_, err = weatherClient(address).Day(t.Context(), vake, "Asia/Tbilisi", day)
	require.ErrorIs(t, err, errs.ErrWeatherSource)
	assert.ErrorContains(t, err, "[500]")
}

// PULSE-SC-065: A request that fails names no address, so the log carries no
// coordinate.
func TestAFailedRequestNamesNoCoordinate(t *testing.T) {
	t.Parallel()

	_, err := placeClient("http://127.0.0.1:1").Reverse(t.Context(), vake)
	require.ErrorIs(t, err, errs.ErrPlaceSource)
	assert.NotContains(t, err.Error(), "41.72")
}

// PULSE-SC-056: The place source that cannot geocode the cell answers ErrNoPlace.
func TestAnAnswerWithNoAddressIsNoPlace(t *testing.T) {
	t.Parallel()

	_, address := serve(t, http.StatusOK, `{"error":"Unable to geocode"}`)

	_, err := placeClient(address).Reverse(t.Context(), model.Cell{Latitude: 42.5, Longitude: 34})
	require.ErrorIs(t, err, errs.ErrNoPlace)
}

// PULSE-SC-056: An address that names no city, no region, and no country is no place.
func TestAnAddressWithNoPartIsNoPlace(t *testing.T) {
	t.Parallel()

	_, address := serve(t, http.StatusOK, `{"address":{"road":"Rustaveli Avenue"}}`)

	_, err := placeClient(address).Reverse(t.Context(), vake)
	require.ErrorIs(t, err, errs.ErrNoPlace)
}

// PULSE-SC-055: A place with no city keeps the region, and a village is the city.
func TestThePlaceTakesTheFirstPartOfEachKind(t *testing.T) {
	t.Parallel()

	answers := map[string]model.Place{
		`{"address":{"state":"Kakheti","country":"Georgia","country_code":"ge"}}`: {
			Cell: vake, Found: true, Region: new("Kakheti"), Country: new("Georgia"),
			CountryCode: new("GE"),
		},
		`{"address":{"village":"Sighnaghi","county":"Sighnaghi Municipality","country":"Georgia"}}`: {
			Cell:    vake,
			Found:   true,
			City:    new("Sighnaghi"),
			Region:  new("Sighnaghi Municipality"),
			Country: new("Georgia"),
		},
	}

	for body, want := range answers {
		_, address := serve(t, http.StatusOK, body)

		place, err := placeClient(address).Reverse(t.Context(), vake)
		require.NoError(t, err)
		assert.Equal(t, want, place, body)
	}
}

// PULSE-SC-055: A null value, a weather code outside the table, or another day fails
// the weather lookup.
func TestAnIncompleteDayFailsTheWeather(t *testing.T) {
	t.Parallel()

	bodies := []string{
		`{"daily":{"time":["2026-11-24"],"temperature_2m_max":[null]}}`,
		`{"daily":{"time":[]}}`,
		`not json`,
		`{"daily":{"time":["2026-11-23"],"temperature_2m_max":[12.1],"temperature_2m_min":[4.3],` +
			`"temperature_2m_mean":[8.0],"precipitation_sum":[3.2],"snowfall_sum":[0],` +
			`"sunshine_duration":[18000],"wind_speed_10m_max":[14.4],"weather_code":[63]}}`,
		`{"daily":{"time":["2026-11-24"],"temperature_2m_max":[12.1],"temperature_2m_min":[4.3],` +
			`"temperature_2m_mean":[8.0],"precipitation_sum":[3.2],"snowfall_sum":[0],` +
			`"sunshine_duration":[18000],"wind_speed_10m_max":[14.4],"weather_code":[4]}}`,
	}

	for _, body := range bodies {
		_, address := serve(t, http.StatusOK, body)

		_, err := weatherClient(address).Day(t.Context(), vake, "Asia/Tbilisi", day)
		assert.ErrorIs(t, err, errs.ErrWeatherSource, body)
	}
}

func assertNoIdentity(t *testing.T, request *http.Request) {
	t.Helper()

	assert.Empty(t, request.Header.Get("Cookie"))
	assert.Empty(t, request.Header.Get("Authorization"))
	assert.Empty(t, request.Header.Get("X-Flow-Id"))
}

// compressing serves the body as Open-Meteo does: zlib under deflate when the client
// offers deflate, else gzip when the client offers gzip.
func compressing(t *testing.T, body string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var encoded bytes.Buffer

		offered := r.Header.Get("Accept-Encoding")

		switch {
		case strings.Contains(offered, "deflate"):
			writer := zlib.NewWriter(&encoded)
			_, _ = writer.Write([]byte(body))
			_ = writer.Close()

			w.Header().Set("Content-Encoding", "deflate")
		case strings.Contains(offered, "gzip"):
			writer := gzip.NewWriter(&encoded)
			_, _ = writer.Write([]byte(body))
			_ = writer.Close()

			w.Header().Set("Content-Encoding", "gzip")
		default:
			encoded.WriteString(body)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded.Bytes())
	}))
	t.Cleanup(server.Close)

	return server.URL
}

// PULSE-SC-055: The two clients read a compressed answer of the source.
func TestTheClientsReadACompressedAnswer(t *testing.T) {
	t.Parallel()

	weather, err := weatherClient(
		compressing(t, rainyDay),
	).Day(t.Context(), vake, "Asia/Tbilisi", day)
	require.NoError(t, err)
	assert.Equal(t, model.ConditionRain, weather.Condition)
	assert.InDelta(t, 12.1, weather.TemperatureMax, 0.001)

	place, err := placeClient(compressing(t, tbilisiPlace)).Reverse(t.Context(), vake)
	require.NoError(t, err)
	assert.Equal(t, new("Tbilisi"), place.City)
}
