package pulsetest

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/service"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
)

// The addresses that the fake pages answer, the account of Nina at Swarm, and the
// venue of her Swarm check-ins.
const (
	PalmebiLat    = 41.717039
	PalmebiLng    = 44.797151
	TbilisiOffset = 240

	DeckBase     = "https://deck.example/w/W/plugins/dev.maroid.pulse"
	RouteBase    = "https://hub.example/workspaces/W/plugins/dev.maroid.pulse/api"
	AuthURL      = "https://foursquare.example"
	NinaSwarmID  = "1415872141"
	SwarmToken   = "token-of-nina"
	ClientID     = "client-id"
	ClientSecret = "client-secret"
)

// SwarmConfig answers a configuration that holds the credentials of Maroid.
func SwarmConfig() config.SwarmConfig {
	return config.SwarmConfig{
		ClientID:       ClientID,
		ClientSecret:   ClientSecret,
		APIURL:         "https://api.foursquare.example",
		AuthURL:        AuthURL,
		Version:        "20261129",
		Attribution:    "Powered by Foursquare",
		AttributionURL: "https://foursquare.com",
		Timeout:        time.Second,
	}
}

type secret struct {
	value   string
	expires *time.Time
}

// Secrets is a fake pluginapi.PluginSecrets over the clock. It keeps each value in
// memory.
type Secrets struct {
	mu     sync.Mutex
	clock  *Clock
	values map[string]secret
}

var _ pluginapi.PluginSecrets = (*Secrets)(nil)

// NewSecrets answers an empty store over the clock.
func NewSecrets(clock *Clock) *Secrets {
	return &Secrets{clock: clock, values: map[string]secret{}}
}

func secretKey(ctx context.Context, scope pluginapi.SecretScope, name string) (string, error) {
	owner := pluginapi.ActingUserFromContext(ctx)
	if scope == pluginapi.SecretScopeWorkspace {
		owner = pluginapi.ActingWorkspaceFromContext(ctx)
	}

	if owner == "" {
		return "", pluginapi.ErrSecretScopeAbsent
	}

	return string(scope) + "/" + owner + "/" + name, nil
}

// Get answers the secret, or pluginapi.ErrSecretAbsent when none lives.
func (s *Secrets) Get(
	ctx context.Context,
	scope pluginapi.SecretScope,
	name string,
) (string, error) {
	key, err := secretKey(ctx, scope, name)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, found := s.values[key]
	if !found || (stored.expires != nil && !s.clock.Now().Before(*stored.expires)) {
		return "", pluginapi.ErrSecretAbsent
	}

	return stored.value, nil
}

// Put stores the secret with no expiry.
func (s *Secrets) Put(
	ctx context.Context,
	scope pluginapi.SecretScope,
	name string,
	value string,
) error {
	return s.put(ctx, scope, name, secret{value: value})
}

// PutUntil stores the secret until the moment.
func (s *Secrets) PutUntil(
	ctx context.Context,
	scope pluginapi.SecretScope,
	name string,
	value string,
	expiresAt time.Time,
) error {
	return s.put(ctx, scope, name, secret{value: value, expires: &expiresAt})
}

// Delete removes the secret.
func (s *Secrets) Delete(ctx context.Context, scope pluginapi.SecretScope, name string) error {
	key, err := secretKey(ctx, scope, name)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.values, key)

	return nil
}

// Value answers the user secret of the user under the name, and whether it lives.
func (s *Secrets) Value(user string, name string) (string, bool) {
	value, err := s.Get(ActingAs(user), pluginapi.SecretScopeUser, name)

	return value, err == nil
}

// Values answers every value that the store holds.
func (s *Secrets) Values() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	values := make([]string, 0, len(s.values))
	for _, stored := range s.values {
		values = append(values, stored.value)
	}

	return values
}

func (s *Secrets) put(
	ctx context.Context,
	scope pluginapi.SecretScope,
	name string,
	value secret,
) error {
	key, err := secretKey(ctx, scope, name)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.values[key] = value

	return nil
}

// Pages is a fake pluginapi.PluginPages of one workspace.
type Pages struct{}

var _ pluginapi.PluginPages = Pages{}

// PageURL answers the address of the page in the deck.
func (Pages) PageURL(_ context.Context, path string) (string, error) {
	return DeckBase + path, nil
}

// RouteURL answers the address of the route in the hub.
func (Pages) RouteURL(_ context.Context, pattern string) (string, error) {
	return RouteBase + pattern, nil
}

// Exchange is one exchange of a code that the fake Swarm received.
type Exchange struct {
	Code     string
	Redirect string
}

// Swarm is a fake service.SwarmSource. It holds the Swarm check-ins of one account,
// answers them oldest first in pages, and records each request.
type Swarm struct {
	mu        sync.Mutex
	exchanges []Exchange
	selves    int
	windows   []service.SwarmWindow
	items     []model.SwarmCheckin

	// UserID is the Swarm user id that Self answers.
	UserID string
	// ExchangeErr and SelfErr, when set, answer the exchange and Self.
	ExchangeErr error
	SelfErr     error
	// CheckinsErrs answers the next reads of the Swarm check-ins, one error each. A nil
	// item lets the read pass.
	CheckinsErrs []error
}

