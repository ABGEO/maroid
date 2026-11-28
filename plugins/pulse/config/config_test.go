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
