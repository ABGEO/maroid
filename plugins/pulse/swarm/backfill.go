package swarm

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

// BackfillResult counts the Swarm check-ins that a backfill recorded, and those that
// Swarm answered.
type BackfillResult struct {
	Recorded int
	Read     int
}

// Backfill records the Swarm check-ins of the acting user from the first UTC day to
// the last, both included. The first failure stops it, and the pages before it stay.
//
// PULSE-FR-120, PULSE-FR-121, PULSE-INV-010: a second run of the same days records
// what the first missed, and nothing twice.
func (s *Service) Backfill(
	ctx context.Context,
	logger *slog.Logger,
	from time.Time,
	to time.Time,
) (BackfillResult, error) {
	logger = logger.With(slog.String("user", pluginapi.ActingUserFromContext(ctx)))

	connection, err := s.Connection(ctx)
	if err != nil {
		return BackfillResult{}, err
	}

	if connection == nil || connection.State != model.ConnectionConnected {
		return BackfillResult{}, errs.ErrNotConnected
	}

	token, err := s.secrets.Get(ctx, pluginapi.SecretScopeUser, secretToken)
	if errors.Is(err, pluginapi.ErrSecretAbsent) {
		return BackfillResult{}, errors.Join(errs.ErrSwarmRefused, s.refused(ctx, logger))
	}

	if err != nil {
		return BackfillResult{}, fmt.Errorf("reading the Swarm token: %w", err)
	}

	before := dayStart(to).AddDate(0, 0, 1)
	window := service.SwarmWindow{After: dayStart(from).Add(-time.Second), Before: &before}

	read, err := s.read(ctx, logger, token, window, 0)
	result := BackfillResult{Recorded: read.recorded, Read: read.read}

	if err == nil {
		return result, nil
	}

	logger.WarnContext(ctx, "failed to backfill Swarm", slog.Any("error", err))

	if errors.Is(err, errs.ErrSwarmRefused) {
		err = errors.Join(err, s.refused(ctx, logger))
	}

	return result, fmt.Errorf(
		"backfilling after %d recorded Swarm check-ins: %w",
		result.Recorded,
		err,
	)
}

func dayStart(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
}