var _ service.SwarmSource = (*Swarm)(nil)

// NewSwarm answers a fake Swarm of the account of Nina.
func NewSwarm() *Swarm {
	return &Swarm{UserID: NinaSwarmID}
}

// Hold adds the Swarm check-ins to the account.
func (s *Swarm) Hold(checkins ...model.SwarmCheckin) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = append(s.items, checkins...)
	slices.SortStableFunc(s.items, func(a, b model.SwarmCheckin) int {
		return a.OccurredAt.Compare(b.OccurredAt)
	})
}

// Exchange answers the token of Nina.
func (s *Swarm) Exchange(_ context.Context, code string, redirect string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.exchanges = append(s.exchanges, Exchange{Code: code, Redirect: redirect})
	if s.ExchangeErr != nil {
		return "", s.ExchangeErr
	}

	return SwarmToken, nil
}

// Self answers UserID.
func (s *Swarm) Self(_ context.Context, token string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.selves++

	if s.SelfErr != nil {
		return "", s.SelfErr
	}

	if token != SwarmToken {
		return "", errs.ErrSwarmRefused
	}

	return s.UserID, nil
}

// Checkins answers the page of the window, as the client keeps it.
func (s *Swarm) Checkins(
	_ context.Context,
	token string,
	window service.SwarmWindow,
) (service.SwarmPage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.windows = append(s.windows, window)

	if len(s.CheckinsErrs) > 0 {
		err := s.CheckinsErrs[0]
		s.CheckinsErrs = s.CheckinsErrs[1:]

		if err != nil {
			return service.SwarmPage{}, err
		}
	}

	if token != SwarmToken {
		return service.SwarmPage{}, fmt.Errorf(
			"%w: the token is not the token of Nina",
			errs.ErrSwarmRefused,
		)
	}

	var inside []model.SwarmCheckin

	for _, item := range s.items {
		if item.OccurredAt.After(window.After) &&
			(window.Before == nil || item.OccurredAt.Before(*window.Before)) {
			inside = append(inside, item)
		}
	}

	start := min(window.Offset, len(inside))
	end := min(start+service.SwarmPageSize, len(inside))
	page := slices.Clone(inside[start:end])

	return service.SwarmPage{Checkins: page, Read: len(page)}, nil
}

// Exchanges answers every exchange so far.
func (s *Swarm) Exchanges() []Exchange {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.exchanges)
}

// Windows answers the window of every read of the Swarm check-ins so far.
func (s *Swarm) Windows() []service.SwarmWindow {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.windows)
}

// Requests answers the count of every request so far.
func (s *Swarm) Requests() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.exchanges) + s.selves + len(s.windows)
}

// Checkin answers a Swarm check-in at Palmebi at the moment, at the offset of Tbilisi.
func Checkin(swarmID string, occurred time.Time) model.SwarmCheckin {
	city, region, country, code := "Tbilisi", "City of Tbilisi", "Georgia", "GE"

	return model.SwarmCheckin{
		SwarmID: swarmID,
		Venue: model.SwarmVenue{
			SwarmID: "palmebi", Name: "Palmebi",
			Category: &model.SwarmCategory{SwarmID: "4d4b7105d754a06374d81259", Name: "Restaurant"},
			Latitude: PalmebiLat, Longitude: PalmebiLng,
			City: &city, Region: &region, Country: &country, CountryCode: &code,
		},
		OccurredAt:    occurred.UTC(),
		OffsetMinutes: TbilisiOffset,
	}
}

// StoreSwarm records the Swarm check-ins of the user, as a sync does.
func StoreSwarm(
	t *testing.T,
	database pluginapi.PluginDB,
	user string,
	checkins ...model.SwarmCheckin,
) {
	t.Helper()

	require.NoError(t, database.WithTx(ActingAs(user), func(tx *sqlx.Tx) error {
		if _, err := repository.NewSwarmCheckin(tx).Store(t.Context(), checkins); err != nil {
			return fmt.Errorf("storing the Swarm check-ins: %w", err)
		}

		return nil
	}))
}

// Logger answers a logger that writes to the logs of the Pulse.
func (p *Pulse) Logger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(p.Logs, nil))
}

// ConnectSwarm connects the Swarm account of the fake for the user at the moment of
// the clock.
func (p *Pulse) ConnectSwarm(t *testing.T, user string) {
	t.Helper()

	ctx := ActingAs(user)

	address, err := p.SwarmService.Start(ctx)
	require.NoError(t, err)

	parsed, err := url.Parse(address)
	require.NoError(t, err)

	outcome := p.SwarmService.Finish(
		ctx,
		p.Logger(),
		swarm.Callback{State: parsed.Query().Get("state"), Code: "abc"},
	)
	require.Equal(t, swarm.OutcomeConnected, outcome)
}
