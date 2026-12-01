package handler

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/permission"
)

const pathSources = "/sources"

// SourceHandler names the tile source, and the sources of the place, the weather, the
// Swarm data, and the flights, whose licences demand the attribution.
type SourceHandler struct {
	sources sourcesResponse
}

// NewSourceHandler creates a SourceHandler over the sources of the configuration.
func NewSourceHandler(cfg config.Config) *SourceHandler {
	return &SourceHandler{sources: sourcesResponse{
		Map: mapSourceResponse{
			sourceResponse: sourceResponse{
				Attribution: cfg.Map.Attribution,
				URL:         cfg.Map.AttributionURL,
			},
			TileURL: cfg.Map.TileURL,
			MaxZoom: cfg.Map.MaxZoom,
		},
		Place: sourceResponse{Attribution: cfg.Place.Attribution, URL: cfg.Place.AttributionURL},
		Weather: sourceResponse{
			Attribution: cfg.Weather.Attribution,
			URL:         cfg.Weather.AttributionURL,
		},
		Swarm: sourceResponse{Attribution: cfg.Swarm.Attribution, URL: cfg.Swarm.AttributionURL},
		JetLovers: sourceResponse{
			Attribution: cfg.JetLovers.Attribution,
			URL:         cfg.JetLovers.AttributionURL,
		},
		AppleHealth: sourceResponse{
			Attribution: cfg.AppleHealth.Attribution,
			URL:         cfg.AppleHealth.AttributionURL,
		},
	}}
}

// Routes returns the route of the sources.
func (h *SourceHandler) Routes() []pluginapi.Route {
	return []pluginapi.Route{{
		Method:     http.MethodGet,
		Pattern:    pathSources,
		Handler:    h.Get,
		Permission: permission.CheckinsUse,
	}}
}

// sourceResponse is the attribution of one source on the wire.
type sourceResponse struct {
	Attribution string `json:"attribution"`
	URL         string `json:"url"`
}

// mapSourceResponse is the tile source on the wire: its attribution, the address of a
// tile, and its closest zoom.
type mapSourceResponse struct {
	sourceResponse

	TileURL string `json:"tile_url"`
	MaxZoom int    `json:"max_zoom"`
}

// sourcesResponse is the attribution of the six sources on the wire.
type sourcesResponse struct {
	Map         mapSourceResponse `json:"map"`
	Place       sourceResponse    `json:"place"`
	Weather     sourceResponse    `json:"weather"`
	Swarm       sourceResponse    `json:"swarm"`
	JetLovers   sourceResponse    `json:"jetlovers"`
	AppleHealth sourceResponse    `json:"apple_health"`
}

// Get handles GET /sources.
func (h *SourceHandler) Get(w http.ResponseWriter, r *http.Request) {
	render.Status(r, http.StatusOK)
	render.JSON(w, r, h.sources)
}
