package model

import (
	"math"
	"time"
)

const cellsPerDegree = 100

// Cell is a coordinate rounded to 0.01 degree. A request to a source carries the cell,
// never the coordinate of a value.
type Cell struct {
	Latitude  float64 `db:"cell_lat"`
	Longitude float64 `db:"cell_lng"`
}

// CellOf answers the cell of the coordinate.
func CellOf(latitude float64, longitude float64) Cell {
	return Cell{Latitude: roundCell(latitude), Longitude: roundCell(longitude)}
}

func roundCell(degrees float64) float64 {
	return math.Round(degrees*cellsPerDegree) / cellsPerDegree
}

// LookupState is the state of the place, or of the day weather, of one lookup.
type LookupState string

// The states of a lookup. A place with no place found is done too.
const (
	LookupPending LookupState = "pending"
	LookupDone    LookupState = "done"
	LookupUnknown LookupState = "unknown"
)

// Condition sums up the weather of one day.
type Condition string

// The conditions of a day weather.
const (
	ConditionClear        Condition = "clear"
	ConditionPartlyCloudy Condition = "partly_cloudy"
	ConditionOvercast     Condition = "overcast"
	ConditionFog          Condition = "fog"
	ConditionDrizzle      Condition = "drizzle"
	ConditionRain         Condition = "rain"
	ConditionSnow         Condition = "snow"
	ConditionThunderstorm Condition = "thunderstorm"
)

// Place is the city, the region, and the country of one cell, as the place source
// names them. A place that is not found names no part.
type Place struct {
	Cell

	ID          string    `db:"id"`
	Found       bool      `db:"found"`
	City        *string   `db:"city"`
	Region      *string   `db:"region"`
	Country     *string   `db:"country"`
	CountryCode *string   `db:"country_code"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

// DayWeather is the weather of one local day in one cell. The temperatures are in
// degrees Celsius.
type DayWeather struct {
	Cell

	ID              string    `db:"id"`
	LocalDate       time.Time `db:"local_date"`
	TemperatureMax  float64   `db:"temperature_max"`
	TemperatureMin  float64   `db:"temperature_min"`
	TemperatureMean float64   `db:"temperature_mean"`
	PrecipitationMM float64   `db:"precipitation_mm"`
	SnowfallCM      float64   `db:"snowfall_cm"`
	SunshineHours   float64   `db:"sunshine_hours"`
	WindSpeedMaxKMH float64   `db:"wind_speed_max_kmh"`
	Condition       Condition `db:"condition"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}

// Lookup tracks the place and the day weather of one location value. The two halves
// retry apart.
type Lookup struct {
	Cell

	ID                 string      `db:"id"`
	ValueID            string      `db:"value_id"`
	Zone               string      `db:"zone"`
	LocalDate          time.Time   `db:"local_date"`
	PlaceState         LookupState `db:"place_state"`
	PlaceID            *string     `db:"place_id"`
	PlaceFailures      int         `db:"place_failures"`
	PlaceFailedSince   *time.Time  `db:"place_failed_since"`
	PlaceNextAt        time.Time   `db:"place_next_at"`
	WeatherState       LookupState `db:"weather_state"`
	WeatherID          *string     `db:"weather_id"`
	WeatherFailures    int         `db:"weather_failures"`
	WeatherFailedSince *time.Time  `db:"weather_failed_since"`
	WeatherNextAt      time.Time   `db:"weather_next_at"`
	CreatedAt          time.Time   `db:"created_at"`
	UpdatedAt          time.Time   `db:"updated_at"`
}
