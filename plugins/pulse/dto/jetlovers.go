package dto

import (
	"bytes"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

const (
	maxFlightNumber = 99999
	maxShortText    = 16
	maxNameLength   = 200
)

var (
	airportCode  = regexp.MustCompile(`^[A-Z0-9]{3}$`)
	countryCode  = regexp.MustCompile(`^[A-Z]{2}$`)
	airlineIATA  = regexp.MustCompile(`^[A-Z0-9]{2}$`)
	airlineICAO  = regexp.MustCompile(`^[A-Z]{3}$`)
	aircraftCode = regexp.MustCompile(`^[A-Z0-9]{2,4}$`)
)

// JetLoversSignInAnswer is the answer of JetLovers to a sign in.
type JetLoversSignInAnswer struct {
	Token string `json:"token"`
	User  struct {
		ID int64 `json:"id"`
	} `json:"user"`
}

// JetLoversFlightsAnswer is one page of the flights of a person.
type JetLoversFlightsAnswer struct {
	Data []JetLoversFlightDTO `json:"data"`
	Meta struct {
		Pagination struct {
			TotalPages int `json:"total_pages"`
		} `json:"pagination"`
	} `json:"meta"`
}

// JetLoversFlightDTO is one flight as JetLovers gives it. Dt is a date, Miles a
// distance in statute miles, and Created a Unix second.
type JetLoversFlightDTO struct {
	ID          int64                `json:"id"`
	Dt          string               `json:"dt"`
	Miles       *float64             `json:"miles"`
	Created     *int64               `json:"created"`
	Departure   *JetLoversAirportDTO `json:"departure"`
	Arrival     *JetLoversAirportDTO `json:"arrival"`
	Airline     *JetLoversAirlineDTO `json:"airline"`
	Aircraft    *JetLoversTypeDTO    `json:"aircraft"`
	FlightNum   looseText            `json:"flightnum"`
	AircraftReg *string              `json:"aircraft_reg"`
	Class       *string              `json:"class"`
	Reason      *string              `json:"reason"`
	SeatType    *string              `json:"seat_type"`
	Seat        *string              `json:"seat"`
}

// JetLoversAirportDTO is an airport of a flight.
type JetLoversAirportDTO struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Country struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"country"`
	Geo *struct {
		Lat *float64 `json:"lat"`
		Lon *float64 `json:"lon"`
	} `json:"geo"`
}

// JetLoversAirlineDTO is the airline of a flight.
type JetLoversAirlineDTO struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	IATA    string    `json:"iata"`
	ICAO    string    `json:"icao"`
	Country looseText `json:"country"`
}

// JetLoversTypeDTO is the aircraft type of a flight.
type JetLoversTypeDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// looseText reads a string or a number as text, and any other value as empty.
type looseText string

// UnmarshalJSON keeps a string or a number, and drops any other value.
func (t *looseText) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) == nil {
		*t = looseText(text)

		return nil
	}

	var number json.Number

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if decoder.Decode(&number) == nil {
		*t = looseText(number.String())
	}

	return nil
}

// Model converts the flight. It answers false when the flight has no id, no date, no
// distance, or an airport with no code or no position.
func (d *JetLoversFlightDTO) Model() (model.JetLoversFlight, bool) {
	flownOn, err := time.Parse(time.DateOnly, d.Dt)
	if d.ID <= 0 || err != nil || d.Miles == nil || *d.Miles < 0 {
		return model.JetLoversFlight{}, false
	}

	departure, known := d.Departure.model()
	if !known {
		return model.JetLoversFlight{}, false
	}

	arrival, known := d.Arrival.model()
	if !known {
		return model.JetLoversFlight{}, false
	}

	flight := model.JetLoversFlight{
		JetLoversID:   d.ID,
		FlownOn:       flownOn,
		Departure:     departure,
		Arrival:       arrival,
		Airline:       d.Airline.model(),
		Aircraft:      d.Aircraft.model(),
		FlightNumber:  flightNumber(string(d.FlightNum)),
		Registration:  shortText(d.AircraftReg),
		DistanceMiles: int(math.Round(*d.Miles)),
		Class:         word(flightClass, d.Class),
		Reason:        word(flightReason, d.Reason),
		SeatType:      word(seatType, d.SeatType),
		Seat:          shortText(d.Seat),
	}

	if d.Created != nil && *d.Created > 0 {
		entered := time.Unix(*d.Created, 0).UTC()
		flight.EnteredAt = &entered
	}

	return flight, true
}

func (a *JetLoversAirportDTO) model() (model.JetLoversAirport, bool) {
	if a == nil || a.Geo == nil || a.Geo.Lat == nil || a.Geo.Lon == nil {
		return model.JetLoversAirport{}, false
	}

	code := strings.ToUpper(strings.TrimSpace(a.Code))
	latitude, longitude := *a.Geo.Lat, *a.Geo.Lon

	if !airportCode.MatchString(code) || math.Abs(latitude) > 90 || math.Abs(longitude) > 180 {
		return model.JetLoversAirport{}, false
	}

	name := text(a.Name)
	if name == nil {
		name = &code
	}

	return model.JetLoversAirport{
		Code:        code,
		Name:        *name,
		City:        text(a.City),
		Country:     text(a.Country.Name),
		CountryCode: matching(countryCode, strings.ToUpper(a.Country.Code)),
		Latitude:    latitude,
		Longitude:   longitude,
	}, true
}

func (a *JetLoversAirlineDTO) model() *model.JetLoversAirline {
	if a == nil {
		return nil
	}

	name := strings.TrimSpace(a.Name)
	if a.ID <= 0 || name == "" || len([]rune(name)) > maxNameLength {
		return nil
	}

	return &model.JetLoversAirline{
		JetLoversID: a.ID,
		Name:        name,
		IATA:        matching(airlineIATA, strings.ToUpper(a.IATA)),
		ICAO:        matching(airlineICAO, strings.ToUpper(a.ICAO)),
		Country:     text(string(a.Country)),
	}
}

func (t *JetLoversTypeDTO) model() *model.JetLoversAircraft {
	if t == nil {
		return nil
	}

	code, name := strings.ToUpper(strings.TrimSpace(t.Code)), strings.TrimSpace(t.Name)
	if !aircraftCode.MatchString(code) || name == "" || len([]rune(name)) > maxNameLength {
		return nil
	}

	return &model.JetLoversAircraft{Code: code, Name: name}
}

func flightNumber(value string) *int {
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || number < 1 || number > maxFlightNumber {
		return nil
	}

	return &number
}

func word(read func(string) string, code *string) *string {
	if code == nil {
		return nil
	}

	found := read(strings.TrimSpace(*code))
	if found == "" {
		return nil
	}

	return &found
}

func flightClass(code string) string {
	switch code {
	case "E":
		return model.FlightClassEconomy
	case "P":
		return model.FlightClassPremiumEconomy
	case "B":
		return model.FlightClassBusiness
	case "F":
		return model.FlightClassFirst
	case "J":
		return model.FlightClassPrivateJet
	case "P_":
		return model.FlightClassPilot
	case "C_":
		return model.FlightClassCrew
	default:
		return ""
	}
}

func flightReason(code string) string {
	switch code {
	case "L":
		return model.FlightReasonLeisure
	case "B":
		return model.FlightReasonBusiness
	case "C":
		return model.FlightReasonCrew
	case "P":
		return model.FlightReasonPilot
	default:
		return ""
	}
}

func seatType(code string) string {
	switch code {
	case "W":
		return model.SeatTypeWindow
	case "M":
		return model.SeatTypeMiddle
	case "A":
		return model.SeatTypeAisle
	case "P_":
		return model.SeatTypePilot
	case "C_":
		return model.SeatTypeJumpseat
	default:
		return ""
	}
}

func shortText(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" || len([]rune(trimmed)) > maxShortText {
		return nil
	}

	return &trimmed
}

// text answers the trimmed value, or nil for an empty one or one longer than a name.
func text(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len([]rune(trimmed)) > maxNameLength {
		return nil
	}

	return &trimmed
}

func matching(pattern *regexp.Regexp, value string) *string {
	if !pattern.MatchString(value) {
		return nil
	}

	return &value
}
