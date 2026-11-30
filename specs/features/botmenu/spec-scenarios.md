---
id: BOTMENU
title: The bot menu, the scenarios
type: spec
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [TG, SEC, TST]
requirements: features/botmenu/requirements.md
---

# Specification: The bot menu, the scenarios

The fixture: the workspaces Home and Work. Nina is an editor of Home and a manager of
Work. Gio is a viewer of Home. Home enables Jasmine, Pulse, and Tbilisi Parking. Work
enables Jasmine. A fake Telegram API records each call (`telegramtest`).

## The commands of the hub

### `BOTMENU-SC-001`

**Verifies:** `BOTMENU-FR-001`
**Layer:** integration

**Given** the hub loads Parking, Jasmine, and Pulse with `telegram.setup` true.
**When** the handler starts.
**Then** the hub calls `setMyCommands` one time, for the default scope, with `start`, `menu`, `workspace`, `help`, and `cancel`. `is_ephemeral` is true on each but `start`.

### `BOTMENU-SC-002`

**Verifies:** `BOTMENU-FR-002`
**Layer:** integration

**Given** Nina in a private chat that selected Home.
**When** Nina sends `/dev_maroid_parking_start`.
**Then** the bot sends `I do not know this command. Send /menu to see what I can do.` Parking receives no call.

### `BOTMENU-SC-003`

**Verifies:** `BOTMENU-FR-003`
**Layer:** unit

**Given** the registry holds seven bot actions.
**When** Nina sends `/help`.
**Then** the text names the five commands, and holds no label and no link code of a bot action.

### `BOTMENU-SC-004`

**Verifies:** `BOTMENU-FR-004`
**Layer:** integration

**Given** Nina holds the conversation `start_parking` at the step `ask_location`.
**When** Nina sends `/cancel`, then sends a location.
**Then** the bot sends `Cancelled.`, and removes the keys of the step. The location reaches no step.

### `BOTMENU-SC-005`

**Verifies:** `BOTMENU-FR-004`
**Layer:** integration

**Given** Nina holds no conversation.
**When** Nina sends `/cancel`.
**Then** the bot sends `Nothing to cancel.`

## The bot menu

### `BOTMENU-SC-006`

**Verifies:** `BOTMENU-FR-005`, `BOTMENU-FR-006`, `BOTMENU-FR-008`
**Layer:** unit

**Given** Nina in a chat that selected Home.
**When** Nina sends `/menu`.
**Then** the text is `Workspace: Home`. The buttons are Jasmine and Pulse in row 1, Tbilisi Parking in row 2, and Switch workspace in row 3.

### `BOTMENU-SC-007`

**Verifies:** `BOTMENU-FR-005`
**Layer:** unit

**Given** a manager disables Jasmine in Home after the scenario `BOTMENU-SC-006`.
**When** Nina sends `/menu`.
**Then** the buttons are Pulse and Tbilisi Parking, then Switch workspace.

### `BOTMENU-SC-008`

**Verifies:** `BOTMENU-FR-007`
**Layer:** unit

**Given** the bot menu of Nina in Home.
**When** Nina presses `m:p:dev.maroid.parking`.
**Then** the text is `Tbilisi Parking in Home`. The buttons are Start and Stop, then Status and Balance, then Back. Back carries `m:h`.

### `BOTMENU-SC-009`

**Verifies:** `BOTMENU-FR-007`
**Layer:** unit

**Given** the bot menu of Gio, a viewer of Home.
**When** Gio presses `m:p:dev.maroid.parking`, then `m:p:dev.maroid.jasmine`.
**Then** the first view holds Status and Balance, then Back. The second holds Needs care, then Back. No bot action runs.

### `BOTMENU-SC-010`

**Verifies:** `BOTMENU-FR-009`, `BOTMENU-FR-010`
**Layer:** integration

**Given** the bot menu of Nina in Home, in a private chat.
**When** Nina presses `m:w`, then `m:w:<id of Work>`.
**Then** the hub calls `editMessageText` two times on the same message, and `sendMessage` zero times. The chat selects Work. The last text is `Workspace: Work`, with Jasmine, then Switch workspace.

### `BOTMENU-SC-011`

**Verifies:** `BOTMENU-FR-011`
**Layer:** unit

**Given** a workspace that enables no plugin with a bot action.
**When** its manager sends `/menu`.
**Then** the text ends with `No plugin here offers an action to your role.` The one button is Switch workspace.

## The run of a bot action

### `BOTMENU-SC-012`

**Verifies:** `BOTMENU-FR-012`
**Layer:** integration

**Given** the view of the bot actions of Tbilisi Parking, sent to Nina in a private chat, in the thread 0.
**When** Nina presses `m:a:dev_maroid_parking_start`.
**Then** the hub answers the callback query with no text. `Run` receives a message whose chat is the chat of the menu, whose sender is Nina, and whose text is empty, with Home as the acting workspace.

### `BOTMENU-SC-013`

**Verifies:** `BOTMENU-FR-012`
**Layer:** integration

**Given** the view of the scenario `BOTMENU-SC-012`, and a manager disables Tbilisi Parking in Home.
**When** Nina presses `m:a:dev_maroid_parking_start`.
**Then** the bot sends the text of `PLUGACC-FR-038`. `Run` receives no call.

### `BOTMENU-SC-014`

**Verifies:** `BOTMENU-FR-012`
**Layer:** integration

**Given** the view of the scenario `BOTMENU-SC-012`, and a manager makes Nina a viewer of Home.
**When** Nina presses `m:a:dev_maroid_parking_start`.
**Then** the bot sends ``This needs the role `editor` (`dev.maroid.parking:sessions.write`)``, the text of `PERMS-FR-016`. `Run` receives no call.

