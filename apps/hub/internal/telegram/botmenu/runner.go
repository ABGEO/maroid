package botmenu

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	"github.com/abgeo/maroid/apps/hub/internal/authz"
	"github.com/abgeo/maroid/apps/hub/internal/model"
	"github.com/abgeo/maroid/apps/hub/internal/registry"
	"github.com/abgeo/maroid/apps/hub/internal/workspace"
	"github.com/abgeo/maroid/libs/pluginapi"
)

const (
	noWorkspaceText = "Pick a workspace first"
	// disabledText names the plugin, the workspace that does not enable it, and the
	// role that enables it.
	disabledText = "The plugin `%s` is not enabled in the workspace `%s`. A manager can enable it"
	failedText   = "Something went wrong. Try again."
)

// Prompter asks the person to pick the workspace of the chat.
type Prompter interface {
	Prompt(ctx *th.Context, update telego.Update, text string) error
}

// Replier answers an update with one plain text.
type Replier interface {
	Reply(ctx *th.Context, update telego.Update, text string) error
}

// ActingWorkspaceReader reads the acting workspace of the context.
type ActingWorkspaceReader interface {
	Get(ctx context.Context) (*model.Workspace, error)
}

// Checks holds what a bot action passes before it runs: an acting workspace, the
// enablement of its plugin in it, and its permission. Pending keeps the link code
// while the person picks a workspace.
type Checks struct {
	Logger      *slog.Logger
	Prompter    Prompter
	Replier     Replier
	Workspaces  ActingWorkspaceReader
	Enablements workspace.EnablementChecker
	Authorizer  authz.Authorizer
	Pending     *Pending
}

// Runner runs a bot action after the checks of its workspace, its plugin, and its
// permission.
type Runner struct {
	actions *registry.TelegramActionRegistry
	checks  Checks
}

// NewRunner creates a Runner.
func NewRunner(actions *registry.TelegramActionRegistry, checks Checks) *Runner {
	return &Runner{actions: actions, checks: checks}
}

// Run runs the bot action of the link code for the request. It reports false, and
// runs nothing, for a code that names no bot action.
func (r *Runner) Run(ctx *th.Context, request telego.Update, code string) (bool, error) {
	action, found := r.actions.ByCode(code)
	if !found {
		return false, nil
	}

	return true, r.run(ctx, request, action)
}

// Knows reports whether the link code names a bot action.
func (r *Runner) Knows(code string) bool {
	_, found := r.actions.ByCode(code)

	return found
}

// RunPending runs the bot action of the start link that waits for the selection of a
// workspace in the chat of the request. It reports false when none waits.
func (r *Runner) RunPending(ctx *th.Context, request telego.Update) (bool, error) {
	if r.checks.Pending == nil || request.Message == nil || request.Message.From == nil {
		return false, nil
	}

	code, found := r.checks.Pending.Take(request.Message.From.ID, request.Message.Chat.ID)
	if !found {
		return false, nil
	}

	return r.Run(ctx, request, code)
}

// run answers an update with no acting workspace with the choice of one. A workspace
// that does not enable the plugin answers so before the permission, so the answer
// names no permission. A role that does not hold the permission answers which role
// does. None of them runs the bot action.
func (r *Runner) run(ctx *th.Context, request telego.Update, action registry.TelegramAction) error {
	workspaceID := pluginapi.ActingWorkspaceFromContext(ctx)
	if workspaceID == "" {
		r.keepPending(request, action.Code)

		if err := r.checks.Prompter.Prompt(ctx, request, noWorkspaceText); err != nil {
			return fmt.Errorf("asking for the workspace of the chat: %w", err)
		}

		return nil
	}

	enabled, err := r.checks.Enablements.IsEnabled(ctx, workspaceID, action.PluginID.String())
	if err != nil {
		return fmt.Errorf("checking the enablement of the plugin: %w", err)
	}

	if !enabled {
		return r.refuseDisabled(ctx, request, action, workspaceID)
	}

	allowed, lowest, err := r.checks.Authorizer.Allowed(
		workspace.RoleFromContext(ctx),
		action.Permission,
	)
	if err != nil {
		return fmt.Errorf("checking the permission of the bot action: %w", err)
	}

	if !allowed {
		return r.answer(ctx, request, authz.Refusal(action.Permission, lowest))
	}

	if err = action.Action.Run(ctx, request); err != nil {
		r.checks.Logger.ErrorContext(
			ctx,
			"a bot action failed",
			slog.String("plugin", action.PluginID.String()),
			slog.String("action", action.Code),
			slog.Any("error", err),
		)

		return r.answer(ctx, request, failedText)
	}

	return nil
}

func (r *Runner) keepPending(request telego.Update, code string) {
	if r.checks.Pending == nil || request.Message == nil || request.Message.From == nil {
		return
	}

	r.checks.Pending.Put(request.Message.From.ID, request.Message.Chat.ID, code)
}

func (r *Runner) refuseDisabled(
	ctx *th.Context,
	request telego.Update,
	action registry.TelegramAction,
	workspaceID string,
) error {
	acting, err := r.checks.Workspaces.Get(ctx)
	if err != nil {
		return fmt.Errorf("reading the acting workspace: %w", err)
	}

	r.checks.Logger.InfoContext(
		ctx,
		"refused a bot action of a plugin that the workspace does not enable",
		slog.String("plugin", action.PluginID.String()),
		slog.String("workspace", workspaceID),
	)

	return r.answer(ctx, request, fmt.Sprintf(disabledText, action.PluginName, acting.Name))
}

func (r *Runner) answer(ctx *th.Context, request telego.Update, text string) error {
	if err := r.checks.Replier.Reply(ctx, request, text); err != nil {
		return fmt.Errorf("answering the request of a bot action: %w", err)
	}

	return nil
}
