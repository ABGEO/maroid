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

// MapConfig holds the tile source that draws the map background in the browser.
//
//nolint:lll // the tags of one field share one line.
type MapConfig struct {
	TileURL        string `default:"https://tile.openstreetmap.org/{z}/{x}/{y}.png" mapstructure:"tile_url"        validate:"required,url,contains={z},contains={x},contains={y}"`
	Attribution    string `default:"© OpenStreetMap contributors"                   mapstructure:"attribution"     validate:"required"`
	AttributionURL string `default:"https://www.openstreetmap.org/copyright"        mapstructure:"attribution_url" validate:"required,url"`
	MaxZoom        int    `default:"19"                                             mapstructure:"max_zoom"        validate:"gte=1,lte=22"`
}

// SwarmConfig holds the app of Maroid at Swarm, and the source of the Swarm check-ins.
//
//nolint:lll // the tags of one field share one line.
type SwarmConfig struct {
	ClientID       string        `mapstructure:"client_id"             validate:"required_with=ClientSecret"`
	ClientSecret   string        `mapstructure:"client_secret"         validate:"required_with=ClientID"`
	APIURL         string        `default:"https://api.foursquare.com" mapstructure:"api_url"                validate:"required,url"`
	AuthURL        string        `default:"https://foursquare.com"     mapstructure:"auth_url"               validate:"required,url"`
	Version        string        `default:"20261129"                   mapstructure:"version"                validate:"len=8,numeric"`
	Attribution    string        `default:"Powered by Foursquare"      mapstructure:"attribution"            validate:"required"`
	AttributionURL string        `default:"https://foursquare.com"     mapstructure:"attribution_url"        validate:"required,url"`
	Timeout        time.Duration `default:"10s"                        mapstructure:"timeout"                validate:"gt=0,lte=30s"`
}

// Available reports whether the installation holds both credentials of Maroid at Swarm.
func (c SwarmConfig) Available() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

// JetLoversConfig holds the source of the flights.
//
//nolint:lll // the tags of one field share one line.
type JetLoversConfig struct {
	APIURL         string        `default:"https://api.jetlovers.com" mapstructure:"api_url"         validate:"required,url"`
	Attribution    string        `default:"Data from JetLovers"       mapstructure:"attribution"     validate:"required"`
	AttributionURL string        `default:"https://www.jetlovers.com" mapstructure:"attribution_url" validate:"required,url"`
	Timeout        time.Duration `default:"10s"                       mapstructure:"timeout"         validate:"gt=0,lte=30s"`
}

// AppleHealthConfig holds the attribution of the values that a push of Apple Health
// records.
type AppleHealthConfig struct {
	Attribution    string `default:"Data from Apple Health"        mapstructure:"attribution"     validate:"required"`
	AttributionURL string `default:"https://www.apple.com/health/" mapstructure:"attribution_url" validate:"required,url"`
}

// Config represents the root plugin configuration.
type Config struct {
	Map       MapConfig       `mapstructure:"map"`
	Place     PlaceConfig     `mapstructure:"place"`
	Weather   WeatherConfig   `mapstructure:"weather"`
	Swarm     SwarmConfig     `mapstructure:"swarm"`
	JetLovers JetLoversConfig `mapstructure:"jetlovers"`

	AppleHealth AppleHealthConfig `mapstructure:"apple_health"`
}
