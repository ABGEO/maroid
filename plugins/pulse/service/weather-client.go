package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"resty.dev/v3"

	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/dto"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
)

// dailyValues names the values of a day weather. The units are the defaults of the
// source: °C, mm, cm, seconds, and km/h.
var dailyValues = strings.Join([]string{ //nolint:gochecknoglobals // a fixed list.
	"temperature_2m_max", "temperature_2m_min", "temperature_2m_mean",
	"precipitation_sum", "snowfall_sum", "sunshine_duration", "wind_speed_10m_max",
	"weather_code",
}, ",")

// WeatherSource gives the weather of one past local day in a cell.
type WeatherSource interface {
	Day(ctx context.Context, cell model.Cell, zone string, date time.Time) (model.DayWeather, error)
}

// WeatherClient reads the day weathers from the weather source of the configuration.
type WeatherClient struct {
	client *resty.Client
}

var _ WeatherSource = (*WeatherClient)(nil)

// NewWeatherClient creates a WeatherClient. It sends no credential and no identity
// of a person.
func NewWeatherClient(cfg config.WeatherConfig) *WeatherClient {
	client := resty.New().
		SetBaseURL(cfg.BaseURL).
		SetHeader("Accept", "application/json").
		SetResponseBodyLimit(maxAnswerBytes).
		SetTimeout(cfg.Timeout)

	return &WeatherClient{client: client}
}

// Day reads the weather of the date in the zone, at the cell.
func (c *WeatherClient) Day(
	ctx context.Context,
	cell model.Cell,
	zone string,
	date time.Time,
) (model.DayWeather, error) {
	day := date.Format(time.DateOnly)

	body, err := get(ctx, c.client, errs.ErrWeatherSource, "/v1/forecast", map[string]string{
		"latitude":   degrees(cell.Latitude),
		"longitude":  degrees(cell.Longitude),
		"timezone":   zone,
		"start_date": day,
		"end_date":   day,
		"daily":      dailyValues,
	})
	if err != nil {
		return model.DayWeather{}, err
	}

	var answer dto.Forecast
	if err = json.Unmarshal(body, &answer); err != nil {
		return model.DayWeather{}, fmt.Errorf(
			"%w: decoding the weather: %w",
			errs.ErrWeatherSource,
			err,
		)
	}

	weather, err := answer.ToModel(cell, date)
	if err != nil {
		return model.DayWeather{}, fmt.Errorf("%w: %w", errs.ErrWeatherSource, err)
	}

	return weather, nil
}
