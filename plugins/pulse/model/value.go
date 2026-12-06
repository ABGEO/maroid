package model

import "time"

// The sources of a value.
const (
	// SourceTelegram is the source of a value that a round records.
	SourceTelegram = "telegram"
	// SourceAppleHealth is the source of a value that a push of Apple Health records.
	SourceAppleHealth = "apple_health"
)

// Value is one answer to a question. The type of the question chooses the one
// field that holds it.
type Value struct {
	Located

	ID         string       `db:"id"`
	QuestionID string       `db:"question_id"`
	Type       QuestionType `db:"type"`
	OccurredAt time.Time    `db:"occurred_at"`
	AnsweredAt time.Time    `db:"answered_at"`
	Source     string       `db:"source"`
	PromptID   *string      `db:"prompt_id"`
	Number     *float64     `db:"number_value"`
	Boolean    *bool        `db:"boolean_value"`
	ChoiceID   *string      `db:"choice_id"`
	Text       *string      `db:"text_value"`
	Latitude   *float64     `db:"latitude"`
	Longitude  *float64     `db:"longitude"`
	CreatedAt  time.Time    `db:"created_at"`
	UpdatedAt  time.Time    `db:"updated_at"`
}

// Mapped is a value with the round that recorded it. Both are nil for a value of no
// round.
type Mapped struct {
	Value

	RoundID     *string `db:"round_id"`
	CheckinName *string `db:"checkin_name"`
}

// Located holds the place and the day weather that the lookup of a location value
// recorded. Every field is nil for a value with no lookup.
type Located struct {
	PlaceState      *LookupState `db:"place_state"`
	PlaceFound      *bool        `db:"place_found"`
	City            *string      `db:"city"`
	Region          *string      `db:"region"`
	Country         *string      `db:"country"`
	CountryCode     *string      `db:"country_code"`
	WeatherState    *LookupState `db:"weather_state"`
	WeatherDate     *time.Time   `db:"weather_date"`
	Condition       *Condition   `db:"condition"`
	TemperatureMax  *float64     `db:"temperature_max"`
	TemperatureMin  *float64     `db:"temperature_min"`
	TemperatureMean *float64     `db:"temperature_mean"`
	PrecipitationMM *float64     `db:"precipitation_mm"`
	SnowfallCM      *float64     `db:"snowfall_cm"`
	SunshineHours   *float64     `db:"sunshine_hours"`
	WindSpeedMaxKMH *float64     `db:"wind_speed_max_kmh"`
}

// Day holds the values of one question on one local day. Mean, Min, and Max hold for
// a scale and a number, and YesCount for a yes or no.
type Day struct {
	Date     string   `db:"day"`
	Count    int      `db:"count"`
	Mean     *float64 `db:"mean"`
	Min      *float64 `db:"min"`
	Max      *float64 `db:"max"`
	YesCount int      `db:"yes_count"`
	ChoiceID *string  `db:"choice_id"`
}
