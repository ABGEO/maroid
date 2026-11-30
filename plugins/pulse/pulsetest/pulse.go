package pulsetest

import (
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/jetlovers"
	"github.com/abgeo/maroid/plugins/pulse/job"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/repository"
	"github.com/abgeo/maroid/plugins/pulse/round"
	"github.com/abgeo/maroid/plugins/pulse/service"
	"github.com/abgeo/maroid/plugins/pulse/settings"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
	pulsezone "github.com/abgeo/maroid/plugins/pulse/zone"
)

// Pulse holds the services of pulse over one schema, one clock, and one fake
// messenger.
type Pulse struct {
	DB        pluginapi.PluginDB
	Clock     *Clock
	Messenger *Messenger
	Rounds    *round.Service
	Settings  *settings.Service
	Tick      *job.Tick
	Lookup    *job.Lookup
	Places    *Places
	Weathers  *Weathers
	Limiter   *Limiter
	Logs      *Logs
	Secrets   *Secrets
	Swarm     *Swarm
	// SwarmService serves the Swarm routes, the job swarm-sync, and the backfill.
	SwarmService *swarm.Service
	JetLovers    *JetLovers
	// JetLoversService serves the JetLovers routes and the job jetlovers-sync, over a
	// real client of the fake JetLovers.
	JetLoversService *jetlovers.Service
}

// The clock of New starts on 24 November 2026 at 06:00.
const (
	startDay  = 24
	startHour = 6
)

// New starts a schema and builds the services over it, with the clock at the moment
// of Nina on 24 November 2026 at 06:00.
func New(t *testing.T) *Pulse {
	t.Helper()

	database := Schema(t)
	clock := NewClock(At(startDay, startHour, 0))
	messenger := &Messenger{}
	rounds := round.NewService(slog.New(slog.DiscardHandler), database, messenger, clock.Now)

	zones, err := pulsezone.NewFinder()
	require.NoError(t, err)

	pulse := &Pulse{
		DB:        database,
		Clock:     clock,
		Messenger: messenger,
		Rounds:    rounds,
		Settings:  settings.NewService(database, rounds, clock.Now),
		Tick:      job.NewTick(database, rounds, clock.Now),
		Places:    &Places{},
		Weathers:  &Weathers{},
		Limiter:   &Limiter{},
		Logs:      &Logs{},
		Secrets:   NewSecrets(clock),
		Swarm:     NewSwarm(),
	}

	pulse.SwarmService = pulse.NewSwarmService(SwarmConfig())

	var jetLoversURL string

	pulse.JetLovers, jetLoversURL = NewJetLovers(t)
	pulse.JetLoversService = jetlovers.NewService(jetlovers.Deps{
		DB:      database,
		Secrets: pulse.Secrets,
		Source: service.NewJetLoversClient(config.JetLoversConfig{
			APIURL: jetLoversURL, Timeout: time.Second,
		}),
		Now: clock.Now,
	})

	pulse.Lookup = job.NewLookup(job.LookupDeps{
		Logger:   slog.New(slog.NewJSONHandler(pulse.Logs, nil)),
		DB:       database,
		Zones:    zones,
		Places:   pulse.Places,
		Weathers: pulse.Weathers,
		Limiter:  pulse.Limiter,
		Now:      clock.Now,
	})

	return pulse
}

// NewSwarmService answers a Swarm service of the configuration over the fakes of the
// Pulse.
func (p *Pulse) NewSwarmService(cfg config.SwarmConfig) *swarm.Service {
	return swarm.NewService(swarm.Deps{
		DB:      p.DB,
		Secrets: p.Secrets,
		Pages:   Pages{},
		Source:  p.Swarm,
		Config:  cfg,
		Now:     p.Clock.Now,
	})
}

// LookupAt moves the clock to the moment and runs the lookup for the user.
func (p *Pulse) LookupAt(t *testing.T, user string, moment time.Time) {
	t.Helper()

	p.Clock.Set(moment)
	require.NoError(t, p.Lookup.Run(ActingAs(user)))
}

// AddLocation stores a value of the location question of Nina at the coordinate, and
// answers its id.
func (p *Pulse) AddLocation(t *testing.T, occurred time.Time, latitude, longitude float64) string {
	t.Helper()

	question := ID(t, p.DB, Nina, "SELECT id::text FROM questions WHERE type = 'location' LIMIT 1")
	value := model.Value{
		QuestionID: question,
		Type:       model.QuestionTypeLocation,
		OccurredAt: occurred,
		AnsweredAt: occurred,
		Source:     model.SourceTelegram,
		Latitude:   &latitude,
		Longitude:  &longitude,
	}

	require.NoError(t, p.DB.WithTx(ActingAs(Nina), func(tx *sqlx.Tx) error {
		if err := repository.NewValue(tx).Insert(t.Context(), &value); err != nil {
			return fmt.Errorf("storing the location: %w", err)
		}

		return nil
	}))

	return value.ID
}

// TurnOn turns pulse on for the user at the moment of the clock.
func (p *Pulse) TurnOn(t *testing.T, user string) {
	t.Helper()

	_, err := p.Settings.Put(ActingAs(user), true, nil, nil)
	require.NoError(t, err)
}

// TickAt moves the clock to the moment and runs the tick for the user.
func (p *Pulse) TickAt(t *testing.T, user string, moment time.Time) {
	t.Helper()

	p.Clock.Set(moment)
	require.NoError(t, p.Tick.Run(ActingAs(user)))
}

// Press presses the button of the message as Nina at the moment, and answers the
// notice.
func (p *Pulse) Press(t *testing.T, moment time.Time, id message.ID, value string) string {
	t.Helper()

	p.Clock.Set(moment)

	notice, err := p.Rounds.Press(ActingAs(Nina), message.Press{Message: id, Value: value})
	require.NoError(t, err)

	return notice
}

// Reply sends a reply on the message as Nina at the moment.
func (p *Pulse) Reply(t *testing.T, moment time.Time, reply message.Reply) {
	t.Helper()

	p.Clock.Set(moment)
	require.NoError(t, p.Rounds.Reply(ActingAs(Nina), reply))
}

// QuestionID answers the id of the question of Nina with the prompt.
func (p *Pulse) QuestionID(t *testing.T, prompt string) string {
	t.Helper()

	return ID(t, p.DB, Nina, "SELECT id::text FROM questions WHERE prompt = $1", prompt)
}
