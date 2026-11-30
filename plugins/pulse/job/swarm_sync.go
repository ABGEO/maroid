package job

import (
	"log/slog"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
)

// SwarmSyncID names the job.
const SwarmSyncID = "swarm-sync"

// SwarmSync records the new Swarm check-ins of the acting user.
type SwarmSync struct {
	sourceSync
}

var _ pluginapi.CronJob = (*SwarmSync)(nil)

// NewSwarmSync creates a SwarmSync that runs at minute 30 of every hour for each
// active user. A Swarm check-in waits at most one hour and one run.
func NewSwarmSync(logger *slog.Logger, service *swarm.Service) *SwarmSync {
	return &SwarmSync{newSourceSync(logger, pluginapi.CronJobMeta{
		ID:       SwarmSyncID,
		Schedule: "30 * * * *",
		Scope:    pluginapi.CronScopePerUser,
	}, "Swarm", service)}
}
