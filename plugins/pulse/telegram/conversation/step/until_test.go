package step_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
	"github.com/abgeo/maroid/plugins/pulse/pulsetest"
	"github.com/abgeo/maroid/plugins/pulse/telegram/action"
	"github.com/abgeo/maroid/plugins/pulse/telegram/conversation/step"
)

const chatOfNina = 4100

type pauser struct {
	until *time.Time
}

func (p *pauser) Pause(_ context.Context, until time.Time) error {
	p.until = &until

	return nil
}

func (p *pauser) Resume(context.Context) error {
	p.until = nil

	return nil
}

// sent records each message that the step sends.
type sent struct {
	mu       sync.Mutex
	messages []*telego.SendMessageParams
}

func (s *sent) SendMessage(
	_ context.Context,
	params *telego.SendMessageParams,
) (*telego.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.messages = append(s.messages, params)

	return &telego.Message{}, nil
}

func (s *sent) SendPhoto(context.Context, *telego.SendPhotoParams) (*telego.Message, error) {
	return &telego.Message{}, nil
}

func (s *sent) AnswerCallbackQuery(context.Context, *telego.AnswerCallbackQueryParams) error {
	return nil
}

func (s *sent) EditMessageText(
	context.Context,
	*telego.EditMessageTextParams,
) (*telego.Message, error) {
	return &telego.Message{}, nil
}

var _ pluginapi.TelegramBot = (*sent)(nil)

func message(text string) telego.Update {
	return telego.Update{Message: &telego.Message{
		Chat: telego.Chat{ID: chatOfNina, Type: telego.ChatTypePrivate},
		From: &telego.User{ID: 1},
		Text: text,
	}}
}

// BOTMENU-SC-029: A wrong answer answers the help and stays in the step. The key
// 3 days pauses pulse until 10:00 three days later, and the answer removes the keys of
// the step.
func TestThePauseAsksAgainThenTakesALength(t *testing.T) {
	t.Parallel()

	now := pulsetest.At(28, 10, 0)
	paused := &pauser{}
	bot := &sent{}
	until := step.NewUntil(action.NewEnder(paused, func() time.Time { return now }), bot)
	ctx := &conversation.Context{
		Context: pulsetest.ActingAs(pulsetest.Nina),
		Data:    map[string]any{},
	}

	require.NoError(t, until.OnEnter(ctx, message("")))

	next, err := until.OnMessage(ctx, message("yesterday"))
	require.NoError(t, err)
	assert.Equal(t, step.UntilID, next)
	assert.Nil(t, paused.until)

	require.NoError(t, until.OnEnter(ctx, message("yesterday")))

	next, err = until.OnMessage(ctx, message("3 days"))
	require.NoError(t, err)
	assert.Empty(t, next)

	require.NotNil(t, paused.until)
	assert.True(t, paused.until.Equal(now.Add(72*time.Hour)))

	require.Len(t, bot.messages, 3)
	assert.Contains(t, bot.messages[0].Text, "Pause the check-ins until when?")
	assert.Equal(t, action.PauseHelp, bot.messages[1].Text)
	assert.Equal(t, "Check-ins paused until 1 Dec 2026, 10:00.", bot.messages[2].Text)
	assert.Equal(t, tu.ReplyKeyboardRemove(), bot.messages[2].ReplyMarkup)
}
