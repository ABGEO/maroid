// Package zone finds the time zone of a coordinate with no request to a service.
package zone

import (
	"fmt"
	"math"
	"time"

	"github.com/ringsaturn/tzf/v2"
)

const (
	degreesPerHour = 15
	secondsPerHour = 60 * 60
)

// Finder answers the time zone of a coordinate from data that the plugin embeds.
type Finder struct {
	names tzf.F
}

// NewFinder builds the finder. It is expensive, so the plugin builds one and shares it.
func NewFinder() (*Finder, error) {
	names, err := tzf.NewEmbeddedFinder()
	if err != nil {
		return nil, fmt.Errorf("building the time zone finder: %w", err)
	}

	return &Finder{names: names}, nil
}

// Zone answers the time zone of the coordinate.
func (f *Finder) Zone(latitude float64, longitude float64) *time.Location {
	return Fallback(f.names.GetTimezoneName(longitude, latitude), longitude)
}

// Fallback loads the zone of the name. An empty name, or a name that the zone
// database lacks, answers the zone Etc/GMT of the longitude.
func Fallback(name string, longitude float64) *time.Location {
	if name != "" {
		if location, err := time.LoadLocation(name); err == nil {
			return location
		}
	}

	hours := int(math.Round(longitude / degreesPerHour))

	return time.FixedZone(etcName(hours), hours*secondsPerHour)
}

// etcName names the zone of the offset in the area Etc of the IANA database, whose
// names invert the sign: 3 hours east of UTC is Etc/GMT-3.
func etcName(hours int) string {
	if hours == 0 {
		return "Etc/GMT"
	}

	return fmt.Sprintf("Etc/GMT%+d", -hours)
}

// Day is the calendar day of a moment at a location, and the moment it ends.
type Day struct {
	Date time.Time
	End  time.Time
}

// DayOf answers the day of the moment in the zone.
func DayOf(moment time.Time, location *time.Location) Day {
	local := moment.In(location)
	year, month, date := local.Date()

	return Day{
		Date: time.Date(year, month, date, 0, 0, 0, 0, time.UTC),
		End:  time.Date(year, month, date+1, 0, 0, 0, 0, location),
	}
}
