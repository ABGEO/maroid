package job

import (
	"log/slog"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/jetlovers"
)

// JetLoversSyncID names the job.
const JetLoversSyncID = "jetlovers-sync"

// JetLoversSync records the new flights of the acting user.
type JetLoversSync struct {
	sourceSync
}

var _ pluginapi.CronJob = (*JetLoversSync)(nil)

// NewJetLoversSync creates a JetLoversSync that runs at 03:15 each day for each active
// user. A person enters a flight after the trip, so a day of wait is enough.
func NewJetLoversSync(logger *slog.Logger, service *jetlovers.Service) *JetLoversSync {
	return &JetLoversSync{newSourceSync(logger, pluginapi.CronJobMeta{
		ID:       JetLoversSyncID,
		Schedule: "15 3 * * *",
		Scope:    pluginapi.CronScopePerUser,
	}, "JetLovers", service)}
}
