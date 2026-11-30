---
id: ADR-0033
title: The bot menu replaces the commands of the plugins
type: adr
status: accepted
created: 2026-11-30
updated: 2026-11-30
decided: 2026-11-30
changes:
  [
    TG-003,
    TG-004,
    TG-008,
    SEC-012,
    SEC-013,
    SPC-003,
    PKG-001,
    GLO-bot-action,
    GLO-bot-menu,
    GLO-start-link,
    GLO-link-code
  ]
supersedes:
superseded_by:
---

# The bot menu replaces the commands of the plugins

## Context

A plugin declares a Telegram command (`TG-003`). The hub prefixes it with the plugin
identifier and registers every command with Telegram one time, at the start (`TG-004`).
The plugins of the two repositories declare eight commands today, with names such as
`/dev_maroid_parking_start`.

- The menu of the chat lists every command of every plugin. It grows with each plugin.
- The menu lists a command that the selected workspace does not enable, or that the
  role of the person does not reach. The use of it refuses (`PLUGACC-FR-038`,
  `PERMS-FR-016`). `PLUGACC-FR-031` asks for a menu for each chat. The owner
  postponed it, because the hub must send a new menu after each selection, each
  enablement, and each change of a role.
- `/help` lists the same commands.
- A person starts a command from a shortcut on the phone with a start link:
  `tg://resolve?domain=<bot>&start=dev_maroid_parking_start`.

`BOTMENU` asks for five commands of the hub, and a menu of buttons that the hub builds
for each request from the acting workspace and the role.

Telegram Bot API 10.2 (2026-07-14) adds ephemeral messages: in a group, a command
and the answer to it are visible to the sender and the bot only. telego v1.14.0, the
version of the hub, carries the fields and the methods.

## Decision

A plugin declares bot actions in place of commands. A bot action has an identifier, a
label, and a permission. It has no command name and no scope. The hub registers five
commands of its own: `/start`, `/menu`, `/workspace`, `/help`, and `/cancel`. The bot
menu lists the plugins of the acting workspace and their bot actions, filtered by the
enablement and the role. A start link starts one bot action with the code
`<plugin identifier in safe form>_<action identifier>`, the same code as the command
of today. In a group, the commands of the hub are ephemeral.

`pluginapi.TelegramCommand`, `TelegramCommandMeta`, and `TelegramCommandPlugin` are
removed. `pluginapi.TelegramAction`, `TelegramActionMeta`, and `TelegramActionPlugin`
replace them. The capability `telegram_commands` becomes `telegram_actions`.

## Rationale

The hub builds the menu for each request, so the menu cannot be stale, and the hub
sends no menu to Telegram after a change. The list of commands stays at five for any
count of plugins. The code of a start link stays the same, so a shortcut of today
keeps working. An ephemeral menu in a group shows the workspace of the person who
asked, and no other member sees or taps it.

## Alternatives

| Alternative                                                        | Why we did not select it                                                                                                         |
| ------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------- |
| A menu of commands for each chat, sent again after each change     | `PLUGACC-NFR-002` needs a send after each selection, enablement, and change of role. The list stays flat and grows with plugins. |
| A keyboard of reply keys for every bot action                      | A key types text into the chat. An open conversation reads it as an answer. The keyboard needs a send after each selection.      |
| A web app inside Telegram                                          | A start of a parking session needs the conversation in the chat. The deck already serves the pages.                              |
| Keep the commands beside the menu                                  | Two entry points need two sets of checks, and the menu of the chat keeps growing.                                                |
| Keep the command name of each plugin as an alias of its bot action | The owner asked for one entry point beside the start link.                                                                       |

## Consequences

- Positive: the menu shows only what the person can run. A plugin adds no command.
- Positive: a group member opens a menu that no other member sees.
- Negative: every plugin of both repositories changes its source and rebuilds
  (`BLD-004`). The contract has no transition period.
- Negative: a person who typed a command of a plugin now opens the menu. A shortcut
  with a start link keeps working.
- Work that follows: the text below enters the guidelines and the glossary. Each
  specification below changes as the table gives.

### The guideline text

`TG-003` becomes:

> A plugin declares a bot action as `pluginapi.TelegramAction`. The interface has
> `Meta` and `Run`. `Meta` gives the identifier, the label, and the permission. A
> label is plain text with no emoji. A plugin declares no Telegram command.

`TG-004` becomes:

> The hub declares every Telegram command, and registers them one time for the
> default scope. In a group, each command of the hub is ephemeral.

`TG-008` step 1 becomes:

> 1. A command goes to the hub.

`TG-008` gains a step after step 1:

> 2. A press on a button of the bot menu goes to the hub.

`SEC-012`: "its Telegram commands are absent from the menu of the chat" becomes "its
bot actions are absent from the bot menu, and a start link of it refuses".

`SEC-013`: "Every route, MCP tool, Telegram command, and widget" becomes "Every route,
MCP tool, bot action, and widget".

`SPC-003`: the row "Telegram command" becomes:

| Surface    | Columns                                       | Governed by         |
| ---------- | --------------------------------------------- | ------------------- |
| Bot action | Identifier, Label, Permission, Runs, Realizes | `TG-003`, `SEC-013` |

`PKG-001`: the row `telegram/command/` becomes `telegram/action/`, "The bot actions. See `TG-003`."

### The glossary

| Term       | Meaning                                                                                                 |
| ---------- | ------------------------------------------------------------------------------------------------------- |
| bot action | One task of a plugin that a person starts on Telegram from the bot menu or with a start link.           |
| bot menu   | The Telegram message of buttons that lists the plugins of the acting workspace and their bot actions.   |
| start link | A Telegram link that opens a private chat with the bot and starts one bot action.                       |
| link code  | The part of a start link that names one bot action. It never changes while the plugin keeps the action. |

### The specifications to change

| Document                        | Change                                                                                                                    |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `plugacc/requirements.md`       | Retire `PLUGACC-FR-031` and `PLUGACC-NFR-002`. `BOTMENU-FR-005` is the successor. `PLUGACC-FR-038` names a bot action.    |
| `plugacc/spec-clients.md`       | The paragraph on the menu of each chat cites `BOTMENU`. Section 8 of `spec.md` drops the postponed row.                   |
| `perms/requirements.md`         | Open question 2: the bot action leaves the bot menu (`BOTMENU-FR-005`). A start link of it refuses under `PERMS-FR-016`.  |
| `pcap/spec.md`, `pcap/api.yaml` | The capability `telegram_actions` with the items `{ id, label, permission, link }` replaces `telegram_commands`.          |
| `pulse/requirements.md`         | `PULSE-FR-003`: the bot actions Pause and Resume replace `/pause` and `/resume`. Pause asks for the date or the duration. |
| `pulse/spec.md`                 | The Telegram table names the bot actions and the conversation `pause`.                                                    |
| `garden/spec-command.md`        | `Care` implements `pluginapi.TelegramAction`.                                                                             |
| `wspace/requirements.md`        | `WSPACE-FR-018` says "bot action" in place of "command".                                                                  |
