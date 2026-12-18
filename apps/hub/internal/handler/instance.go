package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
)

// InstancePath is the address of the instance status.
const InstancePath = "/instance"

// PluginCounter reports the plugins that the hub loaded.
type PluginCounter interface {
	Entries() []registry.PluginEntry
}

// InstanceBuild holds the facts of the build and of the process that answers.
type InstanceBuild struct {
	Version   string
	Revision  string
	StartedAt time.Time
}

// Instance answers the version and the commit of the hub, the start of its process,
// and the count of the plugins that it loaded.
type Instance struct {
	logger   *slog.Logger
	verifier auth.TokenVerifier
	resolver auth.IdentityResolver
	plugins  PluginCounter
	build    InstanceBuild
}

var _ Handler = (*Instance)(nil)

type instanceBody struct {
	Version     string    `json:"version"`
	Revision    string    `json:"revision"`
	StartedAt   time.Time `json:"started_at"`
	PluginCount int       `json:"plugin_count"`
}

// NewInstance creates a new Instance handler.
func NewInstance(
	logger *slog.Logger,
	verifier auth.TokenVerifier,
	resolver auth.IdentityResolver,
	plugins PluginCounter,
	build InstanceBuild,
) *Instance {
	build.StartedAt = build.StartedAt.UTC()

	return &Instance{
		logger: logger.With(
			slog.String("component", "handler"),
			slog.String("handler", "instance"),
		),
		verifier: verifier,
		resolver: resolver,
		plugins:  plugins,
		build:    build,
	}
}

// Register registers the route of the instance status.
func (h *Instance) Register(router chi.Router) {
	h.logger.Debug("registering routes")

	router.With(auth.Middleware(h.logger, h.verifier, h.resolver)).
		Get(InstancePath, Wrap(h.logger, h.Read))
}

// Read answers the instance status of the process that serves the request.
func (h *Instance) Read(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, http.StatusOK)
	render.JSON(w, r, instanceBody{
		Version:     h.build.Version,
		Revision:    h.build.Revision,
		StartedAt:   h.build.StartedAt,
		PluginCount: len(h.plugins.Entries()),
	})

	return nil
}
