package telegram

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/config"
	"github.com/abgeo/maroid/apps/hub/internal/middleware"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/botmenu"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/command"
	telegrammiddleware "github.com/abgeo/maroid/apps/hub/internal/telegram/middleware"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/pluginmsg"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
)

// UpdatesHandler represents a handler for Telegram updates.
type UpdatesHandler interface {
	Handle(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Routes holds every part that an update reaches.
type Routes struct {
	Logger          *slog.Logger
	Identities      auth.IdentityResolver
	Chats           command.WorkspaceChats
	PluginMessages  *pluginmsg.Router
	Commands        []command.Command
	WorkspaceSelect *command.WorkspaceSelect
	Press           *botmenu.Press
	Conversations   conversation.Engine
}

// Install registers the middlewares and the handlers on the bot handler. A command
// reaches the hub before an open conversation.
func (r Routes) Install(handler *th.BotHandler) {
	handler.Use(telegrammiddleware.ActingUser(r.Logger, r.Identities))
	handler.Use(telegrammiddleware.ActingWorkspace(r.Logger, r.Chats))
	handler.Use(r.PluginMessages.Middleware())

	for _, cmd := range r.Commands {
		name := cmd.Meta().Name

		handler.Handle(wrapCommandHandler(cmd), th.CommandEqual(name))
		r.Logger.Info("command handler has been registered", slog.String("command", name))
	}

	handler.Handle(
		r.WorkspaceSelect.Handle,
		th.CallbackDataPrefix(command.WorkspaceCallbackPrefix),
	)
	handler.Handle(r.Press.Handle, th.CallbackDataPrefix(botmenu.DataPrefix))
	handler.Handle(command.Unknown{}.Handle, th.AnyCommand())
	handler.Handle(
		r.PluginMessages.Fallback(func(ctx *th.Context, update telego.Update) error {
			return r.Conversations.HandleMessage(ctx, update)
		}),
	)
}

// ChannelHandler is an implementation of UpdatesHandler that handles Telegram updates via webhooks.
type ChannelHandler struct {
	cfg                       *config.Config
	bot                       *telego.Bot
	logger                    *slog.Logger
	router                    chi.Router
	routes                    Routes
	links                     *registry.BotLinks
	allowedNetworksMiddleware func(http.Handler) http.Handler

	updates    <-chan telego.Update
	botHandler *th.BotHandler
}

var _ UpdatesHandler = (*ChannelHandler)(nil)

// NewUpdatesHandler creates a new ChannelHandler for handling Telegram updates.
func NewUpdatesHandler(
	cfg *config.Config,
	logger *slog.Logger,
	bot *telego.Bot,
	router chi.Router,
	routes Routes,
	links *registry.BotLinks,
) (*ChannelHandler, error) {
	logger = logger.With(
		slog.String("component", "telegram-updates-handler"),
	)

	allowedNetworksMiddleware, err := middleware.AllowedNetworks(
		logger,
		cfg.Telegram.Webhook.AllowedNetworks,
	)
	if err != nil {
		return nil, fmt.Errorf("initializing allowed networks middleware: %w", err)
	}

	ctx := context.Background()

	routes.Logger = logger

	handlerInstance := &ChannelHandler{
		cfg:                       cfg,
		bot:                       bot,
		logger:                    logger,
		router:                    router,
		routes:                    routes,
		links:                     links,
		allowedNetworksMiddleware: allowedNetworksMiddleware,
	}

	handlerInstance.updates, err = bot.UpdatesViaWebhook(
		ctx,
		handlerInstance.getWebhookHandler(),
		webhookOptions(ctx, cfg, bot)...)
	if err != nil {
		return nil, fmt.Errorf("creating telegram updates via webhook: %w", err)
	}

	handlerInstance.botHandler, err = th.NewBotHandler(bot, handlerInstance.updates)
	if err != nil {
		return nil, fmt.Errorf("creating telegram bot handler: %w", err)
	}

	return handlerInstance, nil
}

func webhookOptions(
	ctx context.Context,
	cfg *config.Config,
	bot *telego.Bot,
) []telego.WebhookOption {
	if !cfg.Telegram.Setup {
		return nil
	}

	return []telego.WebhookOption{
		telego.WithWebhookSet(ctx, webhookParams(cfg, bot.SecretToken())),
	}
}

// webhookParams names the address that Telegram posts every update to, built
// from the one stored external address.
func webhookParams(cfg *config.Config, secret string) *telego.SetWebhookParams {
	return &telego.SetWebhookParams{
		URL:         cfg.Server.ExternalAddress(cfg.Telegram.Webhook.Path),
		SecretToken: secret,
	}
}

// Handle starts handling Telegram updates.
func (h *ChannelHandler) Handle(ctx context.Context) error {
	h.routes.Install(h.botHandler) //nolint:contextcheck // th.Context is the context of the update.

	err := h.setCommands(ctx)
	if err != nil {
		return err
	}

	h.readUsername(ctx)

	err = h.botHandler.Start()
	if err != nil {
		return fmt.Errorf("starting telegram bot handler: %w", err)
	}

	return nil
}

// Stop stops handling Telegram updates.
func (h *ChannelHandler) Stop(ctx context.Context) error {
	err := h.botHandler.StopWithContext(ctx)
	if err != nil {
		return fmt.Errorf("stopping telegram bot handler: %w", err)
	}

	return nil
}

func (h *ChannelHandler) getWebhookHandler() func(handler telego.WebhookHandler) error {
	return func(handler telego.WebhookHandler) error {
		h.router.With(h.allowedNetworksMiddleware).
			Post(h.cfg.Telegram.Webhook.Path, func(w http.ResponseWriter, r *http.Request) {
				defer func() { _ = r.Body.Close() }()

				if r.Header.Get(telego.WebhookSecretTokenHeader) != h.bot.SecretToken() {
					w.WriteHeader(http.StatusUnauthorized)

					return
				}

				data, err := io.ReadAll(r.Body)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)

					return
				}

				if err = handler(r.Context(), data); err != nil {
					w.WriteHeader(http.StatusInternalServerError)

					return
				}

				w.WriteHeader(http.StatusOK)
			})

		return nil
	}
}

