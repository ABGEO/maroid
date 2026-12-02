// Plugin that asks a person short questions on Telegram and records the answers.
package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/message"
	"github.com/abgeo/maroid/libs/pluginconfig"
	"github.com/abgeo/maroid/plugins/pulse/cli"
	"github.com/abgeo/maroid/plugins/pulse/config"
	"github.com/abgeo/maroid/plugins/pulse/db"
	"github.com/abgeo/maroid/plugins/pulse/handler"
	"github.com/abgeo/maroid/plugins/pulse/jetlovers"
	"github.com/abgeo/maroid/plugins/pulse/job"
	"github.com/abgeo/maroid/plugins/pulse/permission"
	"github.com/abgeo/maroid/plugins/pulse/round"
	"github.com/abgeo/maroid/plugins/pulse/service"
	"github.com/abgeo/maroid/plugins/pulse/settings"
	"github.com/abgeo/maroid/plugins/pulse/swarm"
	"github.com/abgeo/maroid/plugins/pulse/telegram"
	"github.com/abgeo/maroid/plugins/pulse/telegram/action"
	pulseconversation "github.com/abgeo/maroid/plugins/pulse/telegram/conversation"
	"github.com/abgeo/maroid/plugins/pulse/widget"
	"github.com/abgeo/maroid/plugins/pulse/zone"
)

// Meta names the plugin. The hub reads it before it calls New.
//
//nolint:gochecknoglobals // the loader of the hub looks up the symbol Meta.
var Meta = pluginapi.Metadata{
	ID:          pluginapi.ParsePluginID("dev.maroid.pulse"),
	Name:        "Pulse",
	Description: "Check-ins that ask about your day on Telegram, and the values of the answers.",
	Version:     "0.7.0",
	APIVersion:  pluginapi.APIVersion,
}

// PulsePlugin keeps the questions, the check-ins, and the values of each person.
type PulsePlugin struct {
	logger    *slog.Logger
	db        pluginapi.PluginDB
	bot       pluginapi.TelegramBot
	rounds    *round.Service
	settings  *settings.Service
	receiver  *telegram.Receiver
	config    config.Config
	lookup    *job.Lookup
	swarm     *swarm.Service
	jetLovers *jetlovers.Service
	now       func() time.Time
	// conversations starts the conversation of a pause. The host gives it.
	conversations conversation.Engine
}

var (
	_ pluginapi.MigrationPlugin            = (*PulsePlugin)(nil)
	_ pluginapi.UIPlugin                   = (*PulsePlugin)(nil)
	_ pluginapi.RoutePlugin                = (*PulsePlugin)(nil)
	_ pluginapi.CronPlugin                 = (*PulsePlugin)(nil)
	_ pluginapi.PermissionPlugin           = (*PulsePlugin)(nil)
	_ pluginapi.TelegramActionPlugin       = (*PulsePlugin)(nil)
	_ pluginapi.TelegramConversationPlugin = (*PulsePlugin)(nil)
	_ pluginapi.TelegramMessagePlugin      = (*PulsePlugin)(nil)
	_ pluginapi.WidgetPlugin               = (*PulsePlugin)(nil)
	_ pluginapi.CommandPlugin              = (*PulsePlugin)(nil)
)

// New creates a plugin instance from the configuration of the place, the weather, and
// the Swarm sources.
//
//nolint:gochecknoglobals // the loader of the hub looks up the symbol New.
var New pluginapi.Constructor = func(host pluginapi.Host, cfg map[string]any) (pluginapi.Plugin, error) {
	var pluginConfig config.Config
	if err := pluginconfig.DecodeAndValidateConfig(cfg, &pluginConfig); err != nil {
		return nil, fmt.Errorf("decoding the configuration: %w", err)
	}

	zones, err := zone.NewFinder()
	if err != nil {
		return nil, fmt.Errorf("building the time zone finder: %w", err)
	}

	database, err := host.Database()
	if err != nil {
		return nil, fmt.Errorf("getting host database instance: %w", err)
	}

	messenger, err := host.TelegramMessenger()
	if err != nil {
		return nil, fmt.Errorf("getting host telegram messenger: %w", err)
	}

	bot, err := host.TelegramBot()
	if err != nil {
		return nil, fmt.Errorf("getting host telegram bot instance: %w", err)
	}

	secrets, err := host.Secrets()
	if err != nil {
		return nil, fmt.Errorf("getting host secrets: %w", err)
	}

	pages, err := host.Pages()
	if err != nil {
		return nil, fmt.Errorf("getting host pages: %w", err)
	}

	plugin := newPlugin(host.Logger(), database, messenger, bot, time.Now)
	plugin.config = pluginConfig
	plugin.conversations = host.TelegramConversationEngine()
	plugin.lookup = job.NewLookup(job.LookupDeps{
		Logger:   host.Logger(),
		DB:       database,
		Zones:    zones,
		Places:   service.NewPlaceClient(pluginConfig.Place, Meta.Version),
		Weathers: service.NewWeatherClient(pluginConfig.Weather),
		Limiter:  job.NewPlaceLimiter(),
		Now:      time.Now,
	})
	plugin.swarm = swarm.NewService(swarm.Deps{
		DB:      database,
		Secrets: secrets,
		Pages:   pages,
		Source:  service.NewSwarmClient(pluginConfig.Swarm),
		Config:  pluginConfig.Swarm,
		Now:     time.Now,
	})
	plugin.jetLovers = jetlovers.NewService(jetlovers.Deps{
		DB:      database,
		Secrets: secrets,
		Source:  service.NewJetLoversClient(pluginConfig.JetLovers),
		Now:     time.Now,
	})

	return plugin, nil
}

