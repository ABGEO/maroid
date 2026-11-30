package action

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	"github.com/abgeo/maroid/libs/pluginapi"
	"github.com/abgeo/maroid/libs/pluginapi/telegram/conversation"
	"github.com/abgeo/maroid/plugins/pulse/errs"
	"github.com/abgeo/maroid/plugins/pulse/model"
	"github.com/abgeo/maroid/plugins/pulse/permission"
)

const (
	// PauseHelp answers an end of a pause that ParseUntil cannot read.
	PauseHelp  = "Send a date, 2026-12-01, or a duration, 3d or 12h."
	pausedText = "Check-ins paused until %s."

	// PauseConversationID names the conversation that asks for the end of a pause.
	PauseConversationID = "pause"

	day        = 24 * time.Hour
	daysMax    = 366
	hoursMax   = daysMax * 24
	pauseLimit = daysMax * day
)

var durationPattern = regexp.MustCompile(`^([0-9]{1,4})([dh])$`)

// Pause is the bot action that asks for the end of a pause.
type Pause struct {
	conversations conversation.Engine
}

var _ pluginapi.TelegramAction = (*Pause)(nil)

// NewPause creates a Pause.
func NewPause(conversations conversation.Engine) *Pause {
	return &Pause{conversations: conversations}
}

// Meta names the bot action.
func (p *Pause) Meta() pluginapi.TelegramActionMeta {
	return pluginapi.TelegramActionMeta{
		ID:         "pause",
		Label:      "Pause",
		Permission: permission.CheckinsUse,
	}
}

// Run starts the conversation that asks for the end of the pause.
func (p *Pause) Run(ctx *th.Context, update telego.Update) error {
	if err := p.conversations.Start(ctx, update, PauseConversationID); err != nil {
		return fmt.Errorf("starting the conversation of a pause: %w", err)
	}

	return nil
}

// Ender sets the pause that an answer to the question of a pause names.
type Ender struct {
	pauser Pauser
	now    func() time.Time
}

// NewEnder creates an Ender.
func NewEnder(pauser Pauser, now func() time.Time) *Ender {
	return &Ender{pauser: pauser, now: now}
}

// Reply sets the pause that the answer names, and answers the text for the person. It
// reports false, and changes nothing, for an answer that ParseUntil cannot read. A
// pulse that is off ends the question too.
func (e *Ender) Reply(ctx context.Context, text string) (string, bool, error) {
	zone := pluginapi.ActingTimeZone(ctx)

	until, err := ParseUntil(strings.TrimSpace(text), e.now(), zone)
	if err != nil {
		return PauseHelp, false, nil //nolint:nilerr // an answer it cannot read is an answer, not a failure.
	}

	if err = e.pauser.Pause(ctx, until); err != nil {
		answer, offErr := offOr(err)

		return answer, true, offErr
	}

	return fmt.Sprintf(pausedText, until.In(zone).Format(model.PauseLayout)), true, nil
}

// ParseUntil reads the end of a pause: YYYY-MM-DD, the start of that day in the zone,
// or a duration of 1 to 366 days, <n>d, or of 1 to 8784 hours, <n>h. The end lies
// in the future and at most 366 days ahead.
func ParseUntil(argument string, now time.Time, zone *time.Location) (time.Time, error) {
	until, err := readUntil(argument, now, zone)
	if err != nil {
		return time.Time{}, err
	}

	if !until.After(now) || until.After(now.Add(pauseLimit)) {
		return time.Time{}, fmt.Errorf(
			"%w: %s lies outside the next 366 days",
			errs.ErrPauseArgument,
			argument,
		)
	}

	return until, nil
}

func readUntil(argument string, now time.Time, zone *time.Location) (time.Time, error) {
	if date, err := time.ParseInLocation(time.DateOnly, argument, zone); err == nil {
		return date, nil
	}

	parts := durationPattern.FindStringSubmatch(argument)
	if parts == nil {
		return time.Time{}, fmt.Errorf("%w: %q", errs.ErrPauseArgument, argument)
	}

	count, err := strconv.Atoi(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", errs.ErrPauseArgument, argument)
	}

	unit, most := day, daysMax
	if parts[2] == "h" {
		unit, most = time.Hour, hoursMax
	}

	if count < 1 || count > most {
		return time.Time{}, fmt.Errorf("%w: %q", errs.ErrPauseArgument, argument)
	}

	return now.Add(time.Duration(count) * unit), nil
}
