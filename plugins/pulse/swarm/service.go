package swarm

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/service"
)

const (
	secretToken = "swarm.token"
	secretState = "swarm.state"

	stateLifetime = 10 * time.Minute
	stateBytes    = 32

	callbackPattern = "/swarm/callback"
	preferencesPath = "/preferences"
	outcomeParam    = "swarm"
)

// Outcome names the result of a return from Swarm, which Preferences shows.
type Outcome string

// The outcomes of a return from Swarm.
const (
	OutcomeConnected      Outcome = "connected"
	OutcomeRefused        Outcome = "refused"
	OutcomeInvalid        Outcome = "invalid"
	OutcomeAccountDiffers Outcome = "account_differs"
	OutcomeFailed         Outcome = "failed"
)

// Callback is the query of a return from Swarm.
type Callback struct {
	State string
	Code  string
	Error string
}

// Deps holds what a Service needs.
type Deps struct {
	DB      pluginapi.PluginDB
	Secrets pluginapi.PluginSecrets
	Pages   pluginapi.PluginPages
	Source  service.SwarmSource
	Config  config.SwarmConfig
	Now     func() time.Time
}

// Service connects, syncs, and backfills the Swarm account of the acting user.
type Service struct {
	db      pluginapi.PluginDB
	secrets pluginapi.PluginSecrets
	pages   pluginapi.PluginPages
	source  service.SwarmSource
	cfg     config.SwarmConfig
	now     func() time.Time
}

// NewService creates a Service.
func NewService(deps Deps) *Service {
	return &Service{
		db:      deps.DB,
		secrets: deps.Secrets,
		pages:   deps.Pages,
		source:  deps.Source,
		cfg:     deps.Config,
		now:     deps.Now,
	}
}

// Available reports whether the installation holds the credentials of Maroid at
// Swarm.
func (s *Service) Available() bool {
	return s.cfg.Available()
}

// Connection answers the connection of the acting user, or nil when the person never
// connected.
func (s *Service) Connection(ctx context.Context) (*model.SwarmConnection, error) {
	var connection *model.SwarmConnection

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var err error

		connection, err = repository.NewSwarmConnection(tx).Get(ctx)
		if err != nil {
			return fmt.Errorf("getting: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the Swarm connection: %w", err)
	}

	return connection, nil
}

// Start stores a new state for 10 minutes, and answers the address of Swarm that asks
// the person to allow Maroid.
func (s *Service) Start(ctx context.Context) (string, error) {
	if !s.Available() {
		return "", errs.ErrSwarmUnavailable
	}

	raw := make([]byte, stateBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("drawing the state: %w", err)
	}

	state := base64.RawURLEncoding.EncodeToString(raw)

	err := s.secrets.PutUntil(
		ctx,
		pluginapi.SecretScopeUser,
		secretState,
		state,
		s.now().Add(stateLifetime),
	)
	if err != nil {
		return "", fmt.Errorf("storing the state: %w", err)
	}

	redirect, err := s.pages.RouteURL(ctx, callbackPattern)
	if err != nil {
		return "", fmt.Errorf("building the return address: %w", err)
	}

	address, err := url.JoinPath(s.cfg.AuthURL, "oauth2", "authenticate")
	if err != nil {
		return "", fmt.Errorf("building the address of Swarm: %w", err)
	}

	return address + "?" + url.Values{
		"client_id":     {s.cfg.ClientID},
		"response_type": {"code"},
		"redirect_uri":  {redirect},
		"state":         {state},
	}.Encode(), nil
}

