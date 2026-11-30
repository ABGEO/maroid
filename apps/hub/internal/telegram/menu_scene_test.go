package telegram_test

import (
	"io/fs"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/db"
	"github.com/abgeo/maroid/apps/hub/internal/auth"
	"github.com/abgeo/maroid/apps/hub/internal/authz"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/botmenu"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/command"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/conversation"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/pluginmsg"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/telegramtest"
	"github.com/abgeo/maroid/apps/hub/internal/timezone"
	"github.com/abgeo/maroid/apps/hub/internal/workspace"
	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/testdb"
)

const (
	telegramOfNina = int64(4200)
	parkingID      = "dev.maroid.parking"
	parkingName    = "Tbilisi Parking"
	jasmineName    = "Jasmine"
	pulseName      = "Pulse"
	jasmineID      = "dev.maroid.jasmine"
	pulseID        = "dev.maroid.pulse"
	parkingStart   = "dev_maroid_parking_start"
	jasmineCare    = "dev_maroid_jasmine_care"
)

// ran is one run of a bot action, with the request and the acting workspace.
type ran struct {
	request   telego.Update
	workspace string
}

// recorded is a bot action that records each run.
type recorded struct {
	meta pluginapi.TelegramActionMeta

	mu   sync.Mutex
	runs []ran
}

func (r *recorded) Meta() pluginapi.TelegramActionMeta { return r.meta }

func (r *recorded) Run(ctx *th.Context, update telego.Update) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.runs = append(
		r.runs,
		ran{request: update, workspace: pluginapi.ActingWorkspaceFromContext(ctx)},
	)

	return nil
}

func (r *recorded) ran() []ran {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]ran(nil), r.runs...)
}

// offered is one bot action of a plugin of the scene.
type offered struct {
	plugin     string
	name       string
	id         string
	label      string
	permission string
	lowest     pluginapi.Role
}

// offeredActions answers the bot actions of section 4.3 of the specification.
func offeredActions() []offered {
	return []offered{
		{parkingID, parkingName, "start", "Start", "sessions.write", pluginapi.RoleEditor},
		{parkingID, parkingName, "stop", "Stop", "sessions.write", pluginapi.RoleEditor},
		{parkingID, parkingName, "status", "Status", "sessions.read", pluginapi.RoleViewer},
		{parkingID, parkingName, "balance", "Balance", "sessions.read", pluginapi.RoleViewer},
		{jasmineID, jasmineName, "care", "Needs care", "plants.read", pluginapi.RoleViewer},
		{pulseID, pulseName, "pause", "Pause", "checkins.use", pluginapi.RoleViewer},
		{pulseID, pulseName, "resume", "Resume", "checkins.use", pluginapi.RoleViewer},
	}
}

// loadedPlugins answers that the hub loaded every plugin.
type loadedPlugins struct{}

func (loadedPlugins) Has(string) bool { return true }

// menuScene runs the routes of the hub over a database of the test containers and the
// fake Telegram API. Nina is an editor of Home and a manager of Work. Home enables
// Jasmine, Pulse, and Tbilisi Parking. Work enables Jasmine.
type menuScene struct {
	instance *testdb.Instance
	api      *telegramtest.API
	updates  chan telego.Update
	done     chan struct{}
	actions  map[string]*recorded
	chats    *workspace.ChatSelection

	nina       string
	home, work string
	queryID    int
}

func newMenuScene(t *testing.T) *menuScene {
	t.Helper()

	scene := startScene(t)
	scene.nina = scene.person(t, "Nina", telegramOfNina)
	scene.home = scene.place(t, "Home", jasmineID, pulseID, parkingID)
	scene.work = scene.place(t, "Work", jasmineID)
	scene.join(t, scene.home, scene.nina, pluginapi.RoleEditor)
	scene.join(t, scene.work, scene.nina, pluginapi.RoleManager)
	scene.serve(t, offeredActions())

	return scene
}

func startScene(t *testing.T) *menuScene {
	t.Helper()

	instance := testdb.Start(t)

	migrations, err := fs.Sub(db.GetMigrationsFS(), "migrations")
	require.NoError(t, err)

	instance.Migrate(t, "public", migrations)

	return &menuScene{
		instance: instance,
		updates:  make(chan telego.Update),
		done:     make(chan struct{}),
		actions:  map[string]*recorded{},
		chats:    workspace.NewChatSelection(instance.DB),
	}
}

