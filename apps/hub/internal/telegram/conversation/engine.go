package conversation

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/mymmrac/telego"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	telegramupdate "github.com/abgeo/maroid/apps/hub/internal/telegram/update"
	telegramconversationapi "github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
)

// Engine is responsible for managing Telegram conversations, including handling incoming messages
// and starting new conversations.
type Engine struct {
	registry *registry.TelegramConversationRegistry
	store    telegramconversationapi.Store
	logger   *slog.Logger
}

var _ telegramconversationapi.Engine = (*Engine)(nil)

// NewEngine creates a new Engine with the given conversation registry and state store.
func NewEngine(
	registry *registry.TelegramConversationRegistry,
	store telegramconversationapi.Store,
	logger *slog.Logger,
) *Engine {
	return &Engine{
		registry: registry,
		store:    store,
		logger:   logger,
	}
}

// Holds reports whether the person with the Telegram identifier holds an open
// conversation.
func (e *Engine) Holds(telegramUserID string) bool {
	state, _ := e.store.Get(telegramUserID)

	return state != nil
}

// Cancel ends the open conversation of the person with the Telegram identifier. It
// reports false when the person holds none.
func (e *Engine) Cancel(_ context.Context, telegramUserID string) (bool, error) {
	state, err := e.store.Get(telegramUserID)
	if err != nil {
		return false, fmt.Errorf("reading the conversation state: %w", err)
	}

	if state == nil {
		return false, nil
	}

	if err = e.store.Clear(telegramUserID); err != nil {
		return false, fmt.Errorf("clearing the conversation state: %w", err)
	}

	return true, nil
}

// HandleMessage processes an incoming Telegram update, updates the conversation state accordingly,
// and triggers the appropriate step handlers.
// If there is no active conversation for the user, it simply returns without doing anything.
//
//nolint:funlen // sequential conversation state machine; splitting would obscure the flow
func (e *Engine) HandleMessage(ctx context.Context, update telego.Update) error {
	userID := strconv.FormatInt(telegramupdate.SentFrom(update).ID, 10)

	state, _ := e.store.Get(userID)
	if state == nil {
		return nil // no active conversation
	}

	convo := e.registry.Get(state.ConversationID)
	if convo == nil {
		return fmt.Errorf(
			"getting conversation %s: %w",
			state.ConversationID,
			errs.ErrTelegramConversationNotFound,
		)
	}

	step := e.registry.Step(state.ConversationID, state.StepID)
	if step == nil {
		return fmt.Errorf(
			"getting step %s for conversation %s: %w",
			state.StepID,
			state.ConversationID,
			errs.ErrTelegramConversationStepNotFound,
		)
	}

	conversationCtx := &telegramconversationapi.Context{
		Context:        ctx,
		UserID:         userID,
		ConversationID: state.ConversationID,
		Data:           state.Data,
	}

	next, err := step.OnMessage(conversationCtx, update)
	if err != nil {
		e.logger.Error(
			"processing conversation step failed",
			slog.String("conversation_id", state.ConversationID),
			slog.String("step_id", state.StepID),
			slog.String("user_id", userID),
			slog.Any("error", err),
		)

		return nil
	}

	if next == "" {
		if err = e.store.Clear(userID); err != nil {
			return fmt.Errorf("clearing conversation state: %w", err)
		}

		return nil
	}

	state.StepID = next
	state.Data = conversationCtx.Data

	err = e.store.Save(state)
	if err != nil {
		return fmt.Errorf("storing conversation state: %w", err)
	}

	nextStep := e.registry.Step(state.ConversationID, next)
	if nextStep == nil {
		return fmt.Errorf(
			"getting step %s for conversation %s: %w",
			next,
			state.ConversationID,
			errs.ErrTelegramConversationStepNotFound,
		)
	}

	err = nextStep.OnEnter(conversationCtx, update)
	if err != nil {
		return fmt.Errorf("entering step %s: %w", next, err)
	}

	return nil
}

// Start initiates a new conversation for the user based on the provided conversation ID
// and the incoming Telegram update.
func (e *Engine) Start(
	ctx context.Context,
	update telego.Update,
	conversationID string,
) error {
	userID := strconv.FormatInt(telegramupdate.SentFrom(update).ID, 10)

	convo := e.registry.Get(conversationID)
	if convo == nil {
		return fmt.Errorf(
			"getting conversation %s: %w",
			conversationID,
			errs.ErrTelegramConversationNotFound,
		)
	}

	entry := convo.Entry()

	state := &telegramconversationapi.State{
		UserID:         userID,
		ConversationID: conversationID,
		StepID:         entry,
		Data:           map[string]any{},
	}

	err := e.store.Save(state)
	if err != nil {
		return fmt.Errorf("storing conversation state: %w", err)
	}

	conversationCtx := &telegramconversationapi.Context{
		Context:        ctx,
		UserID:         userID,
		ConversationID: conversationID,
		Data:           state.Data,
	}

	entryStep := e.registry.Step(conversationID, entry)
	if entryStep == nil {
		return fmt.Errorf(
			"getting step %s for conversation %s: %w",
			entry,
			conversationID,
			errs.ErrTelegramConversationStepNotFound,
		)
	}

	err = entryStep.OnEnter(conversationCtx, update)
	if err != nil {
		return fmt.Errorf("entering step %s: %w", entry, err)
	}

	return nil
}
