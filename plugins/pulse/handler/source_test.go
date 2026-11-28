package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/handler"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/round"
)

type placeBody struct {
	State       string  `json:"state"`
	City        *string `json:"city"`
	Region      *string `json:"region"`
	Country     *string `json:"country"`
	CountryCode *string `json:"country_code"`
}

type weatherBody struct {
	State          string   `json:"state"`
	Date           *string  `json:"date"`
	Condition      *string  `json:"condition"`
	TemperatureMax *float64 `json:"temperature_max"`
	TemperatureMin *float64 `json:"temperature_min"`
	Precipitation  *float64 `json:"precipitation"`
	Sunshine       *float64 `json:"sunshine"`
}

type locatedValue struct {
	ID      string       `json:"id"`
	Place   *placeBody   `json:"place"`
	Weather *weatherBody `json:"weather"`
}

type sourceBody struct {
	Attribution string `json:"attribution"`
	URL         string `json:"url"`
}

// answerLocation answers the location question of "Evening" of 24 November at Vake,
// and answers the id of the question.
func answerLocation(t *testing.T, app *api) string {
	t.Helper()

	app.TickAt(t, nina, pulsetest.At(24, 22, 0))
	require.Empty(
		t,
		app.Press(t, pulsetest.At(24, 22, 1), app.Messenger.Last().ID, round.ValueStart),
	)

	for range 9 {
		require.Empty(
			t,
			app.Press(t, pulsetest.At(24, 22, 2), app.Messenger.Last().ID, round.ValueSkip),
		)
	}

	app.Reply(t, pulsetest.At(24, 22, 3), message.Reply{
		Message:  app.Messenger.Last().ID,
		Location: &message.Location{Latitude: 41.7151, Longitude: 44.8271},
	})

	return app.QuestionID(t, "Where are you?")
}

func (app *api) locatedValues(t *testing.T, question string) map[string]locatedValue {
	t.Helper()

	recorder := app.as(t, http.MethodGet,
		"/questions/"+question+"/values?from=2026-11-24&to=2026-11-24", "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	values := map[string]locatedValue{}
	for _, item := range decode[page[locatedValue]](t, recorder).Items {
		values[item.ID] = item
	}

	return values
}

//nolint:gochecknoglobals // the answers of the scenario.
var (
	notYetPlace   = &placeBody{State: "not_yet"}
	notYetWeather = &weatherBody{State: "not_yet"}
	tbilisi       = &placeBody{
		State: "known", City: new("Tbilisi"), Region: new("Tbilisi"),
		Country: new("Georgia"), CountryCode: new("GE"),
	}
	rain = &weatherBody{
		State: "known", Date: new("2026-11-24"), Condition: new("rain"),
		TemperatureMax: new(12.1), TemperatureMin: new(4.3), Precipitation: new(3.2),
		Sunshine: new(5.0),
	}
)

// onlyValue answers the id of the one value of the question on 24 November.
func (app *api) onlyValue(t *testing.T, question string) string {
	t.Helper()

	values := app.locatedValues(t, question)
	require.Len(t, values, 1)

	for id := range values {
		return id
	}

	return ""
}

// PULSE-SC-063: A location value reads not yet before the lookup and before its day
// ends, then its place and its weather, then no place for a cell that has none.
func TestALocationValueCarriesItsPlaceAndWeather(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	question := answerLocation(t, app)
	answered := app.onlyValue(t, question)

	notYet := locatedValue{ID: answered, Place: notYetPlace, Weather: notYetWeather}
	assert.Equal(t, notYet, app.locatedValues(t, question)[answered])

	app.LookupAt(t, nina, pulsetest.At(24, 23, 5))
	assert.Equal(t, notYet, app.locatedValues(t, question)[answered])

	app.LookupAt(t, nina, pulsetest.At(25, 0, 5))
	assert.Equal(t, locatedValue{ID: answered, Place: tbilisi, Weather: rain},
		app.locatedValues(t, question)[answered])

	app.Places.Answer = func(model.Cell) (model.Place, error) {
		return model.Place{}, errs.ErrNoPlace
	}
	sea := app.AddLocation(t, pulsetest.At(24, 21, 0), 42.50, 34.00)

	app.LookupAt(t, nina, pulsetest.At(25, 6, 5))
	assert.Equal(t, &placeBody{State: "no_place"}, app.locatedValues(t, question)[sea].Place)
}

// PULSE-SC-063: The rounds read the place and the weather of the location value.
func TestTheRoundsCarryThePlaceAndWeather(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	question := answerLocation(t, app)
	answered := app.onlyValue(t, question)
	app.LookupAt(t, nina, pulsetest.At(25, 0, 5))

	var fromRound *value

	for _, item := range app.rounds(t, "") {
		for _, asked := range item.Questions {
			if asked.QuestionID == question {
				fromRound = asked.Value
			}
		}
	}

	require.NotNil(t, fromRound)
	assert.Equal(t, answered, fromRound.ID)
	assert.Equal(t, tbilisi, fromRound.Place)
	assert.Equal(t, rain, fromRound.Weather)
}

// PULSE-SC-063: The sources name the two default attributions.
func TestTheSourcesNameTheAttributions(t *testing.T) {
	t.Parallel()

	app := newAPI(t)

	recorder := app.as(t, http.MethodGet, "/sources", "")
	require.Equal(t, http.StatusOK, recorder.Code)

	sources := decode[map[string]sourceBody](t, recorder)
	assert.Equal(t, sourceBody{
		Attribution: "© OpenStreetMap contributors",
		URL:         "https://www.openstreetmap.org/copyright",
	}, sources["place"])
	assert.Equal(t, sourceBody{
		Attribution: "Weather data by Open-Meteo.com",
		URL:         "https://open-meteo.com/",
	}, sources["weather"])
}

type mapSourceBody struct {
	Attribution string `json:"attribution"`
	URL         string `json:"url"`
	TileURL     string `json:"tile_url"`
	MaxZoom     int    `json:"max_zoom"`
}

func readMapSource(t *testing.T, cfg config.Config) mapSourceBody {
	t.Helper()

	route := handler.NewSourceHandler(cfg).Routes()[0]
	recorder := httptest.NewRecorder()
	route.Handler(recorder, httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/sources", nil))
	require.Equal(t, http.StatusOK, recorder.Code)

	return decode[struct {
		Map mapSourceBody `json:"map"`
	}](t, recorder).Map
}

// PULSE-SC-076: The sources name the default tile source of OpenStreetMap, or the
// address that the configuration gives.
func TestTheSourcesNameTheTileSource(t *testing.T) {
	t.Parallel()

	assert.Equal(t, mapSourceBody{
		Attribution: "© OpenStreetMap contributors",
		URL:         "https://www.openstreetmap.org/copyright",
		TileURL:     "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
		MaxZoom:     19,
	}, readMapSource(t, defaultConfig()))

	configured := defaultConfig()
	configured.Map.TileURL = "https://tiles.example.com/{z}/{x}/{y}.png"
	assert.Equal(t, configured.Map.TileURL, readMapSource(t, configured).TileURL)
}
