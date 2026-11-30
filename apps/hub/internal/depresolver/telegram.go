package depresolver

import (
	"fmt"
	"sync"
	"time"

	"github.com/mymmrac/telego"

	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/botmenu"
	tgcommand "github.com/abgeo/maroid/apps/hub/internal/telegram/command"
	"github.com/abgeo/maroid/apps/hub/internal/workspace"
)

// TelegramBot initializes and returns the Telegram bot instance.
func (c *Container) TelegramBot() (*telego.Bot, error) {
	c.telegramBot.mu.Lock()
	defer c.telegramBot.mu.Unlock()

	var err error

	c.telegramBot.once.Do(func() {
		c.telegramBot.instance, err = telegram.NewBot(c.Config())
	})

	if err != nil {
		c.telegramBot.once = sync.Once{}

		return nil, fmt.Errorf("initializing telegram bot: %w", err)
	}

	return c.telegramBot.instance, nil
}

// TelegramUpdatesHandler initializes and returns the Telegram updates handler.
func (c *Container) TelegramUpdatesHandler() (*telegram.ChannelHandler, error) {
	c.telegramUpdatesHandler.mu.Lock()
	defer c.telegramUpdatesHandler.mu.Unlock()

	var err error

	c.telegramUpdatesHandler.once.Do(func() {
		c.telegramUpdatesHandler.instance, err = c.buildTelegramUpdatesHandler()
	})

	if err != nil {
		c.telegramUpdatesHandler.once = sync.Once{}

		return nil, fmt.Errorf("initializing telegram updates handler: %w", err)
	}

	return c.telegramUpdatesHandler.instance, nil
}

// buildTelegramUpdatesHandler resolves every dependency of the updates handler.
func (c *Container) buildTelegramUpdatesHandler() (*telegram.ChannelHandler, error) {
	bot, err := c.TelegramBot()
	if err != nil {
		return nil, err
	}

	router, err := c.HTTPRouter()
	if err != nil {
		return nil, err
	}

	routes, err := c.telegramRoutes()
	if err != nil {
		return nil, err
	}

	handler, err := telegram.NewUpdatesHandler(
		c.Config(),
		c.Logger(),
		bot,
		router,
		routes,
		c.BotLinks(),
	)
	if err != nil {
		return nil, fmt.Errorf("building the telegram updates handler: %w", err)
	}

	return handler, nil
}

// telegramRoutes resolves every part that an update reaches.
func (c *Container) telegramRoutes() (telegram.Routes, error) {
	conversationEngine, err := c.TelegramConversationEngine()
	if err != nil {
		return telegram.Routes{}, err
	}

	identityResolver, err := c.IdentityResolver()
	if err != nil {
		return telegram.Routes{}, err
	}

	chats, err := c.ChatSelection()
	if err != nil {
		return telegram.Routes{}, err
	}

	pluginMessages, err := c.TelegramMessageRouter()
	if err != nil {
		return telegram.Routes{}, err
	}

	runner, err := c.TelegramActionRunner()
	if err != nil {
		return telegram.Routes{}, err
	}

	menu, err := c.botMenu()
	if err != nil {
		return telegram.Routes{}, err
	}

	return telegram.Routes{
		Identities:      identityResolver,
		Chats:           chats,
		PluginMessages:  pluginMessages,
		Commands:        tgcommand.Commands(runner, menu, chats, conversationEngine),
		WorkspaceSelect: tgcommand.NewWorkspaceSelect(c.Logger(), chats, runner),
		Press:           botmenu.NewPress(c.Logger(), menu, runner, chats),
		Conversations:   conversationEngine,
	}, nil
}

func (c *Container) botMenu() (*botmenu.Menu, error) {
	chats, err := c.ChatSelection()
	if err != nil {
		return nil, err
	}

	dbInstance, err := c.Database()
	if err != nil {
		return nil, err
	}

	enablements, err := c.EnablementService()
	if err != nil {
		return nil, err
	}

	authorizer, err := c.Authorizer()
	if err != nil {
		return nil, err
	}

	return botmenu.NewMenu(botmenu.Sources{
		Actions:     c.TelegramActionRegistry(),
		Workspaces:  workspace.NewManager(dbInstance),
		Enablements: enablements,
		Authorizer:  authorizer,
		Choices:     chats,
	}), nil
}

// TelegramActionRegistry initializes and returns the registry of the bot actions.
func (c *Container) TelegramActionRegistry() *registry.TelegramActionRegistry {
	c.telegramActionRegistry.once.Do(func() {
		c.telegramActionRegistry.instance = registry.NewTelegramActionRegistry()
	})

	return c.telegramActionRegistry.instance
}

// BotLinks initializes and returns the builder of the start links.
func (c *Container) BotLinks() *registry.BotLinks {
	c.botLinks.once.Do(func() {
		c.botLinks.instance = &registry.BotLinks{}
	})

	return c.botLinks.instance
}

// TelegramActionRunner initializes and returns the runner of the bot actions.
func (c *Container) TelegramActionRunner() (*botmenu.Runner, error) {
	c.telegramActionRunner.mu.Lock()
	defer c.telegramActionRunner.mu.Unlock()

	var err error

	c.telegramActionRunner.once.Do(func() {
		c.telegramActionRunner.instance, err = c.buildTelegramActionRunner()
	})

	if err != nil {
		c.telegramActionRunner.once = sync.Once{}

		return nil, fmt.Errorf("initializing the runner of the bot actions: %w", err)
	}

	return c.telegramActionRunner.instance, nil
}

func (c *Container) buildTelegramActionRunner() (*botmenu.Runner, error) {
	chats, err := c.ChatSelection()
	if err != nil {
		return nil, err
	}

	access, err := c.workspaceAccess()
	if err != nil {
		return nil, err
	}

	return botmenu.NewRunner(c.TelegramActionRegistry(), botmenu.Checks{
		Logger:      c.Logger(),
		Prompter:    tgcommand.NewWorkspace(chats),
		Replier:     tgcommand.TextReply{},
		Workspaces:  workspace.NewManager(access.DB),
		Enablements: access.Enablements,
		Authorizer:  access.Authorizer,
		Pending:     botmenu.NewPending(time.Now),
	}), nil
}
