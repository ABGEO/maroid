package swarm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

const (
	// syncPages bounds one run, so a long pause of the worker catches up over a few
	// runs.
	syncPages = 20

	refusedReason = "Swarm refused the token"
)

// Sync records the new Swarm check-ins of the acting user. A failure of Swarm is
// recorded on the connection and is no error. Only a failure of the database is.
//
// PULSE-FR-112 to PULSE-FR-114, PULSE-NFR-012: pulse off, or no connection, sends no
// request. A pause does not stop the sync.
func (s *Service) Sync(ctx context.Context, logger *slog.Logger) error {
	logger = logger.With(slog.String("user", pluginapi.ActingUserFromContext(ctx)))

	connection, err := s.syncable(ctx)
	if err != nil || connection == nil {
		return err
	}

	token, err := s.secrets.Get(ctx, pluginapi.SecretScopeUser, secretToken)
	if errors.Is(err, pluginapi.ErrSecretAbsent) {
		return s.refused(ctx, logger)
	}

	if err != nil {
		return fmt.Errorf("reading the Swarm token: %w", err)
	}

	after, err := s.syncStart(ctx, connection)
	if err != nil {
		return err
	}

	_, err = s.read(ctx, logger, token, service.SwarmWindow{After: after}, syncPages)

	return s.settle(ctx, logger, err)
}

// syncable answers the connection when pulse is on and the person is connected, else
// nil.
func (s *Service) syncable(ctx context.Context) (*model.SwarmConnection, error) {
	var connection *model.SwarmConnection

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		current, err := repository.NewSettings(tx).Get(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("reading the settings: %w", err)
		}

		if !current.Enabled {
			return nil
		}

		row, err := repository.NewSwarmConnection(tx).Get(ctx)
		if err != nil {
			return fmt.Errorf("reading the Swarm connection: %w", err)
		}

		if row != nil && row.State == model.ConnectionConnected {
			connection = row
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("checking the sync: %w", err)
	}

	return connection, nil
}

// syncStart answers the later of the first connection and the latest Swarm check-in,
// less 1 second, since Swarm reads after the moment.
func (s *Service) syncStart(
	ctx context.Context,
	connection *model.SwarmConnection,
) (time.Time, error) {
	start := connection.ConnectedAt

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		latest, err := repository.NewSwarmCheckin(tx).Latest(ctx)
		if err != nil {
			return fmt.Errorf("reading the latest: %w", err)
		}

		if latest != nil && latest.After(start) {
			start = *latest
		}

		return nil
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("reading the start of the sync: %w", err)
	}

	return start.Add(-time.Second), nil
}

// readResult counts the Swarm check-ins that a read recorded, and those that Swarm
// answered.
type readResult struct {
	recorded int
	read     int
	skipped  int
}

// read stores the pages of the window, each in one transaction, oldest first. A page
// of fewer than a full page ends the read. A limit of zero reads every page.
func (s *Service) read(
	ctx context.Context,
	logger *slog.Logger,
	token string,
	window service.SwarmWindow,
	limit int,
) (readResult, error) {
	var result readResult

	for pages := 0; limit == 0 || pages < limit; pages++ {
		window.Offset = pages * service.SwarmPageSize

		page, err := s.source.Checkins(ctx, token, window)
		if err != nil {
			return result, fmt.Errorf("reading a page of Swarm check-ins: %w", err)
		}

		err = s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
			recorded, storeErr := repository.NewSwarmCheckin(tx).Store(ctx, page.Checkins)
			if storeErr != nil {
				return fmt.Errorf("storing: %w", storeErr)
			}

			result.recorded += recorded

			return nil
		})
		if err != nil {
			return result, fmt.Errorf("storing a page of Swarm check-ins: %w", err)
		}

		result.read += page.Read
		result.skipped += page.Skipped

		if page.Read < service.SwarmPageSize {
			break
		}
	}

	if result.skipped > 0 {
		logger.InfoContext(ctx, "skipped Swarm check-ins with no venue",
			slog.Int("skipped", result.skipped))
	}

	return result, nil
}

// settle records the end of a read on the connection.
//
// PULSE-FR-113, PULSE-FR-115: a refused token needs a reconnect, and another failure
// of Swarm stays until a read succeeds.
func (s *Service) settle(ctx context.Context, logger *slog.Logger, readErr error) error {
	now := s.now()

	switch {
	case readErr == nil:
		return s.onConnection(ctx, func(connections *repository.SwarmConnection) error {
			return connections.Synced(ctx, now)
		})
	case errors.Is(readErr, errs.ErrSwarmRefused):
		return s.refused(ctx, logger)
	case errors.Is(readErr, errs.ErrSwarmSource):
		logger.WarnContext(ctx, "failed to read Swarm", slog.Any("error", readErr))

		return s.onConnection(ctx, func(connections *repository.SwarmConnection) error {
			return connections.Failed(
				ctx,
				now,
				readErr.Error(),
			)
		})
	default:
		return readErr
	}
}

func (s *Service) refused(ctx context.Context, logger *slog.Logger) error {
	logger.WarnContext(ctx, "Swarm refused the token", slog.Any("error", errs.ErrSwarmRefused))

	reason := refusedReason

	err := s.onConnection(ctx, func(connections *repository.SwarmConnection) error {
		return connections.SetState(
			ctx, model.ConnectionNeedsReconnect, &reason, s.now())
	})
	if err != nil {
		return err
	}

	if err = s.secrets.Delete(ctx, pluginapi.SecretScopeUser, secretToken); err != nil {
		return fmt.Errorf("deleting the refused Swarm token: %w", err)
	}

	return nil
}

func (s *Service) onConnection(
	ctx context.Context,
	write func(*repository.SwarmConnection) error,
) error {
	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return write(repository.NewSwarmConnection(tx))
	})
	if err != nil {
		return fmt.Errorf("writing the Swarm connection: %w", err)
	}

	return nil
}
