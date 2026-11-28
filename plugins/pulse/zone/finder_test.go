package zone_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/plugins/pulse/zone"
)

// PULSE-SC-057: The finder names the zone of Tbilisi, New York, and Berlin with no
// network, and a point in the Atlantic gets a zone of -2 hours.
func TestTheFinderNamesTheZoneOfALocation(t *testing.T) {
	t.Parallel()

	finder, err := zone.NewFinder()
	require.NoError(t, err)

	assert.Equal(t, "Asia/Tbilisi", finder.Zone(41.7151, 44.8271).String())
	assert.Equal(t, "America/New_York", finder.Zone(40.7128, -74.0060).String())
	assert.Equal(t, "Europe/Berlin", finder.Zone(52.5200, 13.4050).String())

	moment := time.Date(2026, time.November, 24, 12, 0, 0, 0, time.UTC)
	atlantic := finder.Zone(0, -30)
	_, offset := moment.In(atlantic).Zone()
	assert.Equal(t, -2*60*60, offset)
	assert.Equal(t, "Etc/GMT+2", atlantic.String())
}

// PULSE-SC-057: A value of 22:00 Tbilisi on 24 November in New York has the local day
// 24 November, and its day ends at 05:00 UTC on 25 November.
func TestTheLocalDayIsTheDayAtTheLocation(t *testing.T) {
	t.Parallel()

	finder, err := zone.NewFinder()
	require.NoError(t, err)

	tbilisi, err := time.LoadLocation("Asia/Tbilisi")
	require.NoError(t, err)

	occurred := time.Date(2026, time.November, 24, 22, 0, 0, 0, tbilisi)
	day := zone.DayOf(occurred, finder.Zone(40.7128, -74.0060))

	assert.Equal(t, "2026-11-24", day.Date.Format(time.DateOnly))
	assert.Equal(t, time.Date(2026, time.November, 25, 5, 0, 0, 0, time.UTC), day.End.UTC())
}

// PULSE-SC-057: A zone name that the finder answers and the zone database lacks falls
// back to the zone of the longitude, under its IANA name.
func TestAnUnknownZoneFallsBackToTheLongitude(t *testing.T) {
	t.Parallel()

	location := zone.Fallback("", 44.8271)
	moment := time.Date(2026, time.November, 24, 12, 0, 0, 0, time.UTC)
	_, offset := moment.In(location).Zone()

	assert.Equal(t, 3*60*60, offset)
	assert.Equal(t, "Etc/GMT-3", location.String())
	assert.Equal(t, "Etc/GMT+2", zone.Fallback("Mars/Olympus", -30).String())
	assert.Equal(t, "Etc/GMT", zone.Fallback("", 0).String())
}
