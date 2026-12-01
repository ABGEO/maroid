package apikey

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/abgeo/maroid/apps/hub/internal/database"
	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/repository"
	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/rest/page"
)

// lastUseResolution is the age of a recorded last use below which a request records
// nothing, so a busy script writes once a minute and not on every request.
const lastUseResolution = time.Minute

// Created is a new key with its value. Only the answer that creates the key holds it.
type Created struct {
	Key   model.APIKey
	Value Value
}

// FieldError names the field of a create that fails, and the reason.
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string {
	return "api key: " + e.Field + ": " + e.Reason
}

// Option changes a Service.
type Option func(*Service)

// WithClock replaces the clock that reads the current date of a person.
func WithClock(now func() time.Time) Option {
	return func(service *Service) {
		service.now = now
	}
}

// Service creates, lists, revokes, and resolves the API keys.
type Service struct {
	logger *slog.Logger
	db     *sqlx.DB
	now    func() time.Time
}

// NewService creates a Service on the database.
func NewService(logger *slog.Logger, db *sqlx.DB, options ...Option) *Service {
	service := &Service{
		logger: logger.With(slog.String("component", "service"), slog.String("service", "apikey")),
		db:     db,
		now:    time.Now,
	}

	for _, option := range options {
		option(service)
	}

	return service
}

// Create writes a key of the acting user for the workspace of the input. A field
// that fails answers a *FieldError, and a workspace that the acting user is no member
// of answers errs.ErrMemberNotFound.
func (s *Service) Create(ctx context.Context, input model.APIKeyInput) (*Created, error) {
	zone := pluginapi.ActingTimeZone(ctx)

	if failure := s.validate(input, zone); failure != nil {
		return nil, failure
	}

	value, err := Generate()
	if err != nil {
		return nil, fmt.Errorf("generating an api key: %w", err)
	}

	insert := model.APIKeyInsert{
		APIKeyInput: input,
		Digest:      value.Digest(),
		LastFour:    value.LastFour(),
		ExpiresAt:   endOf(input.ExpiresOn, zone),
	}

	key, err := database.FetchScopeTx(ctx, s.db, func(tx *sqlx.Tx) (*model.APIKey, error) {
		return repository.NewAPIKey(tx).
			Create(ctx, insert)
	})
	if err != nil {
		return nil, fmt.Errorf("creating an api key: %w", err)
	}

	return &Created{Key: *key, Value: value}, nil
}

// endOf answers the start of the day after the date in the zone, which is the moment
// that the key stops. A later change of the zone of the person does not move it.
func endOf(date *time.Time, zone *time.Location) *time.Time {
	if date == nil {
		return nil
	}

	year, month, day := date.Date()
	end := time.Date(year, month, day+1, 0, 0, 0, 0, zone)

	return &end
}

// List answers one page of the keys of the acting user.
func (s *Service) List(ctx context.Context, asked page.Request) (page.Window[model.APIKey], error) {
	var window page.Window[model.APIKey]

	err := database.WithScopeTx(ctx, s.db, func(tx *sqlx.Tx) error {
		keys := repository.NewAPIKey(tx)

		var readErr error

		window, readErr = page.Read(
			ctx,
			asked,
			func(ctx context.Context, seek page.Seek) ([]model.APIKey, error) {
				return keys.List(ctx, seek)
			},
			func(key model.APIKey) string { return key.ID },
		)
		if readErr != nil {
			return fmt.Errorf("reading the page: %w", readErr)
		}

		return nil
	})
	if err != nil {
		return page.Window[model.APIKey]{}, fmt.Errorf("listing the api keys: %w", err)
	}

	return window, nil
}

// Revoke deletes one key of the acting user. A key that the acting user does not hold
// answers errs.ErrAPIKeyNotFound.
func (s *Service) Revoke(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("revoking an api key: %w", errs.ErrAPIKeyNotFound)
	}

	err := database.WithScopeTx(ctx, s.db, func(tx *sqlx.Tx) error {
		return repository.NewAPIKey(tx).Delete(ctx, id)
	})
	if err != nil {
		return fmt.Errorf("revoking an api key: %w", err)
	}

	return nil
}

// ResolveAPIKey answers the grant of the active key that raw names, and its active
// user record. A malformed, unknown, revoked, or expired key answers
// errs.ErrAPIKeyNotFound. A blocked user answers the grant with errs.ErrUserNotFound,
// so the caller names the key that it refuses.
func (s *Service) ResolveAPIKey(
	ctx context.Context,
	raw string,
) (*model.APIKeyGrant, *model.User, error) {
	value, ok := Parse(raw)
	if !ok {
		return nil, nil, fmt.Errorf("resolving an api key: %w", errs.ErrAPIKeyNotFound)
	}

	// The digest stays in a context of its own, so no later transaction of the
	// request carries it.
	lookup := database.ContextWithAPIKeyDigest(ctx, value.Digest())

	var (
		grant *model.APIKeyGrant
		user  *model.User
	)

	err := database.WithScopeTx(lookup, s.db, func(tx *sqlx.Tx) error {
		var readErr error

		grant, readErr = repository.NewAPIKey(tx).GetByDigest(lookup, value.Digest())
		if readErr != nil {
			return fmt.Errorf("reading the key: %w", readErr)
		}

		user, readErr = repository.NewUser(tx).GetActiveByID(lookup, grant.UserID)
		if readErr != nil {
			return fmt.Errorf("reading the user record of the key: %w", readErr)
		}

		return nil
	})
	if err != nil {
		return grant, nil, fmt.Errorf("resolving an api key: %w", err)
	}

	s.recordUse(ctx, grant)

	return grant, user, nil
}

func (s *Service) validate(input model.APIKeyInput, zone *time.Location) *FieldError {
	switch length := utf8.RuneCountInString(input.Name); {
	case length == 0:
		return &FieldError{Field: "name", Reason: "the value is empty"}
	case length > model.APIKeyNameMaxLength:
		return &FieldError{Field: "name", Reason: "the value is too long"}
	}

	if _, err := uuid.Parse(input.WorkspaceID); err != nil {
		return &FieldError{Field: "workspace_id", Reason: "the value is not a UUID"}
	}

	if input.ExpiresOn != nil {
		year, month, day := s.now().In(zone).Date()
		today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

		if !input.ExpiresOn.After(today) {
			return &FieldError{Field: "expires_on", Reason: "the date is not after today"}
		}
	}

	return nil
}

// recordUse writes the last use when the recorded one is older than the resolution.
// A failure leaves the request to proceed, because the last use is a hint for the
// person and not a condition of the access.
func (s *Service) recordUse(ctx context.Context, grant *model.APIKeyGrant) {
	if grant.LastUsedAt != nil && s.now().Sub(*grant.LastUsedAt) < lastUseResolution {
		return
	}

	owner := pluginapi.ContextWithActingUser(ctx, grant.UserID)

	err := database.WithScopeTx(owner, s.db, func(tx *sqlx.Tx) error {
		return repository.NewAPIKey(tx).Touch(owner, grant.ID)
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		s.logger.WarnContext(ctx, "recording the last use of an api key failed",
			slog.String("api_key_id", grant.ID), slog.Any("error", err))
	}
}
