package job_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/abgeo/maroid/plugins/pulse/job"
)

// PULSE-SC-070: The place limiter spaces five reservations of one moment 15 seconds
// apart, so it allows 4 requests in any minute.
func TestThePlaceLimiterAllowsFourRequestsAMinute(t *testing.T) {
	t.Parallel()

	limiter := job.NewPlaceLimiter()
	moment := time.Date(2026, time.November, 25, 0, 5, 0, 0, time.UTC)

	waits := make([]time.Duration, 0, 5)
	for range 5 {
		waits = append(waits, limiter.ReserveN(moment, 1).DelayFrom(moment))
	}

	assert.Equal(t, []time.Duration{
		0, 15 * time.Second, 30 * time.Second, 45 * time.Second, 60 * time.Second,
	}, waits)
}
