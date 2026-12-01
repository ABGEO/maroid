package health_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/abgeo/maroid/plugins/pulse/health"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

// PULSE-SC-159: a key holds 1 to 32 lowercase letters, digits, or _, with a letter
// first.
func TestValidKey(t *testing.T) {
	t.Parallel()

	longest := "a" + strings.Repeat("b", 31)

	for _, key := range []string{"steps", "resting_heart_rate", "a", longest} {
		assert.True(t, health.ValidKey(key), key)
	}

	for _, key := range []string{"Steps", "1steps", "steps-day", "steps today", "", longest + "c"} {
		assert.False(t, health.ValidKey(key), key)
	}
}

// PULSE-SC-178: a metric is stale 48 hours after the later of its question and its
// last receipt.
func TestStale(t *testing.T) {
	t.Parallel()

	at := func(day, hour, minute int) time.Time {
		return time.Date(2026, time.December, day, hour, minute, 0, 0, time.UTC)
	}
	november := func(day, hour int) *time.Time {
		moment := time.Date(2026, time.November, day, hour, 0, 0, 0, time.UTC)

		return &moment
	}
	pointer := func(moment time.Time) *time.Time { return &moment }
	now := at(3, 9, 31)

	cases := []struct {
		name     string
		linked   time.Time
		received *time.Time
		stale    bool
	}{
		{"48 hours after the receipt", *november(1, 10), pointer(at(1, 9, 31)), true},
		{"one minute short", *november(1, 10), pointer(at(1, 9, 32)), false},
		{"48 hours after the question", at(1, 9, 31), nil, true},
		{"a question of yesterday", at(2, 10, 0), nil, false},
		{"a question after the receipt", at(2, 10, 0), november(1, 10), false},
	}

	for _, item := range cases {
		metric := model.HealthMetric{Key: "steps", LinkedAt: item.linked, ReceivedAt: item.received}

		assert.Equal(t, item.stale, health.Stale(metric, now), item.name)
	}
}
