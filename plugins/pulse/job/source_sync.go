package job

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/abgeo/maroid/libs/pluginapi"
)

// syncer records the new items of one source for the acting user. A failure of the
// source is no error. Only a failure of the database is.
type syncer interface {
	Sync(ctx context.Context, logger *slog.Logger) error
}

// sourceSync runs the sync of one source for each active user.
type sourceSync struct {
	logger *slog.Logger
	meta   pluginapi.CronJobMeta
	name   string
	source syncer
}

func newSourceSync(
	logger *slog.Logger,
	meta pluginapi.CronJobMeta,
	name string,
	source syncer,
) sourceSync {
	return sourceSync{
		logger: logger.With(
			slog.String("component", "worker"),
			slog.String("worker", meta.ID),
		),
		meta:   meta,
		name:   name,
		source: source,
	}
}

// Meta answers the identifier and the schedule of the job.
func (j *sourceSync) Meta() pluginapi.CronJobMeta {
	return j.meta
}

// Run syncs the source for the acting user.
func (j *sourceSync) Run(ctx context.Context) error {
	if err := j.source.Sync(ctx, j.logger); err != nil {
		return fmt.Errorf("syncing %s: %w", j.name, err)
	}

	return nil
}
