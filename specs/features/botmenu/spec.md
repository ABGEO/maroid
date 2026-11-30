---
id: BOTMENU
title: The bot menu
type: spec
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [TG, SEC, PLG, ARC, BLD, OWN, PKG, SPC, UI]
requirements: features/botmenu/requirements.md
---

# Specification: The bot menu

## 1. Summary

`pluginapi.TelegramAction` replaces `pluginapi.TelegramCommand`. The hub registers
five commands, builds the bot menu for each request from the acting workspace and the
role, and runs a bot action from a press or a start link after the checks of today's
`command.Wrapper`. In a group, the commands of the hub and the bot menu are ephemeral
messages (Bot API 10.2). `ADR-0033` changes the guidelines.
[`spec-scenarios.md`](spec-scenarios.md) holds the scenarios.

## 2. Coverage

| Requirement       | Where this specification realizes it                                |
| ----------------- | ------------------------------------------------------------------- |
| `BOTMENU-FR-001`  | Section 4.3, `BOTMENU-DD-006`, `BOTMENU-SC-001`                     |
| `BOTMENU-FR-002`  | Section 4.7, `BOTMENU-SC-002`                                       |
| `BOTMENU-FR-003`  | Section 4.7, `BOTMENU-SC-003`                                       |
| `BOTMENU-FR-004`  | Section 4.7, `BOTMENU-SC-004`, `BOTMENU-SC-005`                     |
| `BOTMENU-FR-005`  | Section 4.5, `BOTMENU-SC-006`, `BOTMENU-SC-007`                     |
| `BOTMENU-FR-006`  | Section 4.5, `BOTMENU-SC-006`                                       |
| `BOTMENU-FR-007`  | Section 4.5, `BOTMENU-SC-008`, `BOTMENU-SC-009`                     |
| `BOTMENU-FR-008`  | Section 4.5, `BOTMENU-SC-006`                                       |
| `BOTMENU-FR-009`  | Section 4.5, `BOTMENU-SC-010`                                       |
| `BOTMENU-FR-010`  | `BOTMENU-DD-003`, `BOTMENU-SC-010`                                  |
| `BOTMENU-FR-011`  | Section 4.5, `BOTMENU-SC-011`                                       |
| `BOTMENU-FR-012`  | Section 4.6, `BOTMENU-DD-004`, `BOTMENU-SC-012` to `BOTMENU-SC-014` |
| `BOTMENU-FR-013`  | Section 4.6, `BOTMENU-SC-015`                                       |
| `BOTMENU-FR-014`  | `BOTMENU-DD-005`, `BOTMENU-SC-016`, `BOTMENU-SC-030`                |
| `BOTMENU-FR-016`  | Section 4.6, `BOTMENU-SC-019`, `BOTMENU-SC-020`                     |
| `BOTMENU-FR-017`  | `BOTMENU-DD-002`, `BOTMENU-SC-021`                                  |
| `BOTMENU-FR-018`  | `BOTMENU-DD-008`, `BOTMENU-SC-022`, `BOTMENU-SC-023`                |
| `BOTMENU-FR-019`  | Section 4.9, `BOTMENU-SC-024`                                       |
| `BOTMENU-FR-020`  | Section 4.2, `BOTMENU-SC-025`                                       |
| `BOTMENU-FR-021`  | Section 4.2, `BOTMENU-SC-026`                                       |
| `BOTMENU-FR-022`  | Section 4.2, `BOTMENU-SC-027`                                       |
| `BOTMENU-NFR-001` | `BOTMENU-DD-009`, `BOTMENU-SC-028`                                  |
| `BOTMENU-INV-001` | Section 4.2, `BOTMENU-SC-027`                                       |

## 3. Guideline compliance

