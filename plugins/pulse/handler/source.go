package handler

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/permission"
)

const pathSources = "/sources"

// SourceHandler names the sources of the place and the weather data, whose licences
// demand the attribution.
type SourceHandler struct {
	sources sourcesResponse
}

// NewSourceHandler creates a SourceHandler over the sources of the configuration.
func NewSourceHandler(cfg config.Config) *SourceHandler {
	return &SourceHandler{sources: sourcesResponse{
		Place: sourceResponse{Attribution: cfg.Place.Attribution, URL: cfg.Place.AttributionURL},
		Weather: sourceResponse{
			Attribution: cfg.Weather.Attribution,
			URL:         cfg.Weather.AttributionURL,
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

// sourcesResponse is the attribution of the two sources on the wire.
type sourcesResponse struct {
	Place   sourceResponse `json:"place"`
	Weather sourceResponse `json:"weather"`
}

// Get handles GET /sources.
func (h *SourceHandler) Get(w http.ResponseWriter, r *http.Request) {
	render.Status(r, http.StatusOK)
	render.JSON(w, r, h.sources)
}