// serve registers the bot actions and starts the routes of the hub.
func (s *menuScene) serve(t *testing.T, offers []offered) {
	t.Helper()

	logger := slog.New(slog.DiscardHandler)
	bot, api := telegramtest.NewBot(t)
	s.api = api

	actions, authorizer := s.register(t, offers)
	enablements := workspace.NewEnablements(s.instance.DB, loadedPlugins{})
	workspaces := workspace.NewManager(s.instance.DB)
	engine := conversation.NewEngine(
		registry.NewTelegramConversationRegistry(), conversation.NewMemoryStore(), logger,
	)

	receivers := registry.NewTelegramMessageRegistry()

	runner := botmenu.NewRunner(actions, botmenu.Checks{
		Logger:      logger,
		Prompter:    command.NewWorkspace(s.chats),
		Replier:     command.TextReply{},
		Workspaces:  workspaces,
		Enablements: enablements,
		Authorizer:  authorizer,
		Pending:     botmenu.NewPending(time.Now),
	})
	menu := botmenu.NewMenu(botmenu.Sources{
		Actions:     actions,
		Workspaces:  workspaces,
		Enablements: enablements,
		Authorizer:  authorizer,
		Choices:     s.chats,
	})

	handler, err := th.NewBotHandler(bot, s.updates)
	require.NoError(t, err)

	handler.Use(func(ctx *th.Context, update telego.Update) error {
		defer func() { s.done <- struct{}{} }()

		return ctx.Next(update)
	})

	telegram.Routes{
		Logger:          logger,
		Identities:      auth.NewResolver(s.instance.DB, timezone.New(logger)),
		Chats:           s.chats,
		PluginMessages:  pluginmsg.NewRouter(logger, s.instance.DB, bot, receivers, engine),
		Commands:        command.Commands(runner, menu, s.chats, engine),
		WorkspaceSelect: command.NewWorkspaceSelect(logger, s.chats, runner),
		Press:           botmenu.NewPress(logger, menu, runner, s.chats),
		Conversations:   engine,
	}.Install(handler)

	go func() { _ = handler.Start() }()

	t.Cleanup(func() { close(s.updates) })
}

// register records each bot action under its link code, and answers the registry and
// an authorizer of the permissions of the bot actions.
func (s *menuScene) register(
	t *testing.T,
	offers []offered,
) (*registry.TelegramActionRegistry, *authz.RoleAuthorizer) {
	t.Helper()

	actions := registry.NewTelegramActionRegistry()
	permissions, err := authz.NewPermissionRegistry()
	require.NoError(t, err)

	registered := map[string]bool{}

	for _, offer := range offers {
		id := pluginapi.ParsePluginID(offer.plugin)
		permission := registry.PermissionName(id, offer.permission)

		if !registered[permission] {
			require.NoError(t, permissions.Register(registry.PermissionEntry{
				Name: permission, Lowest: offer.lowest,
			}))

			registered[permission] = true
		}

		action := &recorded{meta: pluginapi.TelegramActionMeta{
			ID: offer.id, Label: offer.label, Permission: offer.permission,
		}}
		code := registry.LinkCode(id, offer.id)
		s.actions[code] = action

		require.NoError(t, actions.Register(registry.TelegramAction{
			PluginID:   id,
			PluginName: offer.name,
			Code:       code,
			Permission: permission,
			Action:     action,
		}))
	}

	return actions, authz.NewRoleAuthorizer(permissions)
}

func (s *menuScene) person(t *testing.T, name string, telegramID int64) string {
	t.Helper()

	var id string

	require.NoError(t, s.instance.DB.Get(
		&id, `INSERT INTO public.users (first_name) VALUES ($1) RETURNING id;`, name,
	))

	_, err := s.instance.DB.Exec(
		`INSERT INTO public.identities (user_id, provider, provider_user_id)
		VALUES ($1, 'telegram', $2);`,
		id, strconv.FormatInt(telegramID, 10),
	)
	require.NoError(t, err)

	return id
}

func (s *menuScene) place(t *testing.T, name string, plugins ...string) string {
	t.Helper()

	var id string

	require.NoError(t, s.instance.DB.Get(
		&id, `INSERT INTO public.workspaces (name) VALUES ($1) RETURNING id;`, name,
	))

	for _, plugin := range plugins {
		s.enable(t, id, plugin)
	}

	return id
}