func newPlugin(
	logger *slog.Logger,
	database pluginapi.PluginDB,
	messenger message.Messenger,
	bot pluginapi.TelegramBot,
	now func() time.Time,
) *PulsePlugin {
	rounds := round.NewService(logger, database, messenger, now)

	return &PulsePlugin{
		logger:   logger,
		db:       database,
		bot:      bot,
		rounds:   rounds,
		settings: settings.NewService(database, rounds, now),
		receiver: telegram.NewReceiver(rounds),
		now:      now,
	}
}

// Migrations returns the migrations of the plugin schema.
func (p *PulsePlugin) Migrations() (fs.FS, error) {
	migrationsFS, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("getting migration FS: %w", err)
	}

	return migrationsFS, nil
}

// UIManifest returns the pages of the remote and its assets.
func (p *PulsePlugin) UIManifest() (*pluginapi.UIManifest, error) {
	assets, err := fs.Sub(uiAssets, "ui/dist")
	if err != nil {
		return nil, fmt.Errorf("getting UI manifest FS: %w", err)
	}

	return &pluginapi.UIManifest{
		Routes: []pluginapi.UIRoute{
			{Label: "Records", Children: []pluginapi.UIRoute{
				{Path: "/data", Label: "Data"},
				{Path: "/history", Label: "History"},
			}},
			{Path: "/map", Label: "Map"},
			{Path: "/calendar", Label: "Calendar"},
			{Label: "Sources", Children: []pluginapi.UIRoute{
				{Path: "/swarm", Label: "Swarm"},
				{Path: "/flights", Label: "Flights"},
			}},
			{Label: "Setup", Children: []pluginapi.UIRoute{
				{Path: "/checkins", Label: "Check-ins"},
				{Path: "/questions", Label: "Questions"},
				{Path: "/health", Label: "Apple Health"},
				{Path: "/preferences", Label: "Preferences"},
			}},
		},
		Assets: assets,
	}, nil
}

// Routes returns the HTTP routes of the plugin.
func (p *PulsePlugin) Routes() ([]pluginapi.Route, error) {
	return slices.Concat(
		handler.NewSettingsHandler(p.logger, p.settings, p.now).Routes(),
		handler.NewQuestionHandler(p.logger, p.db, p.now).Routes(),
		handler.NewValueHandler(p.logger, p.db).Routes(),
		handler.NewRoundHandler(p.logger, p.db).Routes(),
		handler.NewCheckinHandler(p.logger, p.db, p.now).Routes(),
		handler.NewSourceHandler(p.config).Routes(),
		handler.NewLocationHandler(p.logger, p.db).Routes(),
		handler.NewEventHandler(p.logger, p.db).Routes(),
		handler.NewSwarmHandler(p.logger, p.db, p.swarm).Routes(),
		handler.NewJetLoversHandler(p.logger, p.db, p.jetLovers).Routes(),
		handler.NewHealthHandler(p.logger, p.db, p.now).Routes(),
	), nil
}

// CronJobs returns the tick, which runs every minute, the lookup and the Swarm sync,
// which run every hour, and the JetLovers sync, which runs every day, each for each
// active user.
func (p *PulsePlugin) CronJobs() ([]pluginapi.CronJob, error) {
	return []pluginapi.CronJob{
		job.NewTick(p.db, p.rounds, p.now),
		p.lookup,
		job.NewSwarmSync(p.logger, p.swarm),
		job.NewJetLoversSync(p.logger, p.jetLovers),
	}, nil
}

// Commands returns the backfill of the Swarm check-ins of one person.
func (p *PulsePlugin) Commands() []*cobra.Command {
	return []*cobra.Command{cli.NewSwarmCommand(cli.NewSwarmBackfill(p.logger, p.swarm))}
}

// Permissions returns the permissions that the routes and the commands name.
func (p *PulsePlugin) Permissions() ([]pluginapi.Permission, error) {
	return []pluginapi.Permission{
		{
			Name:        permission.CheckinsUse,
			Description: "Keep your own check-ins, questions, and values",
			Lowest:      pluginapi.RoleViewer,
		},
		{
			Name:        permission.EventsRead,
			Description: "Read your own events on the calendar",
			Lowest:      pluginapi.RoleViewer,
		},
	}, nil
}

// TelegramActions returns Pause and Resume.
func (p *PulsePlugin) TelegramActions() ([]pluginapi.TelegramAction, error) {
	return []pluginapi.TelegramAction{
		action.NewPause(p.conversations),
		action.NewResume(p.settings, p.bot),
	}, nil
}

// TelegramConversations returns the conversation that asks for the end of a pause.
func (p *PulsePlugin) TelegramConversations() ([]conversation.Conversation, error) {
	return []conversation.Conversation{
		pulseconversation.NewPause(action.NewEnder(p.settings, p.now), p.bot),
	}, nil
}

// Widgets returns the widget of the check-ins of today, for the home page.
func (p *PulsePlugin) Widgets() ([]pluginapi.Widget, error) {
	return []pluginapi.Widget{widget.NewToday(p.db, p.now)}, nil
}

// OnTelegramPress answers a press on a message of a round.
func (p *PulsePlugin) OnTelegramPress(ctx context.Context, press message.Press) (string, error) {
	return p.receiver.OnTelegramPress(ctx, press) //nolint:wrapcheck // the receiver wraps it.
}

// OnTelegramReply takes a typed reply or a shared location on a claimed question.
func (p *PulsePlugin) OnTelegramReply(ctx context.Context, reply message.Reply) error {
	return p.receiver.OnTelegramReply(ctx, reply) //nolint:wrapcheck // the receiver wraps it.
}
