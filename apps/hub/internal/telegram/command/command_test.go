package command_test

import (
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/command"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/conversation"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/telegramtest"
	conversationapi "github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
)

const (
	chatOfNina    = 4100
	telegramNina  = 4200
	careCode      = "dev_maroid_jasmine_care"
	sendMessage   = "sendMessage"
	unknownAnswer = "I do not know this command. Send /menu to see what I can do."
)

// runs records each link code that the start command passes, and knows careCode only.
type runs struct {
	mu       sync.Mutex
	codes    []string
	requests []telego.Update
}

func (r *runs) Run(_ *th.Context, request telego.Update, code string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if code != careCode {
		return false, nil
	}

	r.codes = append(r.codes, code)
	r.requests = append(r.requests, request)

	return true, nil
}

// askLocation is the step ask_location of the conversation start_parking. It counts
// each message that reaches it.
type askLocation struct {
	mu      sync.Mutex
	reached int
}

func (s *askLocation) ID() string { return "ask_location" }

func (s *askLocation) OnEnter(*conversationapi.Context, telego.Update) error { return nil }

func (s *askLocation) OnMessage(*conversationapi.Context, telego.Update) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.reached++

	return "", nil
}

type startParking struct {
	step *askLocation
}

func (c startParking) ID() string { return "start_parking" }

func (c startParking) Entry() string { return c.step.ID() }

func (c startParking) Steps() map[string]conversationapi.Step {
	return map[string]conversationapi.Step{c.step.ID(): c.step}
}

// bot runs the commands of the hub in a bot handler over the fake Telegram API.
type bot struct {
	api     *telegramtest.API
	updates chan telego.Update
	done    chan struct{}
	runs    *runs
	engine  *conversation.Engine
	step    *askLocation
}

func newBot(t *testing.T) *bot {
	t.Helper()

	telegramBot, api := telegramtest.NewBot(t)
	conversations := registry.NewTelegramConversationRegistry()
	step := &askLocation{}
	require.NoError(t, conversations.Register(startParking{step: step}))

	harness := &bot{
		api:     api,
		updates: make(chan telego.Update),
		done:    make(chan struct{}),
		runs:    &runs{},
		engine: conversation.NewEngine(
			conversations, conversation.NewMemoryStore(), slog.New(slog.DiscardHandler),
		),
		step: step,
	}

	handler, err := th.NewBotHandler(telegramBot, harness.updates)
	require.NoError(t, err)

	handler.Use(func(ctx *th.Context, update telego.Update) error {
		defer func() { harness.done <- struct{}{} }()

		return ctx.Next(update)
	})
	handler.Handle(command.NewStart(harness.runs).Handle, th.CommandEqual("start"))
	handler.Handle(command.Help{}.Handle, th.CommandEqual("help"))
	handler.Handle(command.NewCancel(harness.engine).Handle, th.CommandEqual("cancel"))
	handler.Handle(command.Unknown{}.Handle, th.AnyCommand())
	handler.Handle(func(ctx *th.Context, update telego.Update) error {
		return harness.engine.HandleMessage(ctx, update)
	})

	go func() { _ = handler.Start() }()

	t.Cleanup(func() { close(harness.updates) })

	return harness
}

// send passes one command of Nina in her private chat, and waits until the handler
// ends.
func (b *bot) send(text string) {
	command, _, _ := strings.Cut(text, " ")

	message := messageOfNina()
	message.Text = text
	message.Entities = []telego.MessageEntity{
		{Type: "bot_command", Offset: 0, Length: len(command)},
	}

	b.pass(message)
}

func (b *bot) pass(message *telego.Message) {
	b.updates <- telego.Update{Message: message}

	<-b.done
}

func messageOfNina() *telego.Message {
	return &telego.Message{
		MessageID: 1,
		Chat:      telego.Chat{ID: chatOfNina, Type: telego.ChatTypePrivate},
		From:      &telego.User{ID: telegramNina},
	}
}

// BOTMENU-SC-002: A typed name of a bot action answers the text of an unknown command,
// and runs no bot action.
func TestATypedBotActionAnswersTheUnknownCommand(t *testing.T) {
	t.Parallel()

	harness := newBot(t)
	harness.send("/dev_maroid_parking_start")

	sends := harness.api.CallsOf(sendMessage)
	require.Len(t, sends, 1)
	assert.Equal(t, unknownAnswer, sends[0].Text())
	assert.Empty(t, harness.runs.codes)
}

// BOTMENU-SC-003: The help names the five commands, and names no bot action.
func TestTheHelpNamesTheCommandsAndNoBotAction(t *testing.T) {
	t.Parallel()

	harness := newBot(t)
	harness.send("/help")

	sends := harness.api.CallsOf(sendMessage)
	require.Len(t, sends, 1)

	text := sends[0].Text()
	for _, name := range []string{"/start", "/menu", "/workspace", "/help", "/cancel"} {
		assert.Contains(t, text, name)
	}

	assert.NotContains(t, text, "dev_maroid")
	assert.NotContains(t, text, "Needs care")
}

// BOTMENU-SC-019: A start link runs its bot action once, with a request of no text from
// the person in the chat.
func TestAStartLinkRunsItsBotAction(t *testing.T) {
	t.Parallel()

	harness := newBot(t)
	harness.send("/start " + careCode)

	assert.Equal(t, []string{careCode}, harness.runs.codes)
	require.Len(t, harness.runs.requests, 1)

	request := harness.runs.requests[0].Message
	assert.Empty(t, request.Text)
	assert.Equal(t, int64(chatOfNina), request.Chat.ID)
	assert.Equal(t, int64(telegramNina), request.From.ID)
	assert.Empty(t, harness.api.CallsOf(sendMessage))
}

// BOTMENU-SC-020: A start link whose code names no bot action answers one message that
// names /menu, and runs nothing.
func TestAnUnknownStartLinkNamesTheMenu(t *testing.T) {
	t.Parallel()

	harness := newBot(t)
	harness.send("/start dev_maroid_nothing")

	sends := harness.api.CallsOf(sendMessage)
	require.Len(t, sends, 1)
	assert.Equal(t, "I do not know this link. Send /menu to see what I can do.", sends[0].Text())
	assert.Empty(t, harness.runs.codes)
}

// BOTMENU-SC-004: /cancel ends the open conversation and removes the keys of its step,
// and a later location reaches no step.
func TestCancelEndsTheOpenConversation(t *testing.T) {
	t.Parallel()

	harness := newBot(t)
	require.NoError(t, harness.engine.Start(
		t.Context(), telego.Update{Message: messageOfNina()}, "start_parking",
	))

	harness.send("/cancel")

	location := messageOfNina()
	location.Location = &telego.Location{Latitude: 41.7, Longitude: 44.8}
	harness.pass(location)

	sends := harness.api.CallsOf(sendMessage)
	require.Len(t, sends, 1)
	assert.Equal(t, "Cancelled.", sends[0].Text())
	assert.Equal(t, true, sends[0].Markup()["remove_keyboard"])
	assert.Zero(t, harness.step.reached)
}

// BOTMENU-SC-005: /cancel with no open conversation says that nothing ends.
func TestCancelWithNoConversation(t *testing.T) {
	t.Parallel()

	harness := newBot(t)
	harness.send("/cancel")

	sends := harness.api.CallsOf(sendMessage)
	require.Len(t, sends, 1)
	assert.Equal(t, "Nothing to cancel.", sends[0].Text())
}
