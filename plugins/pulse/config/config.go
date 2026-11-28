// Package config defines the configuration schema for the plugin.
package config

import "time"

// PlaceConfig holds the source that names the place of a coordinate.
//
//nolint:lll // the tags of one field share one line.
type PlaceConfig struct {
	BaseURL        string        `default:"https://nominatim.openstreetmap.org"     mapstructure:"base_url"        validate:"required,url"`
	Attribution    string        `default:"© OpenStreetMap contributors"            mapstructure:"attribution"     validate:"required"`
	AttributionURL string        `default:"https://www.openstreetmap.org/copyright" mapstructure:"attribution_url" validate:"required,url"`
	Timeout        time.Duration `default:"10s"                                     mapstructure:"timeout"         validate:"gt=0,lte=30s"`
}

// WeatherConfig holds the source that gives the weather of one past day.
//
//nolint:lll // the tags of one field share one line.
type WeatherConfig struct {
	BaseURL        string        `default:"https://api.open-meteo.com"     mapstructure:"base_url"        validate:"required,url"`
	Attribution    string        `default:"Weather data by Open-Meteo.com" mapstructure:"attribution"     validate:"required"`
	AttributionURL string        `default:"https://open-meteo.com/"        mapstructure:"attribution_url" validate:"required,url"`
	Timeout        time.Duration `default:"10s"                            mapstructure:"timeout"         validate:"gt=0,lte=30s"`
}

// Config represents the root plugin configuration.
type Config struct {
	Place   PlaceConfig   `mapstructure:"place"`
	Weather WeatherConfig `mapstructure:"weather"`
}
