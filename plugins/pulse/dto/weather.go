package dto

import (
	"errors"
	"fmt"
	"time"

	"github.com/abgeo/maroid/plugins/pulse/model"
)

const secondsPerHour = 3600

var (
	errNoDay          = errors.New("the answer holds no single day")
	errMissingValue   = errors.New("the day misses a value")
	errUnknownWMOCode = errors.New("the weather code is unknown")
	errUnexpectedDate = errors.New("the answer holds another day")
)

// conditionOf maps a WMO weather code to its condition.
//
//nolint:mnd // the codes of the WMO table.
func conditionOf(code int) (model.Condition, bool) {
	switch code {
	case 0, 1:
		return model.ConditionClear, true
	case 2:
		return model.ConditionPartlyCloudy, true
	case 3:
		return model.ConditionOvercast, true
	case 45, 48:
		return model.ConditionFog, true
	case 51, 53, 55, 56, 57:
		return model.ConditionDrizzle, true
	case 61, 63, 65, 66, 67, 80, 81, 82:
		return model.ConditionRain, true
	case 71, 73, 75, 77, 85, 86:
		return model.ConditionSnow, true
	case 95, 96, 97, 99:
		return model.ConditionThunderstorm, true
	default:
		return "", false
	}
}

// Forecast is the answer of the weather source for one coordinate and one day.
type Forecast struct {
	Daily Daily `json:"daily"`
}

// Daily holds one array for each daily value. A value the source lacks is null.
type Daily struct {
	Time             []string   `json:"time"`
	TemperatureMax   []*float64 `json:"temperature_2m_max"`
	TemperatureMin   []*float64 `json:"temperature_2m_min"`
	TemperatureMean  []*float64 `json:"temperature_2m_mean"`
	PrecipitationSum []*float64 `json:"precipitation_sum"`
	SnowfallSum      []*float64 `json:"snowfall_sum"`
	SunshineDuration []*float64 `json:"sunshine_duration"`
	WindSpeedMax     []*float64 `json:"wind_speed_10m_max"`
	WeatherCode      []*int     `json:"weather_code"`
}

// ToModel converts the one day of the answer to the day weather of the cell.
func (f Forecast) ToModel(cell model.Cell, date time.Time) (model.DayWeather, error) {
	daily := f.Daily
	if len(daily.Time) != 1 {
		return model.DayWeather{}, errNoDay
	}

	if daily.Time[0] != date.Format(time.DateOnly) {
		return model.DayWeather{}, fmt.Errorf("%w: %s", errUnexpectedDate, daily.Time[0])
	}

	values, err := single(
		daily.TemperatureMax, daily.TemperatureMin, daily.TemperatureMean,
		daily.PrecipitationSum, daily.SnowfallSum, daily.SunshineDuration, daily.WindSpeedMax,
	)
	if err != nil {
		return model.DayWeather{}, err
	}

	if len(daily.WeatherCode) != 1 || daily.WeatherCode[0] == nil {
		return model.DayWeather{}, errMissingValue
	}

	condition, known := conditionOf(*daily.WeatherCode[0])
	if !known {
		return model.DayWeather{}, fmt.Errorf("%w: %d", errUnknownWMOCode, *daily.WeatherCode[0])
	}

	return model.DayWeather{
		Cell:            cell,
		LocalDate:       date,
		TemperatureMax:  values[0],
		TemperatureMin:  values[1],
		TemperatureMean: values[2],
		PrecipitationMM: values[3],
		SnowfallCM:      values[4],
		SunshineHours:   values[5] / secondsPerHour,
		WindSpeedMaxKMH: values[6],
		Condition:       condition,
	}, nil
}

func single(series ...[]*float64) ([]float64, error) {
	values := make([]float64, 0, len(series))

	for _, items := range series {
		if len(items) != 1 || items[0] == nil {
			return nil, errMissingValue
		}

		values = append(values, *items[0])
	}

	return values, nil
}
