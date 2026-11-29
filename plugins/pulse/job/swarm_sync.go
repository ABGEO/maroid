package job

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
)

// SwarmSyncID names the job.
const SwarmSyncID = "swarm-sync"

// SwarmSync records the new Swarm check-ins of the acting user.
type SwarmSync struct {
	logger *slog.Logger
	swarm  *swarm.Service
}

var _ pluginapi.CronJob = (*SwarmSync)(nil)

// NewSwarmSync creates a SwarmSync.
func NewSwarmSync(logger *slog.Logger, service *swarm.Service) *SwarmSync {
	return &SwarmSync{
		logger: logger.With(
			slog.String("component", "worker"),
			slog.String("worker", SwarmSyncID),
		),
		swarm: service,
	}
}

// Meta runs the sync at minute 30 of every hour for each active user.
//
// PULSE-NFR-010: a Swarm check-in records within 75 minutes.
func (j *SwarmSync) Meta() pluginapi.CronJobMeta {
	return pluginapi.CronJobMeta{
		ID:       SwarmSyncID,
		Schedule: "30 * * * *",
		Scope:    pluginapi.CronScopePerUser,
	}
}

// Run syncs the Swarm check-ins of the acting user. A failure of Swarm is no error of
// the run.
func (j *SwarmSync) Run(ctx context.Context) error {
	if err := j.swarm.Sync(ctx, j.logger); err != nil {
		return fmt.Errorf("syncing Swarm: %w", err)
	}

	return nil
}
