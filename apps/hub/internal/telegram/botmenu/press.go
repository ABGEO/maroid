package botmenu

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/abgeo/maroid/apps/hub/internal/domain/errs"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	telegrammiddleware "github.com/abgeo/maroid/apps/hub/internal/telegram/middleware"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/pluginmsg"
	"github.com/abgeo/maroid/apps/hub/internal/telegram/reply"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const notYoursText = "That workspace is no longer yours"

// ChatSelector stores and reads the workspace of a chat of the acting user.
type ChatSelector interface {
	Acting(ctx context.Context, chatID int64) (string, pluginapi.Role, error)
	Select(ctx context.Context, chatID int64, workspaceID string) (*model.Workspace, error)
}

// Press handles a press on a button of the bot menu.
type Press struct {
	logger *slog.Logger
	menu   *Menu
	runner *Runner
	chats  ChatSelector
}

// NewPress creates a Press.
func NewPress(logger *slog.Logger, menu *Menu, runner *Runner, chats ChatSelector) *Press {
	return &Press{logger: logger, menu: menu, runner: runner, chats: chats}
}

// Handle answers the press, then changes the bot menu in place or runs a bot action.
func (p *Press) Handle(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	if query == nil {
		return nil
	}

	kind, argument := parseData(query.Data)
	if kind == pressUnknown || (kind == pressAction && !p.runner.Knows(argument)) {
		return answer(ctx, query.ID, pluginmsg.AnswerButtonGone)
	}

	request, readable := reply.Request(query)
	if !readable {
		return answer(ctx, query.ID, pluginmsg.AnswerButtonGone)
	}

	if kind == pressWorkspace {
		return p.selectWorkspace(ctx, update, request, argument)
	}

	if err := answer(ctx, query.ID, ""); err != nil {
		return err
	}

	return p.follow(ctx, query, request, kind, argument)
}

func (p *Press) follow(
	ctx *th.Context,
	query *telego.CallbackQuery,
	request telego.Update,
	kind pressKind,
	argument string,
) error {
	view := func() (View, error) { return p.menu.Home(ctx) }

	switch kind {
	case pressAction:
		_, err := p.runner.Run(ctx, request, argument)

		return err
	case pressPlugin:
		view = func() (View, error) { return p.menu.Plugin(ctx, argument) }
	case pressWorkspaces:
		view = func() (View, error) { return p.menu.Workspaces(ctx) }
	case pressHome, pressWorkspace, pressUnknown:
	}

	return p.show(ctx, query, request, view)
}

// selectWorkspace reads data that a client can forge, so an identifier that is not a
// UUID answers as a workspace of no membership.
func (p *Press) selectWorkspace(
	ctx *th.Context,
	update telego.Update,
	request telego.Update,
	workspaceID string,
) error {
	query := update.CallbackQuery

	if uuid.Validate(workspaceID) != nil {
		return answer(ctx, query.ID, notYoursText)
	}

	_, err := p.chats.Select(ctx, request.Message.Chat.ID, workspaceID)
	if errors.Is(err, errs.ErrMemberNotFound) {
		return answer(ctx, query.ID, notYoursText)
	}

	if err != nil {
		return fmt.Errorf("picking the workspace: %w", err)
	}

	if err = answer(ctx, query.ID, ""); err != nil {
		return err
	}

	selected := telegrammiddleware.Reselect(ctx, p.logger, p.chats, update)

	return p.show(selected, query, request, func() (View, error) { return p.menu.Home(selected) })
}

// show edits the bot menu in place. A refused edit sends the view as a new message,
// so the person still sees it.
func (p *Press) show(
	ctx *th.Context,
	query *telego.CallbackQuery,
	request telego.Update,
	build func() (View, error),
) error {
	view, err := build()
	if err != nil {
		return err
	}

	err = reply.Edit(ctx, query, view.Text, view.Keyboard)
	if err == nil {
		return nil
	}

	p.logger.WarnContext(ctx, "editing the bot menu, sending it again", slog.Any("error", err))

	//nolint:wrapcheck // reply names the step that failed.
	return reply.Send(ctx, request, view.Text, view.Keyboard)
}

func answer(ctx *th.Context, queryID string, text string) error {
	params := tu.CallbackQuery(queryID)
	if text != "" {
		params = params.WithText(text)
	}

	if err := ctx.Bot().AnswerCallbackQuery(ctx, params); err != nil {
		return fmt.Errorf("answering the press: %w", err)
	}

	return nil
}