// Finish takes the return from Swarm and answers its outcome. The state serves once.
// The token of the account of the first connection is stored, and the token of
// another account is not.
func (s *Service) Finish(ctx context.Context, logger *slog.Logger, callback Callback) Outcome {
	logger = logger.With(slog.String("user_id", pluginapi.ActingUserFromContext(ctx)))

	stored, err := s.secrets.Get(ctx, pluginapi.SecretScopeUser, secretState)
	if deleteErr := s.secrets.Delete(
		ctx,
		pluginapi.SecretScopeUser,
		secretState,
	); deleteErr != nil {
		logger.WarnContext(ctx, "failed to delete the state", slog.Any("error", deleteErr))
	}

	switch {
	case callback.Error != "":
		logger.WarnContext(ctx, "the person did not allow Maroid at Swarm")

		return OutcomeRefused
	case err != nil || callback.Code == "" ||
		subtle.ConstantTimeCompare([]byte(stored), []byte(callback.State)) != 1:
		logger.WarnContext(ctx, "the return from Swarm holds no valid state or code")

		return OutcomeInvalid
	}

	token, swarmUserID, err := s.account(ctx, callback.Code)
	if err != nil {
		logger.WarnContext(ctx, "failed to read the Swarm account", slog.Any("error", err))

		return OutcomeFailed
	}

	return s.connect(ctx, logger, token, swarmUserID)
}

// ReturnURL answers the address of Preferences that shows the outcome.
func (s *Service) ReturnURL(ctx context.Context, outcome Outcome) (string, error) {
	address, err := s.pages.PageURL(ctx, preferencesPath)
	if err != nil {
		return "", fmt.Errorf("building the address of Preferences: %w", err)
	}

	return address + "?" + url.Values{outcomeParam: {string(outcome)}}.Encode(), nil
}

// Disconnect deletes the Swarm token and marks the connection disconnected. The
// Swarm check-ins stay, and a person with no connection is no failure.
func (s *Service) Disconnect(ctx context.Context) error {
	if err := s.secrets.Delete(ctx, pluginapi.SecretScopeUser, secretToken); err != nil {
		return fmt.Errorf("deleting the Swarm token: %w", err)
	}

	err := s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return repository.NewSwarmConnection(tx).
			SetState(ctx, model.ConnectionDisconnected, nil, s.now())
	})
	if err != nil {
		return fmt.Errorf("disconnecting Swarm: %w", err)
	}

	return nil
}

func (s *Service) account(ctx context.Context, code string) (string, string, error) {
	redirect, err := s.pages.RouteURL(ctx, callbackPattern)
	if err != nil {
		return "", "", fmt.Errorf("building the return address: %w", err)
	}

	token, err := s.source.Exchange(ctx, code, redirect)
	if err != nil {
		return "", "", fmt.Errorf("exchanging the code: %w", err)
	}

	swarmUserID, err := s.source.Self(ctx, token)
	if err != nil {
		return "", "", fmt.Errorf("reading the Swarm user: %w", err)
	}

	return token, swarmUserID, nil
}

func (s *Service) connect(
	ctx context.Context,
	logger *slog.Logger,
	token string,
	swarmUserID string,
) Outcome {
	connection, err := s.Connection(ctx)
	if err != nil {
		logger.WarnContext(ctx, "failed to read the Swarm connection", slog.Any("error", err))

		return OutcomeFailed
	}

	if connection != nil && connection.SwarmUserID != swarmUserID {
		logger.WarnContext(ctx, "the Swarm account differs from the first connection")

		return OutcomeAccountDiffers
	}

	if err = s.secrets.Put(ctx, pluginapi.SecretScopeUser, secretToken, token); err != nil {
		logger.WarnContext(ctx, "failed to store the Swarm token", slog.Any("error", err))

		return OutcomeFailed
	}

	err = s.db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return repository.NewSwarmConnection(tx).
			Connect(ctx, swarmUserID, s.now())
	})
	if err == nil {
		return OutcomeConnected
	}

	if deleteErr := s.secrets.Delete(
		ctx,
		pluginapi.SecretScopeUser,
		secretToken,
	); deleteErr != nil {
		logger.WarnContext(ctx, "failed to delete the Swarm token", slog.Any("error", deleteErr))
	}

	if errors.Is(err, errs.ErrSwarmAccountDiffers) {
		logger.WarnContext(ctx, "the Swarm account differs from the first connection")

		return OutcomeAccountDiffers
	}

	logger.WarnContext(ctx, "failed to store the Swarm connection", slog.Any("error", err))

	return OutcomeFailed
}