| Rule      | Guideline      | How this specification obeys it                                                                              |
| --------- | -------------- | ------------------------------------------------------------------------------------------------------------ |
| `TG-003`  | Telegram       | Section 4.2 gives `TelegramAction`, the text that `ADR-0033` gives the rule.                                 |
| `TG-004`  | Telegram       | Section 4.3. The hub registers five commands for the default scope, ephemeral in a group.                    |
| `TG-005`  | Telegram       | Parking and Pause of Pulse start a conversation from `Run`. Section 4.10.                                    |
| `TG-007`  | Telegram       | A plugin keeps `pluginapi.TelegramBot`. `Run` reads the chat from the update, as a command did.              |
| `TG-008`  | Telegram       | `Routes.Install` keeps the order. The router of the plugin messages passes a press on the bot menu on.       |
| `SEC-012` | Security       | `Menu.plugins` reads the enablements of the acting workspace. `Runner` checks the enablement again.          |
| `SEC-013` | Security       | Each bot action names one permission. The registrar refuses a plugin that names an undeclared one, as today. |
| `OWN-003` | Ownership      | `middleware.ActingWorkspace` stays. A press carries the chat, so it carries the acting workspace.            |
| `PLG-006` | Plugin model   | `TelegramActionPlugin`, `TelegramActionRegistry`, and `TelegramActionRegistrar`. Section 4.1.                |
| `PLG-012` | Plugin model   | The bot menu reads `Metadata.Name`.                                                                          |
| `ARC-008` | Architecture   | `botmenu` names no plugin.                                                                                   |
| `BLD-004` | Build release  | The build plan rebuilds every plugin of both repositories.                                                   |
| `PKG-001` | Package layout | A plugin keeps its bot actions in `telegram/action/`. Step 1 of the build plan changes the row of `PKG-001`. |
| `SPC-003` | Specification  | Section 4.3 uses the surface "Bot action" that `ADR-0033` adds.                                              |
| `UI-005`  | Web UI         | The plugin detail page lists the items of `telegram_actions` with the component of every other capability.   |

## 4. Design

### 4.1 Components

| Path                                                             | Action | Holds                                                                                            |
| ---------------------------------------------------------------- | ------ | ------------------------------------------------------------------------------------------------ |
| `libs/pluginapi/telegram.go`                                     | change | Section 4.2. Removes `TelegramCommand`, `TelegramCommandMeta`, `TelegramCommandPlugin`           |
| `apps/hub/internal/registry/telegram_action.go`                  | create | `TelegramActionRegistry`. Replaces `telegram_command.go`                                         |
| `apps/hub/internal/registry/capability.go`, `capability_item.go` | change | `CapTelegramActions`, `TelegramActionItem{ID, Label, Permission, Code, Link}`, `BotLinks`        |
| `apps/hub/internal/plugin/registrar/telegram_action.go`          | create | `TelegramActionRegistrar`. Replaces `telegram_command.go`                                        |
| `apps/hub/internal/telegram/botmenu/data.go`                     | create | The data of section 4.4                                                                          |
| `apps/hub/internal/telegram/botmenu/menu.go`                     | create | `Menu`: the views of section 4.5                                                                 |
| `apps/hub/internal/telegram/botmenu/press.go`                    | create | `Press`: the handler of the data of section 4.4                                                  |
| `apps/hub/internal/telegram/botmenu/runner.go`                   | create | `Runner`: the checks of `command.Wrapper` and the run. Section 4.6                               |
| `apps/hub/internal/telegram/botmenu/pending.go`                  | create | `Pending`: the start link that waits for a selection. `BOTMENU-DD-008`                           |
| `apps/hub/internal/telegram/reply/reply.go`                      | create | `Send`, `Edit`: an ephemeral message in a group, a plain message elsewhere. `BOTMENU-DD-005`     |
| `apps/hub/internal/telegram/command/command.go`                  | create | `Command`, `Meta{Name, Description, Ephemeral}`: a command of the hub                            |
| `apps/hub/internal/telegram/command/{start,help,unknown}.go`     | change | Section 4.7                                                                                      |
| `apps/hub/internal/telegram/command/menu.go`, `cancel.go`        | create | `/menu`, `/cancel`. Section 4.7. `command.Commands` lists the five commands                      |
| `apps/hub/internal/telegram/command/workspace.go`                | change | Sends and edits through `reply`. `WorkspaceSelect` hands the chat to `Pending` after a selection |
| `apps/hub/internal/telegram/command/wrapper.go`                  | delete | `botmenu.Runner` holds the checks                                                                |
| `apps/hub/internal/telegram/conversation/engine.go`              | change | `Cancel(ctx, telegramUserID string) (bool, error)`                                               |
| `apps/hub/internal/telegram/handler.go`                          | change | `Routes.Install`: the order of `TG-008`. `getMe` at the start. `BOTMENU-DD-011`                  |
| `apps/hub/internal/telegram/middleware/acting_workspace.go`      | change | `Reselect`: the workspace of the chat after a selection in the same update                       |
| `apps/hub/internal/depresolver/telegram.go`, `plugin.go`         | change | The new types                                                                                    |
| `apps/deck/src/lib/api/types.ts`, `lib/plugins/capabilities.ts`  | change | `TelegramAction`, the label "Bot actions", the columns of section 4.9                            |
| `specs/features/pcap/api.yaml`                                   | change | The component `TelegramAction` replaces `TelegramCommand`                                        |
| `plugins/{parking,jasmine,pulse}/telegram/action/`               | create | The bot actions of section 4.10. `telegram/command/` goes                                        |

