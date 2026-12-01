// Package depresolver provides dependency resolution utilities.
package depresolver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/mymmrac/telego"
	"github.com/robfig/cron/v3"

	"github.com/abgeo/maroid/apps/hub/internal/apikey"
	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/authz"
	"github.com/abgeo/maroid/apps/hub/internal/config"
	"github.com/abgeo/maroid/apps/hub/internal/dex"
	"github.com/abgeo/maroid/apps/hub/internal/file"
	"github.com/abgeo/maroid/apps/hub/internal/filestore"
	"github.com/abgeo/maroid/apps/hub/internal/handler"
	"github.com/abgeo/maroid/apps/hub/internal/healthcheck"
	"github.com/abgeo/maroid/apps/hub/internal/logger"
	"github.com/abgeo/maroid/apps/hub/internal/migrator"
	"github.com/abgeo/maroid/apps/hub/internal/notification"
	"github.com/abgeo/maroid/apps/hub/internal/openbao"
	"github.com/abgeo/maroid/apps/hub/internal/outbox"
	pluginhost "github.com/abgeo/maroid/apps/hub/internal/plugin/host"
	pluginloader "github.com/abgeo/maroid/apps/hub/internal/plugin/loader"
	"github.com/abgeo/maroid/apps/hub/internal/pluginsecret"
	"github.com/abgeo/maroid/apps/hub/internal/provider"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/secret"
	"github.com/abgeo/maroid/apps/hub/internal/settings"
	"github.com/abgeo/maroid/apps/hub/internal/telegram"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/botmenu"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/conversation"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/pluginmsg"
	"github.com/abgeo/maroid/apps/hub/internal/timezone"
	"github.com/abgeo/maroid/apps/hub/internal/user"
	"github.com/abgeo/maroid/apps/hub/internal/workspace"
	"github.com/abgeo/maroid/libs/rest/idempotency"
)

// Resolver defines an interface for resolving shared dependencies.
//
//nolint:interfacebloat
type Resolver interface {
	Config() *config.Config
	Logger() *slog.Logger
	HTTPRouter() (*chi.Mux, error)
	HTTPServer() (*http.Server, error)
	CloseHTTPServer() error
	Database() (*sqlx.DB, error)
	CloseDatabase() error
	WorkspaceService() (*workspace.Manager, error)
	WorkspaceRemover() (*workspace.Remover, error)
	ChatSelection() (*workspace.ChatSelection, error)
	EnablementService() (*workspace.Enablements, error)
	UserService() (user.Service, error)
	IdentityResolver() (auth.IdentityResolver, error)
	TimeZones() *timezone.Cache
	AuthService() (*auth.Service, error)
	OpenBaoSession() (*openbao.Session, error)
	DexClient() (*dex.GRPC, error)
	CloseDexClient() error
	ProviderService() (*provider.Manager, error)
	LocalAccounts() (*provider.Accounts, error)
	SecretCipher() (secret.Cipher, error)
	SecretKeys() (secret.Keys, error)
	HealthService() (*healthcheck.Service, error)
	SettingsRegistry() *registry.SettingsRegistry
	SettingsService() (settings.Service, error)
	IdempotencyStore() (idempotency.Store, error)
	Migrator() (*migrator.Migrator, error)
	PluginBinder() (*pluginhost.Binder, error)
	PluginLoader() (*pluginloader.Loader, error)
	TokenVerifier() (auth.TokenVerifier, error)
	OIDCService() (*auth.OIDCService, error)
	OIDCFlow() (*auth.OIDCFlow, error)
	CommandRegistry() (*registry.CommandRegistry, error)
	CronRegistry() (*registry.CronRegistry, error)
	MigrationRegistry() (*registry.MigrationRegistry, error)
	TelegramActionRegistry() *registry.TelegramActionRegistry
	BotLinks() *registry.BotLinks
	TelegramActionRunner() (*botmenu.Runner, error)
	TelegramConversationRegistry() (*registry.TelegramConversationRegistry, error)
	MQTTSubscriberRegistry() (*registry.MQTTSubscriberRegistry, error)
	PluginRegistry() *registry.PluginRegistry
	HandlerRegistry() (*handler.Registry, error)
	MCPToolRegistry() (*registry.MCPToolRegistry, error)
	UIRegistry() *registry.UIRegistry
	CapabilityRegistry() *registry.CapabilityRegistry
	PermissionRegistry() (*registry.PermissionRegistry, error)
	Authorizer() (authz.Authorizer, error)
	Cron() *cron.Cron
	NotificationTopicRegistry() *registry.NotificationTopicRegistry
	WidgetRegistry() *registry.WidgetRegistry
	FileKindRegistry() *registry.FileKindRegistry
	FileStore() *filestore.Client
	Files() (*file.Store, error)
	OutboxWorker() (*outbox.Worker, error)
	NotificationKinds() (*notification.KindRegistry, error)
	NotificationDispatcher() (*notification.Dispatcher, error)
	NotificationService() (notification.Service, error)
	TelegramBot() (*telego.Bot, error)
	TelegramUpdatesHandler() (*telegram.ChannelHandler, error)
	Close(ctx context.Context) error
}

