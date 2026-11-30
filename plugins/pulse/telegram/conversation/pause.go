package conversation

import (
	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
	"github.com/abgeo/maroid/plugins/pulse/telegram/action"
	"github.com/abgeo/maroid/plugins/pulse/telegram/conversation/step"
)

// Pause asks for the end of a pause in one step.
type Pause struct {
	until *step.Until
}

var _ conversation.Conversation = (*Pause)(nil)

// NewPause creates a Pause.
func NewPause(ender *action.Ender, bot pluginapi.TelegramBot) *Pause {
	return &Pause{until: step.NewUntil(ender, bot)}
}

// ID names the conversation.
func (p *Pause) ID() string {
	return action.PauseConversationID
}

// Entry names the step that asks the question.
func (p *Pause) Entry() string {
	return step.UntilID
}

// Steps answers the one step.
func (p *Pause) Steps() map[string]conversation.Step {
	return map[string]conversation.Step{step.UntilID: p.until}
}