### 4.2 The contract

```go
// TelegramActionPlugin is a plugin that offers bot actions.
type TelegramActionPlugin interface {
	TelegramActions() ([]TelegramAction, error)
}

// TelegramActionMeta describes one bot action.
type TelegramActionMeta struct {
	ID         string // ^[a-z0-9_]{1,32}$, unique within the plugin
	Label      string // 1 to 32 characters, plain text, no emoji
	Permission string // a permission that the plugin declares
}

// TelegramAction is one task that a person starts from the bot menu or a start link.
type TelegramAction interface {
	Meta() TelegramActionMeta
	// Run receives a message update in the chat and the thread of the request, sent by
	// the person who made it. Its text is empty.
	Run(ctx *th.Context, update telego.Update) error
}
```

`TelegramActionRegistrar` refuses the plugin, and the hub does not load it, when:

| Condition                                                  | Error                                     | Realizes                            |
| ---------------------------------------------------------- | ----------------------------------------- | ----------------------------------- |
| `ID` does not match `^[a-z0-9_]{1,32}$`                    | `errs.ErrTelegramActionInvalid`           | `BOTMENU-FR-020`                    |
| `Label` is empty, or holds more than 32 characters (runes) | `errs.ErrTelegramActionInvalid`           | `BOTMENU-FR-021`                    |
| The link code holds more than 60 characters                | `errs.ErrTelegramActionInvalid`           | `BOTMENU-DD-002`                    |
| The link code is already in `TelegramActionRegistry`       | `errs.ErrTelegramActionAlreadyRegistered` | `BOTMENU-FR-022`, `BOTMENU-INV-001` |
| `Permission` is not a permission of the plugin             | the error of `permissionOf`, as today     | `SEC-013`                           |

The link code is `PluginID.ToSafeName("_") + "_" + ID`. `TelegramActionRegistry` keeps
each bot action under its link code, and the list of each plugin in the order of the
declaration. It answers `ByCode(code)`, `OfPlugin(pluginID)`, and `Plugins()`.

### 4.3 Declarations

**Telegram commands.** The hub declares them. No plugin declares one.