func (s *menuScene) enable(t *testing.T, workspaceID, pluginID string) {
	t.Helper()

	_, err := s.instance.DB.Exec(
		`INSERT INTO public.workspace_plugins (workspace_id, plugin_id) VALUES ($1, $2);`,
		workspaceID, pluginID,
	)
	require.NoError(t, err)
}

func (s *menuScene) disable(t *testing.T, workspaceID, pluginID string) {
	t.Helper()

	_, err := s.instance.DB.Exec(
		`DELETE FROM public.workspace_plugins WHERE workspace_id = $1 AND plugin_id = $2;`,
		workspaceID, pluginID,
	)
	require.NoError(t, err)
}

func (s *menuScene) join(t *testing.T, workspaceID, userID string, role pluginapi.Role) {
	t.Helper()

	_, err := s.instance.DB.Exec(
		`INSERT INTO public.workspace_members (workspace_id, user_id, role) VALUES ($1, $2, $3);`,
		workspaceID, userID, role,
	)
	require.NoError(t, err)
}

func (s *menuScene) changeRole(t *testing.T, workspaceID, userID string, role pluginapi.Role) {
	t.Helper()

	_, err := s.instance.DB.Exec(
		`UPDATE public.workspace_members SET role = $3 WHERE workspace_id = $1 AND user_id = $2;`,
		workspaceID, userID, role,
	)
	require.NoError(t, err)
}

// selectIn stores the workspace as the selection of the private chat of Nina.
func (s *menuScene) selectIn(t *testing.T, workspaceID string) {
	t.Helper()

	_, err := s.chats.Select(
		pluginapi.ContextWithActingUser(t.Context(), s.nina), telegramOfNina, workspaceID,
	)
	require.NoError(t, err)
}

// selected answers the workspace that the private chat of Nina acts in.
func (s *menuScene) selected(t *testing.T) string {
	t.Helper()

	acting, _, err := s.chats.Acting(
		pluginapi.ContextWithActingUser(t.Context(), s.nina), telegramOfNina,
	)
	require.NoError(t, err)

	return acting
}

// say passes one text of Nina in her private chat, as a command when it starts with a
// slash, and waits until the routes end.
func (s *menuScene) say(text string) {
	message := &telego.Message{
		MessageID: 1,
		Date:      time.Now().Unix(),
		Chat:      telego.Chat{ID: telegramOfNina, Type: telego.ChatTypePrivate},
		From:      &telego.User{ID: telegramOfNina},
		Text:      text,
	}

	if strings.HasPrefix(text, "/") {
		name, _, _ := strings.Cut(text, " ")
		message.Entities = []telego.MessageEntity{{Type: "bot_command", Length: len(name)}}
	}

	s.updates <- telego.Update{Message: message}

	<-s.done
}

// press passes a press of Nina on the last message that the bot sent, and waits until
// the routes end.
func (s *menuScene) press(data string) {
	s.queryID++

	s.updates <- telego.Update{CallbackQuery: &telego.CallbackQuery{
		ID:   "query-" + strconv.Itoa(s.queryID),
		From: telego.User{ID: telegramOfNina},
		Message: &telego.Message{
			MessageID: s.api.LastSentID(),
			Date:      time.Now().Unix(),
			Chat:      telego.Chat{ID: telegramOfNina, Type: telego.ChatTypePrivate},
		},
		Data: data,
	}}

	<-s.done
}

// texts answers the text of each call of the method, in order.
func (s *menuScene) texts(method string) []string {
	calls := s.api.CallsOf(method)

	texts := make([]string, 0, len(calls))
	for _, call := range calls {
		texts = append(texts, call.Text())
	}

	return texts
}

// lastView answers the text and the buttons of the last message that the bot sent or
// edited.
func (s *menuScene) lastView() (string, [][]string) {
	for _, call := range slices.Backward(s.api.Calls()) {
		if call.Method != "sendMessage" && call.Method != "editMessageText" {
			continue
		}

		return call.Text(), buttonTexts(call.Markup())
	}

	return "", nil
}

func buttonTexts(markup map[string]any) [][]string {
	rows, _ := markup["inline_keyboard"].([]any)

	texts := make([][]string, 0, len(rows))

	for _, row := range rows {
		buttons, _ := row.([]any)

		line := make([]string, 0, len(buttons))
		for _, button := range buttons {
			fields, _ := button.(map[string]any)
			text, _ := fields["text"].(string)
			line = append(line, text)
		}

		texts = append(texts, line)
	}

	return texts
}
