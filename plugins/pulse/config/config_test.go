package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginconfig"
	"github.com/abgeo/maroid/plugins/pulse/config"
)

// PULSE-SC-064: An empty configuration holds the default sources.
func TestAnEmptyConfigurationHoldsTheDefaults(t *testing.T) {
	t.Parallel()

	var cfg config.Config

	require.NoError(t, pluginconfig.DecodeAndValidateConfig(map[string]any{}, &cfg))

	assert.Equal(t, config.Config{
		Map: config.MapConfig{
			TileURL:        "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
			Attribution:    "© OpenStreetMap contributors",
			AttributionURL: "https://www.openstreetmap.org/copyright",
			MaxZoom:        19,
		},
		Place: config.PlaceConfig{
			BaseURL:        "https://nominatim.openstreetmap.org",
			Attribution:    "© OpenStreetMap contributors",
			AttributionURL: "https://www.openstreetmap.org/copyright",
			Timeout:        10 * time.Second,
		},
		Weather: config.WeatherConfig{
			BaseURL:        "https://api.open-meteo.com",
			Attribution:    "Weather data by Open-Meteo.com",
			AttributionURL: "https://open-meteo.com/",
			Timeout:        10 * time.Second,
		},
		Swarm: config.SwarmConfig{
			APIURL:         "https://api.foursquare.com",
			AuthURL:        "https://foursquare.com",
			Version:        "20261129",
			Attribution:    "Powered by Foursquare",
			AttributionURL: "https://foursquare.com",
			Timeout:        10 * time.Second,
		},
		JetLovers: config.JetLoversConfig{
			APIURL:         "https://api.jetlovers.com",
			Attribution:    "Data from JetLovers",
			AttributionURL: "https://www.jetlovers.com",
			Timeout:        10 * time.Second,
		},
		AppleHealth: config.AppleHealthConfig{
			Attribution:    "Data from Apple Health",
			AttributionURL: "https://www.apple.com/health/",
		},
	}, cfg)
}

// PULSE-SC-064: An address that is no URL is refused.
func TestAnAddressThatIsNoURLIsRefused(t *testing.T) {
	t.Parallel()

	var cfg config.Config

	err := pluginconfig.DecodeAndValidateConfig(
		map[string]any{"place": map[string]any{"base_url": "x"}}, &cfg)

	assert.ErrorContains(t, err, "BaseURL")
}

// PULSE-SC-077: A tile address without {y}, or a closest zoom of 23, is refused, and
// the error names the key.
func TestAWrongTileSourceIsRefused(t *testing.T) {
	t.Parallel()

	var cfg config.Config

	err := pluginconfig.DecodeAndValidateConfig(map[string]any{
		"map": map[string]any{"tile_url": "https://tiles.example.com/{z}/{x}.png"},
	}, &cfg)
	require.ErrorContains(t, err, "TileURL")

	err = pluginconfig.DecodeAndValidateConfig(
		map[string]any{"map": map[string]any{"max_zoom": 23}}, &cfg)
	require.ErrorContains(t, err, "MaxZoom")
}

const swarmKey = "swarm"

// PULSE-SC-118: No credentials start the plugin with Swarm not available. One
// credential alone fails the start.
func TestSwarmIsAvailableWithBothCredentialsOnly(t *testing.T) {
	t.Parallel()

	var empty config.Config

	require.NoError(t, pluginconfig.DecodeAndValidateConfig(map[string]any{}, &empty))
	assert.False(t, empty.Swarm.Available())

	var both config.Config

	require.NoError(t, pluginconfig.DecodeAndValidateConfig(map[string]any{
		swarmKey: map[string]any{"client_id": "id", "client_secret": "secret"},
	}, &both))
	assert.True(t, both.Swarm.Available())

	var idOnly, secretOnly config.Config

	err := pluginconfig.DecodeAndValidateConfig(
		map[string]any{swarmKey: map[string]any{"client_id": "id"}}, &idOnly)
	require.ErrorContains(t, err, "ClientSecret")

	err = pluginconfig.DecodeAndValidateConfig(
		map[string]any{swarmKey: map[string]any{"client_secret": "secret"}}, &secretOnly)
	require.ErrorContains(t, err, "ClientID")
}

// PULSE-SC-118: A version that is not eight digits, or a timeout over 30 seconds, is
// refused.
func TestAWrongSwarmSourceIsRefused(t *testing.T) {
	t.Parallel()

	var wrongVersion, wrongTimeout config.Config

	err := pluginconfig.DecodeAndValidateConfig(
		map[string]any{swarmKey: map[string]any{"version": "2026-11-29"}}, &wrongVersion)
	require.ErrorContains(t, err, "Version")

	err = pluginconfig.DecodeAndValidateConfig(
		map[string]any{swarmKey: map[string]any{"timeout": "31s"}}, &wrongTimeout)
	require.ErrorContains(t, err, "Timeout")
}
