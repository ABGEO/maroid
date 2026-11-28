package handler_test

import (
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

// TestMain runs the handlers in a process zone other than UTC, as a hub on a laptop
// does, so a moment that a route does not convert shows its offset.
func TestMain(m *testing.M) {
	time.Local = pulsetest.Tbilisi() //nolint:gosmopolitan // the hub reads the zone of its process.

	os.Exit(m.Run())
}

// moments collects every string member whose name ends in _at, or is paused_until.
func moments(node any, found map[string]string, path string) {
	switch typed := node.(type) {
	case map[string]any:
		for key, child := range typed {
			text, isText := child.(string)
			if isText && (strings.HasSuffix(key, "_at") || key == "paused_until") {
				found[path+"/"+key] = text
			}

			moments(child, found, path+"/"+key)
		}
	case []any:
		for _, child := range typed {
			moments(child, found, path+"/item")
		}
	}
}

// RES-001: Every moment of every route of pulse travels in UTC, with the suffix Z.
func TestEveryMomentTravelsInUTC(t *testing.T) {
	t.Parallel()

	app := newAPI(t)
	app.TurnOn(t, nina)
	question := answerLocation(t, app)
	app.LookupAt(t, nina, pulsetest.At(25, 0, 5))
	_, err := app.Settings.Put(pulsetest.ActingAs(nina), true, new(pulsetest.At(30, 0, 0)), nil)
	require.NoError(t, err)

	round := pulsetest.ID(t, app.DB, nina, "SELECT id::text FROM rounds LIMIT 1")
	targets := []string{
		"/settings",
		targetQuestions,
		targetCheckins,
		"/rounds",
		"/rounds/" + round,
		"/questions/" + question + "/values?from=2026-11-24&to=2026-11-24",
		"/locations?from=2026-11-24&to=2026-11-24",
	}

	found := map[string]string{}

	for _, target := range targets {
		recorder := app.as(t, http.MethodGet, target, "")
		require.Equal(t, http.StatusOK, recorder.Code, target)
		moments(decode[any](t, recorder), found, target)
	}

	paths := strings.Join(slices.Collect(maps.Keys(found)), " ")
	for _, key := range []string{"paused_until", "occurrence_at", "occurred_at", "answered_at"} {
		assert.Contains(t, paths, key)
	}

	for path, moment := range found {
		assert.True(t, strings.HasSuffix(moment, "Z"), "%s is %s", path, moment)
	}
}
