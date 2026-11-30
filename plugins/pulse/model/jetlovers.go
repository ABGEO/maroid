package model

import "time"

// JetLoversConnection is the JetLovers account of a person. The row outlives a
// disconnect, so it keeps the account and the first connection.
type JetLoversConnection struct {
	ID              string          `db:"id"`
	JetLoversUserID int64           `db:"jetlovers_user_id"`
	State           ConnectionState `db:"state"`
	ConnectedAt     time.Time       `db:"connected_at"`
	SyncedAt        *time.Time      `db:"synced_at"`
	FailedAt        *time.Time      `db:"failed_at"`
	Failure         *string         `db:"failure"`
	CreatedAt       time.Time       `db:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at"`
}

// JetLoversAirline is an airline as JetLovers names it. It names no person.
type JetLoversAirline struct {
	ID          string  `db:"id"`
	JetLoversID int     `db:"jetlovers_id"`
	Name        string  `db:"name"`
	IATA        *string `db:"iata"`
	ICAO        *string `db:"icao"`
	Country     *string `db:"country"`
}

// JetLoversAircraft is an aircraft type as JetLovers names it. It names no person.
type JetLoversAircraft struct {
	ID   string `db:"id"`
	Code string `db:"code"`
	Name string `db:"name"`
}

// JetLoversAirport is an airport of a flight of a person.
type JetLoversAirport struct {
	ID          string  `db:"id"`
	Code        string  `db:"code"`
	Name        string  `db:"name"`
	City        *string `db:"city"`
	Country     *string `db:"country"`
	CountryCode *string `db:"country_code"`
	Latitude    float64 `db:"latitude"`
	Longitude   float64 `db:"longitude"`
}

// The words of a flight that JetLovers gives as codes.
const (
	FlightClassEconomy        = "economy"
	FlightClassPremiumEconomy = "premium_economy"
	FlightClassBusiness       = "business"
	FlightClassFirst          = "first"
	FlightClassPrivateJet     = "private_jet"
	FlightClassPilot          = "pilot"
	FlightClassCrew           = "crew"

	FlightReasonLeisure  = "leisure"
	FlightReasonBusiness = "business"
	FlightReasonCrew     = "crew"
	FlightReasonPilot    = "pilot"

	SeatTypeWindow   = "window"
	SeatTypeMiddle   = "middle"
	SeatTypeAisle    = "aisle"
	SeatTypePilot    = "pilot"
	SeatTypeJumpseat = "jumpseat"
)

// JetLoversFlight is one flight of a person, as a read of JetLovers gives it.
// FlownOn is a day with no zone, at midnight UTC.
type JetLoversFlight struct {
	ID            string             `db:"id"`
	JetLoversID   int64              `db:"jetlovers_id"`
	FlownOn       time.Time          `db:"flown_on"`
	Departure     JetLoversAirport   `db:"departure"`
	Arrival       JetLoversAirport   `db:"arrival"`
	Airline       *JetLoversAirline  `db:"airline"`
	Aircraft      *JetLoversAircraft `db:"aircraft"`
	FlightNumber  *int               `db:"flight_number"`
	Registration  *string            `db:"registration"`
	DistanceMiles int                `db:"distance_miles"`
	Class         *string            `db:"class"`
	Reason        *string            `db:"reason"`
	SeatType      *string            `db:"seat_type"`
	Seat          *string            `db:"seat"`
	EnteredAt     *time.Time         `db:"entered_at"`
}

// JetLoversItem is a flight as a page reads it, with its airports, the name and the
// codes of its airline, and its aircraft.
type JetLoversItem struct {
	ID            string           `db:"id"`
	FlownOn       time.Time        `db:"flown_on"`
	Departure     JetLoversAirport `db:"departure"`
	Arrival       JetLoversAirport `db:"arrival"`
	AirlineName   *string          `db:"airline_name"`
	AirlineIATA   *string          `db:"airline_iata"`
	AirlineICAO   *string          `db:"airline_icao"`
	AircraftCode  *string          `db:"aircraft_code"`
	AircraftName  *string          `db:"aircraft_name"`
	FlightNumber  *int             `db:"flight_number"`
	Registration  *string          `db:"registration"`
	DistanceMiles int              `db:"distance_miles"`
	Class         *string          `db:"class"`
	Reason        *string          `db:"reason"`
	SeatType      *string          `db:"seat_type"`
	Seat          *string          `db:"seat"`
}
