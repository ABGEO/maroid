package health

import (
	"regexp"
	"time"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

// StaleAfter is the time after the later of the question and the last receipt at
// which the deck warns that the values of a metric stopped. One missed morning is
// normal.
const StaleAfter = 48 * time.Hour

// KeyRule is the detail of a refused key, as the person reads it.
const KeyRule = "must be 1 to 32 lowercase letters, digits, or _, with a letter first"

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

// ValidKey reports whether the key names a metric as a push carries it.
func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

// Stale reports whether a metric received nothing for StaleAfter, counted from the
// later of the moment its question was set and its last receipt.
func Stale(metric model.HealthMetric, now time.Time) bool {
	since := metric.LinkedAt
	if metric.ReceivedAt != nil && metric.ReceivedAt.After(since) {
		since = *metric.ReceivedAt
	}

	return now.Sub(since) >= StaleAfter
}