| Command      | Scope   | Ephemeral in a group | Permission | Validates | Handles                                        | Realizes                           |
| ------------ | ------- | -------------------- | ---------- | --------- | ---------------------------------------------- | ---------------------------------- |
| `/start`     | default | no                   | none       | a message | the greeting, or the start link of its payload | `BOTMENU-FR-016`                   |
| `/menu`      | default | yes                  | none       | a message | the bot menu                                   | `BOTMENU-FR-005`, `BOTMENU-FR-013` |
| `/workspace` | default | yes                  | none       | a message | the choice of the workspace, as today          | `WSPACE-FR-015`                    |
| `/help`      | default | yes                  | none       | a message | the help text                                  | `BOTMENU-FR-003`                   |
| `/cancel`    | default | yes                  | none       | a message | the end of the open conversation               | `BOTMENU-FR-004`                   |

**Bot actions.**

| Plugin               | Identifier | Label      | Permission       | Runs                                                 | Realizes         |
| -------------------- | ---------- | ---------- | ---------------- | ---------------------------------------------------- | ---------------- |
| `dev.maroid.parking` | `start`    | Start      | `sessions.write` | The preflight, then the conversation `start_parking` | `BOTMENU-FR-017` |
| `dev.maroid.parking` | `stop`     | Stop       | `sessions.write` | The stop of the active session, as today             | `BOTMENU-FR-017` |
| `dev.maroid.parking` | `status`   | Status     | `sessions.read`  | The active session, as today                         | `BOTMENU-FR-017` |
| `dev.maroid.parking` | `balance`  | Balance    | `sessions.read`  | The balance, as today                                | `BOTMENU-FR-017` |
| `dev.maroid.jasmine` | `care`     | Needs care | `plants.read`    | The care list, as today                              | `BOTMENU-FR-017` |
| `dev.maroid.pulse`   | `pause`    | Pause      | `checkins.use`   | The conversation `pause`. Section 4.10               | `PULSE-FR-003`   |
| `dev.maroid.pulse`   | `resume`   | Resume     | `checkins.use`   | The end of the pause, as today                       | `PULSE-FR-003`   |

Each plugin of the second repository moves its commands the same way: the identifier
is the command name, so the link code stays.

**Telegram conversations.**

| Identifier | Entry step | Steps   | Realizes       |
| ---------- | ---------- | ------- | -------------- |
| `pause`    | `until`    | `until` | `PULSE-FR-003` |

### 4.4 The data of a button

Telegram gives 64 bytes to the data of a button.

| Data                 | Meaning                                  | Maximum bytes |
| -------------------- | ---------------------------------------- | ------------- |
| `m:h`                | Show the list of plugins                 | 3             |
| `m:p:<plugin id>`    | Show the bot actions of the plugin       | 4 + 60        |
| `m:a:<link code>`    | Run the bot action                       | 4 + 60        |
| `m:w`                | Show the workspaces of the person        | 3             |
| `m:w:<workspace id>` | Select the workspace, then show its list | 4 + 36        |

The hub refuses a plugin whose identifier holds more than 60 characters, with
`errs.ErrTelegramActionInvalid`, when the plugin offers bot actions. `Press` answers
data that it cannot read with the notice "This button no longer works.", the text of
`pluginmsg.AnswerButtonGone`.

### 4.5 The views of the bot menu

`Menu` builds a view from the acting workspace, the role, `Enablements.Enabled`, the
`Authorizer`, and `TelegramActionRegistry`. A plugin passes `BOTMENU-FR-005` when the
workspace enables it and the role reaches one or more of its bot actions. Two buttons
make one row. The last row holds one button.

| View             | Text                                                                      | Buttons                                                                      |
| ---------------- | ------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| List of plugins  | `Workspace: <workspace>`                                                  | One for each plugin that passes, by `Metadata.Name`. Then "Switch workspace" |
| No plugin passes | `Workspace: <workspace>\n\nNo plugin here offers an action to your role.` | "Switch workspace"                                                           |
| Bot actions      | `<plugin name> in <workspace>`                                            | One for each bot action that the role reaches, by declaration. Then "Back"   |
| Workspaces       | `Pick the workspace of this chat`                                         | One row for each workspace of `WorkspaceChats.Choices`. Then "Back"          |