### `BOTMENU-SC-015`

**Verifies:** `BOTMENU-FR-013`
**Layer:** integration

**Given** Nina in a new private chat that selected no workspace.
**When** Nina sends `/menu`, then presses Home.
**Then** the bot first sends the choice of the workspace with Home and Work. After the press, the chat selects Home, and the bot sends the list of plugins of Home.

### `BOTMENU-SC-016`

**Verifies:** `BOTMENU-FR-014`
**Layer:** manual

**Given** Ana and Beka in a group with threads, and the bot is a member.
**When** Ana sends `/menu` in a thread, presses Jasmine, then Needs care.
**Then** Beka sees neither the command, nor the menu, nor its change. The care list shows in the thread for both.

## Start links

### `BOTMENU-SC-019`

**Verifies:** `BOTMENU-FR-016`
**Layer:** integration

**Given** Nina in a private chat that selected Home.
**When** Nina sends `/start dev_maroid_jasmine_care`.
**Then** `Run` of Care receives one call, with Home as the acting workspace.

### `BOTMENU-SC-020`

**Verifies:** `BOTMENU-FR-016`
**Layer:** integration

**Given** Nina in a private chat that selected Home.
**When** Nina sends `/start dev_maroid_nothing`.
**Then** the bot sends `I do not know this link. Send /menu to see what I can do.` No bot action runs.

### `BOTMENU-SC-021`

**Verifies:** `BOTMENU-FR-017`
**Layer:** manual

**Given** the shortcut of the owner opens `tg://resolve?domain=<bot>&start=dev_maroid_parking_start`.
**When** the owner runs the shortcut.
**Then** the parking conversation starts, as before this feature.

### `BOTMENU-SC-022`

**Verifies:** `BOTMENU-FR-018`
**Layer:** integration

**Given** Nina in a new private chat that selected no workspace.
**When** Nina sends `/start dev_maroid_jasmine_care`, then presses Home 2 minutes later.
**Then** the bot sends the choice of the workspace. After the press, the chat selects Home, and `Run` of Care receives one call.

### `BOTMENU-SC-023`

**Verifies:** `BOTMENU-FR-018`
**Layer:** unit

**Given** the start of the scenario `BOTMENU-SC-022`.
**When** Nina presses Home 11 minutes after the link.
**Then** the chat selects Home. `Run` of Care receives no call.

## The declaration and the page

### `BOTMENU-SC-024`

**Verifies:** `BOTMENU-FR-019`
**Layer:** integration

**Given** the bot username `MaroidBot`.
**When** a client reads the capabilities of `dev.maroid.jasmine`.
**Then** `telegram_actions` holds `{ id: "care", label: "Needs care", permission: "dev.maroid.jasmine:plants.read", code: "dev_maroid_jasmine_care", link: "https://t.me/MaroidBot?start=dev_maroid_jasmine_care" }`.

### `BOTMENU-SC-025`

**Verifies:** `BOTMENU-FR-020`
**Layer:** unit

**Given** a plugin declares a bot action with the identifier `Start-Now`.
**When** the registrar registers the plugin.
**Then** it returns `errs.ErrTelegramActionInvalid`, and the registry holds no bot action of the plugin.

### `BOTMENU-SC-026`

**Verifies:** `BOTMENU-FR-021`
**Layer:** unit

**Given** three plugins declare the labels `""`, 33 characters, and 32 characters.
**When** the registrar registers each.
**Then** it refuses the first two with `errs.ErrTelegramActionInvalid`, and registers the third.

### `BOTMENU-SC-027`

**Verifies:** `BOTMENU-FR-022`, `BOTMENU-INV-001`
**Layer:** unit

**Given** the plugin `dev.maroid.a-b` registered the bot action `c`.
**When** the plugin `dev.maroid.a` registers the bot action `b_c`.
**Then** the registrar returns `errs.ErrTelegramActionAlreadyRegistered`. `ByCode("dev_maroid_a_b_c")` answers the action of `dev.maroid.a-b`.

## Non-functional

### `BOTMENU-SC-028`

**Verifies:** `BOTMENU-NFR-001`
**Layer:** integration

**Given** 20 plugins of 5 bot actions each, all enabled in Home, and the database of the test containers.
**When** Nina presses `m:h` 20 times, and the test keeps the slowest press.
**Then** the slowest press takes less than 300 milliseconds, from the receipt of the update to the call to the fake Telegram API.

## Pulse

### `BOTMENU-SC-029`

**Verifies:** `PULSE-FR-003`
**Layer:** integration

**Given** Nina in a private chat that selected Home, at 10:00.
**When** Nina presses Pause, then sends `yesterday`, then presses `3 days`.
**Then** the bot answers the help of the pause after `yesterday`, and stays at `until`. After `3 days`, pulse is paused until 10:00 three days later, and the answer removes the keys of the step.

## Groups

### `BOTMENU-SC-030`

**Verifies:** `BOTMENU-FR-014`
**Layer:** manual

**Given** Ana and Beka in a group, and the chat selected Home for Ana and Work for Beka.
**When** Ana sends `/workspace`, and Beka sends `/menu`.
**Then** Ana alone sees the choice of the workspace. Beka alone sees the menu of Work.

## Retired identifiers

| ID               | Retired    | Reason                                             |
| ---------------- | ---------- | -------------------------------------------------- |
| `BOTMENU-SC-017` | 2026-11-30 | `BOTMENU-FR-015` is retired. The bot keeps no key. |
| `BOTMENU-SC-018` | 2026-11-30 | `BOTMENU-FR-015` is retired. The bot keeps no key. |
