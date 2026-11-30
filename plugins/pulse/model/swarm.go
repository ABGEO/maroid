package model

import "time"

// ConnectionState is the state of the connection of a person to Swarm or to JetLovers.
type ConnectionState string

// The states of a connection.
const (
	ConnectionConnected      ConnectionState = "connected"
	ConnectionNeedsReconnect ConnectionState = "needs_reconnect"
	ConnectionDisconnected   ConnectionState = "disconnected"
)

// SwarmConnection is the Swarm account of a person. The row outlives a disconnect, so
// it keeps the account and the first connection.
type SwarmConnection struct {
	ID          string          `db:"id"`
	SwarmUserID string          `db:"swarm_user_id"`
	State       ConnectionState `db:"state"`
	ConnectedAt time.Time       `db:"connected_at"`
	SyncedAt    *time.Time      `db:"synced_at"`
	FailedAt    *time.Time      `db:"failed_at"`
	Failure     *string         `db:"failure"`
	CreatedAt   time.Time       `db:"created_at"`
	UpdatedAt   time.Time       `db:"updated_at"`
}

// SwarmCategory is a kind of venue, as Swarm names it. It names no person.
type SwarmCategory struct {
	SwarmID    string  `db:"swarm_id"`
	Code       *int    `db:"code"`
	Name       string  `db:"name"`
	PluralName *string `db:"plural_name"`
	ShortName  *string `db:"short_name"`
	IconPrefix *string `db:"icon_prefix"`
	IconSuffix *string `db:"icon_suffix"`
}

// SwarmVenue is a venue of a Swarm check-in of a person, with the place that Swarm
// names for it.
type SwarmVenue struct {
	ID          string         `db:"id"`
	SwarmID     string         `db:"swarm_id"`
	Name        string         `db:"name"`
	Category    *SwarmCategory `db:"-"`
	Latitude    float64        `db:"latitude"`
	Longitude   float64        `db:"longitude"`
	City        *string        `db:"city"`
	Region      *string        `db:"region"`
	Country     *string        `db:"country"`
	CountryCode *string        `db:"country_code"`
}

// SwarmCheckin is one Swarm check-in of a person. OffsetMinutes is the offset of the
// local time at the venue from UTC.
type SwarmCheckin struct {
	ID            string     `db:"id"`
	SwarmID       string     `db:"swarm_id"`
	Venue         SwarmVenue `db:"-"`
	OccurredAt    time.Time  `db:"occurred_at"`
	OffsetMinutes int        `db:"offset_minutes"`
	Shout         *string    `db:"shout"`
}

// LocalDate answers the local day at the venue.
func (c SwarmCheckin) LocalDate() time.Time {
	local := c.OccurredAt.UTC().Add(time.Duration(c.OffsetMinutes) * time.Minute)

	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

// DayEnd answers the moment that the local day at the venue ends.
func (c SwarmCheckin) DayEnd() time.Time {
	return c.LocalDate().AddDate(0, 0, 1).Add(-time.Duration(c.OffsetMinutes) * time.Minute)
}

// SwarmLookup tracks the day weather of one Swarm check-in.
type SwarmLookup struct {
	Cell

	ID                 string      `db:"id"`
	CheckinID          string      `db:"checkin_id"`
	Zone               string      `db:"zone"`
	LocalDate          time.Time   `db:"local_date"`
	WeatherState       LookupState `db:"weather_state"`
	WeatherID          *string     `db:"weather_id"`
	WeatherFailures    int         `db:"weather_failures"`
	WeatherFailedSince *time.Time  `db:"weather_failed_since"`
	WeatherNextAt      time.Time   `db:"weather_next_at"`
	CreatedAt          time.Time   `db:"created_at"`
	UpdatedAt          time.Time   `db:"updated_at"`
}

// SwarmItem is a Swarm check-in as a page reads it: the venue, the name of its
// category, the place of the venue, and the day weather of its lookup.
type SwarmItem struct {
	Located

	ID            string    `db:"id"`
	OccurredAt    time.Time `db:"occurred_at"`
	OffsetMinutes int       `db:"offset_minutes"`
	Shout         *string   `db:"shout"`
	VenueName     string    `db:"venue_name"`
	Category      *string   `db:"category"`
	Latitude      float64   `db:"latitude"`
	Longitude     float64   `db:"longitude"`
}