The order of the plugin names uses `strings.ToLower` and then the name as given, so
"jasmine" and "Jasmine" keep one order. A press on `m:p:` of a plugin that no longer
passes answers the list of plugins.

### 4.6 The run of a bot action

```mermaid
sequenceDiagram
    participant P as Person
    participant H as Hub
    participant R as botmenu.Runner
    participant A as TelegramAction
    P->>H: Press m:a:dev_maroid_parking_start, or /start dev_maroid_parking_start
    H->>H: ActingUser, ActingWorkspace
    H->>R: Run(code, request update)
    alt no acting workspace
        R->>P: The choice of the workspace. Pending keeps the code
    else the workspace does not enable the plugin
        R->>P: The text of PLUGACC-FR-038
    else the role does not reach the permission
        R->>P: The text of PERMS-FR-016
    else
        R->>A: Run(ctx, request update)
    end
```

`Runner` holds the checks of `command.Wrapper` in the same order and with the same
texts. It answers each refusal through `reply`, so in a group only the person sees it. A press answers the callback query first, with no text. The request update of
a press is a message in the chat and the thread of the bot menu, from the person who
pressed. The request update of `/start` is the message of the person, with an empty
text.

### 4.7 The commands of the hub

| Command or input           | Answer                                                                                                  |
| -------------------------- | ------------------------------------------------------------------------------------------------------- |
| `/start` with no payload   | The greeting below, with `ReplyKeyboardRemove`                                                          |
| `/start <code>`            | `Runner.Run(code)`. An unknown code answers `I do not know this link. Send /menu to see what I can do.` |
| `/menu`                    | The list of plugins, or the choice of the workspace when the chat selected none                         |
| `/help`                    | The help below                                                                                          |
| `/cancel`, a conversation  | `Engine.Cancel`, then `Cancelled.` with `ReplyKeyboardRemove`                                           |
| `/cancel`, no conversation | `Nothing to cancel.`                                                                                    |
| Any other command          | `I do not know this command. Send /menu to see what I can do.`                                          |

The greeting:

```text
Hey, I am Maroid 🤖 I automate the small things for you, so you can get on with your
day.

/menu shows what I can do in this workspace.
/help lists every command.
```

The help:

```text
/menu  Open the menu of this workspace
/workspace  Pick the workspace of this chat
/cancel  End the open conversation
/help  Show this help
/start  Show the greeting
```

### 4.8 The keys under the text field

The bot keeps no key under the text field. A conversation that shows its own keys
ends with `tu.ReplyKeyboardRemove()`, and `/cancel` removes them. The greeting of
`/start` removes a key that an earlier version of the bot left.

### 4.9 The plugin detail page

The capability `telegram_actions` holds `{ id, label, permission, code, link }`.
`link` is `https://t.me/<bot username>?start=<code>`, and is absent when the hub could
not read the bot username. The deck shows the columns Action (`label`), Link, and
Permission. The Link cell holds `link` in `CopyField`, the component of every other
address that a person copies into another system. With no `link`, it holds `code` as
monospace text.

### 4.10 The bot actions of each plugin

Each command of section 4.3 moves from `telegram/command/` to `telegram/action/`.
`Meta` returns `TelegramActionMeta`, and `Handle` becomes `Run` with the same body.
`Validate` goes: no command of today rejects an update.

Pause of Pulse starts the conversation `pause`. The step `until`:

1. `OnEnter` asks `Pause the check-ins until when? Tap a length, or send a date
(2026-12-01) or a duration (3d, 12h).` with the reply keys `1 day`, `3 days`,
   `1 week`, `2 weeks`, and `Cancel`.
