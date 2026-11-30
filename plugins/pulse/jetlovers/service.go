package jetlovers

import (
	"context"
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

const secretToken = "jetlovers.token"

// Deps holds what a Service needs.
type Deps struct {
	DB      pluginapi.PluginDB
	Secrets pluginapi.PluginSecrets
	Source  service.JetLoversSource
	Now     func() time.Time
}

// Service connects and syncs the JetLovers account of the acting user.
type Service struct {
	db      pluginapi.PluginDB
	secrets pluginapi.PluginSecrets
	source  service.JetLoversSource
	now     func() time.Time
}

// NewService creates a Service.
func NewService(deps Deps) *Service {
	return &Service{db: deps.DB, secrets: deps.Secrets, source: deps.Source, now: deps.Now}
}

// Connection answers the connection of the acting user, or nil when the person never
// connected.
func (s *Service) Connection(ctx context.Context) (*model.JetLoversConnection, error) {
	var connection *model.JetLoversConnection

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var err error

		connection, err = repository.NewJetLoversConnection(tx).Get(ctx)
		if err != nil {
			return fmt.Errorf("getting: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the JetLovers connection: %w", err)
	}

	return connection, nil
}

// Connect signs the person in at JetLovers, stores the token, and answers the
// connection. The password is never stored. The token of an account that is not the
// account of the first connection is signed out and never stored.
func (s *Service) Connect(
	ctx context.Context,
	logger *slog.Logger,
	email string,
	password string,
) (*model.JetLoversConnection, error) {
	logger = logger.With(slog.String("user_id", pluginapi.ActingUserFromContext(ctx)))

	token, account, err := s.source.SignIn(ctx, email, password)
	if err != nil {
		return nil, fmt.Errorf("signing in at JetLovers: %w", err)
	}

	connection, err := s.Connection(ctx)
	if err != nil {
		s.signOut(ctx, logger, token)

		return nil, err
	}

	if connection != nil && connection.JetLoversUserID != account {
		s.signOut(ctx, logger, token)

		return nil, errs.ErrJetLoversAccountDiffers
	}

	if err = s.store(ctx, account, token); err != nil {
		if deleteErr := s.secrets.Delete(
			ctx,
			pluginapi.SecretScopeUser,
			secretToken,
		); deleteErr != nil {
			logger.WarnContext(
				ctx,
				"failed to delete the JetLovers token",
				slog.Any("error", deleteErr),
			)
		}

		s.signOut(ctx, logger, token)

		return nil, err
	}

	return s.Connection(ctx)
}

// Disconnect deletes the JetLovers token, marks the connection disconnected, and
// signs the token out. The flights stay, and a person with no connection is no
// failure.
func (s *Service) Disconnect(ctx context.Context, logger *slog.Logger) error {
	logger = logger.With(slog.String("user_id", pluginapi.ActingUserFromContext(ctx)))

	token, err := s.secrets.Get(ctx, pluginapi.SecretScopeUser, secretToken)
	if err != nil && !errors.Is(err, pluginapi.ErrSecretAbsent) {
		return fmt.Errorf("reading the JetLovers token: %w", err)
	}

	if err = s.secrets.Delete(ctx, pluginapi.SecretScopeUser, secretToken); err != nil {
		return fmt.Errorf("deleting the JetLovers token: %w", err)
	}

	err = s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return repository.NewJetLoversConnection(tx).
			SetState(ctx, model.ConnectionDisconnected, nil, s.now())
	})
	if err != nil {
		return fmt.Errorf("disconnecting JetLovers: %w", err)
	}

	if token != "" {
		s.signOut(ctx, logger, token)
	}

	return nil
}

// store puts the token, then connects the account.
func (s *Service) store(ctx context.Context, account int64, token string) error {
	if err := s.secrets.Put(ctx, pluginapi.SecretScopeUser, secretToken, token); err != nil {
		return fmt.Errorf("storing the JetLovers token: %w", err)
	}

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return repository.NewJetLoversConnection(tx).Connect(ctx, account, s.now())
	})
	if err != nil {
		return fmt.Errorf("storing the JetLovers connection: %w", err)
	}

	return nil
}

// signOut ends the session of the token at JetLovers. A failure is a warning alone,
// since the token is already out of pulse.
func (s *Service) signOut(ctx context.Context, logger *slog.Logger, token string) {
	if err := s.source.SignOut(ctx, token); err != nil {
		logger.WarnContext(ctx, "failed to sign out at JetLovers", slog.Any("error", err))
	}
}
