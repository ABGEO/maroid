package job_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
)

const (
	newYorkLat = 40.7128
	newYorkLng = -74.0060
)

func newYorkCheckin(occurred time.Time) model.SwarmCheckin {
	checkin := pulsetest.Checkin("ny", occurred)
	checkin.Venue = model.SwarmVenue{
		SwarmID: "ny", Name: "Cafe", Latitude: newYorkLat, Longitude: newYorkLng,
	}
	checkin.OffsetMinutes = -300

	return checkin
}

// PULSE-SC-126: A Swarm check-in takes the local day of its offset and the zone of its
// venue, and shares one day weather with a location value of the same cell and day.
func TestASwarmCheckinSharesTheDayWeather(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, pulsetest.Nina)

	occurred := time.Date(2026, time.November, 24, 18, 0, 0, 0, time.UTC)
	pulsetest.StoreSwarm(t, pulse.DB, pulsetest.Nina, newYorkCheckin(occurred))
	pulse.AddLocation(t, occurred.Add(-time.Hour), newYorkLat, newYorkLng)

	pulse.LookupAt(t, pulsetest.Nina, time.Date(2026, time.November, 25, 5, 5, 0, 0, time.UTC))

	assert.Equal(t, 1, pulsetest.Count(t, pulse.DB, pulsetest.Nina, `
		SELECT count(*) FROM swarm_lookups
		WHERE local_date = '2026-11-24' AND zone = 'America/New_York' AND weather_state = 'done'`))
	assert.Equal(t, 1, pulse.Weathers.Calls())
	assert.Equal(
		t,
		1,
		pulsetest.Count(t, pulse.DB, pulsetest.Nina, "SELECT count(*) FROM day_weathers"),
	)
	assert.Equal(t, 1, pulsetest.Count(t, pulse.DB, pulsetest.Nina, `
		SELECT count(*) FROM swarm_lookups s JOIN location_lookups l ON l.weather_id = s.weather_id`))
}

// PULSE-SC-127: A Swarm check-in of a day that has not ended waits, and one older than
// the reach of the weather source is unknown with no request.
func TestASwarmCheckinWaitsForItsDayAndAnOldOneIsUnknown(t *testing.T) {
	t.Parallel()

	pulse := pulsetest.New(t)
	pulse.TurnOn(t, pulsetest.Nina)
	pulsetest.StoreSwarm(t, pulse.DB, pulsetest.Nina,
		pulsetest.Checkin("today", pulsetest.At(24, 12, 0)),
		pulsetest.Checkin("old", time.Date(2023, time.May, 1, 8, 0, 0, 0, time.UTC)))

	pulse.LookupAt(t, pulsetest.Nina, pulsetest.At(24, 23, 0))

	assert.Equal(
		t,
		1,
		pulsetest.Count(t, pulse.DB, pulsetest.Nina, "SELECT count(*) FROM swarm_lookups"),
	)
	assert.Equal(t, 1, pulsetest.Count(t, pulse.DB, pulsetest.Nina, `
		SELECT count(*) FROM swarm_lookups l JOIN swarm_checkins c ON c.id = l.checkin_id
		WHERE c.swarm_id = 'old' AND l.weather_state = 'unknown' AND l.local_date = '2023-05-01'`))
	assert.Zero(t, pulse.Weathers.Calls())
}
