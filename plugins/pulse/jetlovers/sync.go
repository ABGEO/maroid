package jetlovers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
)

const (
	// syncPages bounds one run to 5,000 flights, far more than one person flies.
	syncPages = 250

	refusedReason = "JetLovers refused the token"
)

// Sync reads every flight of the acting user, and records those that pulse does not
// hold. A failure of JetLovers is recorded on the connection and is no error. Only a
// failure of the database is. Pulse off, or no connection, sends no request. A pause
// does not stop the sync.
func (s *Service) Sync(ctx context.Context, logger *slog.Logger) error {
	logger = logger.With(slog.String("user_id", pluginapi.ActingUserFromContext(ctx)))

	connection, err := s.syncable(ctx)
	if err != nil || connection == nil {
		return err
	}

	token, err := s.secrets.Get(ctx, pluginapi.SecretScopeUser, secretToken)
	if errors.Is(err, pluginapi.ErrSecretAbsent) {
		return s.refused(ctx, logger)
	}

	if err != nil {
		return fmt.Errorf("reading the JetLovers token: %w", err)
	}

	return s.settle(ctx, logger, s.read(ctx, logger, token, connection.JetLoversUserID))
}

// syncable answers the connection when pulse is on and the person is connected, else
// nil.
func (s *Service) syncable(ctx context.Context) (*model.JetLoversConnection, error) {
	var connection *model.JetLoversConnection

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

		row, err := repository.NewJetLoversConnection(tx).Get(ctx)
		if err != nil {
			return fmt.Errorf("reading the JetLovers connection: %w", err)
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

// read stores every page, each in one transaction, the oldest date first. A page with
// no item ends the read.
func (s *Service) read(
	ctx context.Context,
	logger *slog.Logger,
	token string,
	account int64,
) error {
	recorded, skipped := 0, 0

	for number := 1; number <= syncPages; number++ {
		page, err := s.source.Flights(ctx, token, account, number)
		if err != nil {
			return fmt.Errorf("reading page %d of the flights: %w", number, err)
		}

		err = s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
			count, storeErr := repository.NewJetLoversFlight(tx).Store(ctx, page.Flights)
			if storeErr != nil {
				return fmt.Errorf("storing: %w", storeErr)
			}

			recorded += count

			return nil
		})
		if err != nil {
			return fmt.Errorf("storing page %d of the flights: %w", number, err)
		}

		skipped += page.Skipped

		if page.Read == 0 || number >= page.TotalPages {
			break
		}
	}

	if skipped > 0 {
		logger.InfoContext(ctx, "skipped flights with no airport or no date",
			slog.Int("skipped", skipped))
	}

	logger.DebugContext(ctx, "recorded the new flights", slog.Int("recorded", recorded))

	return nil
}

// settle records the end of a read on the connection. A refused token needs a
// reconnect, and another failure of JetLovers stays until a read succeeds.
func (s *Service) settle(ctx context.Context, logger *slog.Logger, readErr error) error {
	now := s.now()

	switch {
	case readErr == nil:
		return s.onConnection(ctx, func(connections *repository.JetLoversConnection) error {
			return connections.Synced(ctx, now)
		})
	case errors.Is(readErr, errs.ErrJetLoversRefused):
		return s.refused(ctx, logger)
	case errors.Is(readErr, errs.ErrJetLoversSource):
		logger.WarnContext(ctx, "failed to read JetLovers", slog.Any("error", readErr))

		return s.onConnection(ctx, func(connections *repository.JetLoversConnection) error {
			return connections.Failed(ctx, now, readErr.Error())
		})
	default:
		return readErr
	}
}

func (s *Service) refused(ctx context.Context, logger *slog.Logger) error {
	logger.WarnContext(ctx, refusedReason, slog.Any("error", errs.ErrJetLoversRefused))

	reason := refusedReason

	err := s.onConnection(ctx, func(connections *repository.JetLoversConnection) error {
		return connections.SetState(ctx, model.ConnectionNeedsReconnect, &reason, s.now())
	})
	if err != nil {
		return err
	}

	if err = s.secrets.Delete(ctx, pluginapi.SecretScopeUser, secretToken); err != nil {
		return fmt.Errorf("deleting the refused JetLovers token: %w", err)
	}

	return nil
}

func (s *Service) onConnection(
	ctx context.Context,
	write func(*repository.JetLoversConnection) error,
) error {
	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return write(repository.NewJetLoversConnection(tx))
	})
	if err != nil {
		return fmt.Errorf("writing the JetLovers connection: %w", err)
	}

	return nil
}