2. `OnMessage` reads a key as `1d`, `3d`, `7d`, or `14d`, and any other text with
   `ParseUntil`. A valid end calls `Pauser.Pause`, answers the text of today, and ends
   the conversation. `Cancel` answers `Nothing changed.` and ends it. A wrong text
   answers `Send a date, 2026-12-01, or a duration, 3d or 12h.`, and stays in `until`. Each end answer removes
   the reply keys.

### 4.11 Errors

| Condition                                | Behavior                                      | Message                            |
| ---------------------------------------- | --------------------------------------------- | ---------------------------------- |
| A press on data that `Press` cannot read | Answer the callback query, change nothing     | `This button no longer works.`     |
| `Run` of a bot action returns an error   | Log at `error`, as a command does today       | `Something went wrong. Try again.` |
| Telegram refuses the edit of a bot menu  | Log at `warn`, send the view as a new message | None                               |
| `getMe` fails at the start               | Log at `warn`, start with no bot username     | None                               |

## 5. Design decisions

### `BOTMENU-DD-001`

**Realizes:** `BOTMENU-FR-020`
**Decision:** `Run` receives a `telego.Update` that holds a message in the chat and the thread of the request.
**Rationale:** Every command and every conversation step of today reads `update.Message` for the chat, the thread, and the sender. Each body moves with no change.
**Alternatives:** A request type with the chat and the sender. Every step of every conversation changes, and `conversation.Engine.Start` changes too.

### `BOTMENU-DD-002`

**Realizes:** `BOTMENU-FR-017`, `BOTMENU-INV-001`
**Decision:** The link code is `<plugin id in safe form>_<action id>`, with 60 characters at most.
**Rationale:** It is the command name of today, so a shortcut keeps working. 60 leaves 4 bytes for `m:a:` in the data of a button, and stays under the 64 characters of a start parameter.
**Alternatives:** A short code that the plugin picks. Every shortcut of today breaks.

### `BOTMENU-DD-003`

**Realizes:** `BOTMENU-FR-010`
**Decision:** A press edits the message of the bot menu in place. The data of the button carries the whole state of the view.
**Rationale:** The hub keeps no state for a bot menu. A restart of the hub keeps every bot menu working.
**Alternatives:** A record of each bot menu. It needs a table, and it ends with the record.

### `BOTMENU-DD-004`

**Realizes:** `BOTMENU-FR-012`
**Decision:** The data of a button names no workspace. A press runs in the workspace that the chat selects at the press.
**Rationale:** A workspace identifier with the link code passes 64 bytes. The checks run at the press, so the run is never wider than the role allows.
**Alternatives:** A short token for each bot menu, kept by the hub. It needs state, which `BOTMENU-DD-003` avoids.

### `BOTMENU-DD-005`

**Realizes:** `BOTMENU-FR-014`
**Decision:** In a chat of the type `group` or `supergroup`, `reply.Send` sends with `ephemeral_message_parameters.receiver_user_id` set to the sender, and `reply.Edit` calls `editEphemeralMessageText` when the message carries `ephemeral_message_id`.
**Rationale:** Bot API 10.2 shows such a message to the receiver and the bot only. telego v1.14.0 carries both. An ephemeral message carries an inline keyboard alone: a reply keyboard belongs to every member of the chat.
**Alternatives:** The bot menu in a private chat with the person. The person leaves the group to use it.

### `BOTMENU-DD-006`

**Realizes:** `BOTMENU-FR-001`, `BOTMENU-FR-014`
**Decision:** The hub calls `setMyCommands` one time for the default scope, with `is_ephemeral` on `/menu`, `/workspace`, `/help`, and `/cancel`.
**Rationale:** The list does not depend on the chat, the workspace, or the role, so one call at the start holds for every chat.
**Alternatives:** A list for each chat. `ADR-0033` rejects it.

### `BOTMENU-DD-008`