// Container is the default implementation of the Resolver interface.
// It holds and manages application-wide dependencies.
type Container struct {
	config *config.Config
	logger *slog.Logger

	cron struct {
		once     sync.Once
		instance *cron.Cron
	}

	database struct {
		mu       sync.Mutex
		once     sync.Once
		instance *sqlx.DB
	}

	migrator struct {
		mu       sync.Mutex
		once     sync.Once
		instance *migrator.Migrator
	}

	workspaceService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *workspace.Manager
	}

	workspaceRemover struct {
		mu       sync.Mutex
		once     sync.Once
		instance *workspace.Remover
	}

	userService struct {
		mu       sync.Mutex
		once     sync.Once
		instance user.Service
	}

	enablementService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *workspace.Enablements
	}

	chatSelection struct {
		mu       sync.Mutex
		once     sync.Once
		instance *workspace.ChatSelection
	}

	identityResolver struct {
		mu       sync.Mutex
		once     sync.Once
		instance auth.IdentityResolver
	}

	timeZones struct {
		once     sync.Once
		instance *timezone.Cache
	}

	authService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *auth.Service
	}

	apiKeyService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *apikey.Service
	}

	openBaoSession struct {
		mu       sync.Mutex
		once     sync.Once
		instance *openbao.Session
	}

	dexClient struct {
		mu       sync.Mutex
		once     sync.Once
		instance *dex.GRPC
	}

	providerService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *provider.Manager
	}

	localAccounts struct {
		mu       sync.Mutex
		once     sync.Once
		instance *provider.Accounts
	}

	healthService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *healthcheck.Service
	}

	secretCipher struct {
		mu       sync.Mutex
		once     sync.Once
		instance *secret.Transit
	}

	pluginSecretStore struct {
		mu       sync.Mutex
		once     sync.Once
		instance *pluginsecret.Store
	}

	settingsRegistry struct {
		once     sync.Once
		instance *registry.SettingsRegistry
	}

	settingsService struct {
		mu       sync.Mutex
		once     sync.Once
		instance settings.Service
	}

	idempotencyStore struct {
		mu       sync.Mutex
		once     sync.Once
		instance idempotency.Store
	}

	httpRouter struct {
		mu       sync.Mutex
		once     sync.Once
		instance *chi.Mux
	}

	httpServer struct {
		mu       sync.Mutex
		once     sync.Once
		instance *http.Server
	}

	pluginBinder struct {
		mu       sync.Mutex
		once     sync.Once
		instance *pluginhost.Binder
	}

	pluginLoader struct {
		mu       sync.Mutex
		once     sync.Once
		instance *pluginloader.Loader
	}

	oidcService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *auth.OIDCService
	}

	oidcFlow struct {
		mu       sync.Mutex
		once     sync.Once
		instance *auth.OIDCFlow
	}

	tokenVerifier struct {
		mu       sync.Mutex
		once     sync.Once
		instance auth.TokenVerifier
	}

	commandRegistry struct {
		once     sync.Once
		instance *registry.CommandRegistry
	}

	cronRegistry struct {
		mu       sync.Mutex
		once     sync.Once
		instance *registry.CronRegistry
	}

	migrationRegistry struct {
		mu       sync.Mutex
		once     sync.Once
		instance *registry.MigrationRegistry
	}

	telegramActionRegistry struct {
		once     sync.Once
		instance *registry.TelegramActionRegistry
	}
	botLinks struct {
		once     sync.Once
		instance *registry.BotLinks
	}
	telegramActionRunner struct {
		mu       sync.Mutex
		once     sync.Once
		instance *botmenu.Runner
	}

	telegramConversationRegistry struct {
		mu       sync.Mutex
		once     sync.Once
		instance *registry.TelegramConversationRegistry
	}

	mqttSubscriberRegistry struct {
		once     sync.Once
		instance *registry.MQTTSubscriberRegistry
	}

	pluginRegistry struct {
		once     sync.Once
		instance *registry.PluginRegistry
	}

	handlerRegistry struct {
		mu       sync.Mutex
		once     sync.Once
		instance *handler.Registry
	}

	mcpToolRegistry struct {
		mu       sync.Mutex
		once     sync.Once
		instance *registry.MCPToolRegistry
	}

	uiRegistry struct {
		once     sync.Once
		instance *registry.UIRegistry
	}

	capabilityRegistry struct {
		once     sync.Once
		instance *registry.CapabilityRegistry
	}

	permissionRegistry struct {
		mu       sync.Mutex
		once     sync.Once
		instance *registry.PermissionRegistry
	}

	notificationTopicRegistry struct {
		once     sync.Once
		instance *registry.NotificationTopicRegistry
	}

	widgetRegistry struct {
		once     sync.Once
		instance *registry.WidgetRegistry
	}

	fileKindRegistry struct {
		once     sync.Once
		instance *registry.FileKindRegistry
	}

	fileStore struct {
		once     sync.Once
		instance *filestore.Client
	}

	files struct {
		mu       sync.Mutex
		once     sync.Once
		instance *file.Store
	}

	outboxWorker struct {
		mu       sync.Mutex
		once     sync.Once
		instance *outbox.Worker
	}

	notificationKinds struct {
		mu       sync.Mutex
		once     sync.Once
		instance *notification.KindRegistry
	}

	notificationService struct {
		mu       sync.Mutex
		once     sync.Once
		instance notification.Service
	}

	notificationDispatcher struct {
		mu       sync.Mutex
		once     sync.Once
		instance *notification.Dispatcher
	}

	telegramBot struct {
		mu       sync.Mutex
		once     sync.Once
		instance *telego.Bot
	}

	telegramUpdatesHandler struct {
		mu       sync.Mutex
		once     sync.Once
		instance *telegram.ChannelHandler
	}

	telegramConversationEngine struct {
		mu       sync.Mutex
		once     sync.Once
		instance *conversation.Engine
	}

	telegramMessageRegistry struct {
		once     sync.Once
		instance *registry.TelegramMessageRegistry
	}

	telegramMessageService struct {
		mu       sync.Mutex
		once     sync.Once
		instance *pluginmsg.Service
	}

	telegramMessageRouter struct {
		mu       sync.Mutex
		once     sync.Once
		instance *pluginmsg.Router
	}
}

var _ Resolver = (*Container)(nil)

// NewResolver creates a new dependency container initialized with the
// given configuration file.
func NewResolver() (*Container, error) {
	cfg, err := config.New("")
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	loggerInstance, err := logger.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("initializing logger: %w", err)
	}

	return &Container{
		config: cfg,
		logger: loggerInstance,
	}, nil
}

// Config returns the loaded application configuration.
func (c *Container) Config() *config.Config {
	return c.config
}

// Logger returns the initialized slog logger instance.
func (c *Container) Logger() *slog.Logger {
	return c.logger
}

// Close gracefully shuts down managed dependencies.
func (c *Container) Close(_ context.Context) error {
	return errors.Join(
		c.CloseHTTPServer(),
		c.CloseDatabase(),
		c.CloseDexClient(),
	)
}