func wrapCommandHandler(cmd command.Command) th.Handler {
	return func(ctx *th.Context, update telego.Update) error {
		if err := cmd.Handle(ctx, update); err != nil {
			return fmt.Errorf("handling the command %s: %w", cmd.Meta().Name, err)
		}

		return nil
	}
}

// setCommands registers the commands of the hub one time for the default scope. The
// list does not depend on the chat, the workspace, or the role.
func (h *ChannelHandler) setCommands(ctx context.Context) error {
	if !h.cfg.Telegram.Setup {
		return nil
	}

	commands := make([]telego.BotCommand, 0, len(h.routes.Commands))
	for _, cmd := range h.routes.Commands {
		meta := cmd.Meta()
		commands = append(commands, telego.BotCommand{
			Command:     meta.Name,
			Description: meta.Description,
			IsEphemeral: meta.Ephemeral,
		})
	}

	err := h.bot.SetMyCommands(ctx, &telego.SetMyCommandsParams{
		Commands: commands,
		Scope:    tu.ScopeDefault(),
	})
	if err != nil {
		return fmt.Errorf("setting the bot commands: %w", err)
	}

	return nil
}

// readUsername gives the start links of the report the name of the bot. A failure
// leaves each link out, and the plugin detail page shows the link code instead.
func (h *ChannelHandler) readUsername(ctx context.Context) {
	me, err := h.bot.GetMe(ctx)
	if err != nil {
		h.logger.WarnContext(ctx, "reading the name of the bot", slog.Any("error", err))

		return
	}

	h.links.SetUsername(me.Username)
}