**Realizes:** `BOTMENU-FR-018`
**Decision:** `Pending` keeps one link code for each pair of Telegram user and chat, in memory, for 10 minutes. `WorkspaceSelect` takes it after a selection and calls `Runner.Run`.
**Rationale:** The data of a workspace button has no room for a link code. A restart loses the code, and the person opens the link again, as `TG-006` accepts for a conversation.
**Alternatives:** A column of `public.telegram_chats`. It needs a migration for a value that lives 10 minutes.

### `BOTMENU-DD-009`

**Realizes:** `BOTMENU-NFR-001`
**Decision:** A view reads the database at most two times: the workspace and `Enablements.Enabled`. The role check and the registry stay in memory.
**Rationale:** The count of plugins does not change the count of reads.

### `BOTMENU-DD-011`

**Realizes:** `BOTMENU-FR-019`
**Decision:** The hub calls `getMe` one time when it starts to serve, and stores the bot username. The report of `telegram_actions` builds each link from it when the deck reads it.
**Rationale:** The deck needs no second request, and the configuration needs no second copy of the name. A command of the command line loads the plugins and makes no call to Telegram.
**Alternatives:** A key `telegram.username` in the configuration. Two values can disagree.

## 6. Scenarios

[`spec-scenarios.md`](spec-scenarios.md) holds `BOTMENU-SC-001` to `BOTMENU-SC-030`.

## 7. Build plan

| #   | Step                                                                                                      | Realizes                                                                   | Done |
| --- | --------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- | ---- |
| 1   | Accept `ADR-0033`: `TG-003`, `TG-004`, `TG-008`, `SEC-012`, `SEC-013`, `SPC-003`, `PKG-001`, the glossary | `ADR-0033`                                                                 | [x]  |
| 2   | Change the specifications of the table of `ADR-0033`                                                      | `ADR-0033`                                                                 | [x]  |
| 3   | `pluginapi`: the contract. Write `BOTMENU-SC-025` to `BOTMENU-SC-027` first                               | `BOTMENU-FR-020` to `BOTMENU-FR-022`                                       | [x]  |
| 4   | The registry, the registrar, the capability, `getMe`                                                      | `BOTMENU-FR-019` to `BOTMENU-FR-022`                                       | [x]  |
| 5   | `reply`, `Menu`, `Press`, `Runner`. Write `BOTMENU-SC-006` to `BOTMENU-SC-015` and `BOTMENU-SC-028` first | `BOTMENU-FR-005` to `BOTMENU-FR-014`, `BOTMENU-NFR-001`                    | [x]  |
| 6   | The commands of the hub, `Pending`, `Engine.Cancel`. Delete `command.Wrapper`                             | `BOTMENU-FR-001` to `BOTMENU-FR-004`, `BOTMENU-FR-016` to `BOTMENU-FR-018` | [x]  |
| 7   | Parking, Jasmine, and Pulse move to `telegram/action/`. Pulse gains the conversation `pause`              | `BOTMENU-FR-017`, `PULSE-FR-003`                                           | [x]  |
| 8   | The deck: the columns of `telegram_actions`. `pcap/api.yaml`                                              | `BOTMENU-FR-019`                                                           | [x]  |
| 9   | Lint and build the hub, the deck, and every plugin of both repositories (`BLD-004`)                       | `BLD-004`                                                                  | [ ]  |
| 10  | The manual scenarios on Telegram                                                                          | `BOTMENU-SC-016`, `BOTMENU-SC-021`, `BOTMENU-SC-030`                       | [ ]  |

## 8. Out of scope for this specification

Nothing. The requirements list what this feature does not do.

## Retired identifiers

| ID               | Retired    | Reason                                                            |
| ---------------- | ---------- | ----------------------------------------------------------------- |
| `BOTMENU-DD-007` | 2026-11-30 | `BOTMENU-FR-015` is retired. A plugin removes its keys as before. |
| `BOTMENU-DD-010` | 2026-11-30 | `BOTMENU-FR-015` is retired. No menu key reaches the hub.         |
