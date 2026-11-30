---
id: BOTMENU
title: The bot menu
type: requirements
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [TG, SEC, PLG, ARC, BLD, OWN]
---

# Requirements: The bot menu

## 1. Problem

Each plugin adds its own commands to the bot. The menu of the chat lists every command
of every plugin, with names such as `/dev_maroid_parking_start`:

- A person reads the whole list to find one command, and the list grows with each plugin.
- The list shows a command that the selected workspace does not enable, or that the
  role of the person does not reach. The bot refuses it only after the person sends it.
- `/help` repeats the same list.
- A person who starts a conversation by mistake cannot end it.

A person also starts a command from a shortcut on the phone, with a start link. That
shortcut must keep working.

## 2. Users

| Person                   | Needs                                                                              |
| ------------------------ | ---------------------------------------------------------------------------------- |
| A member of a workspace  | To find a task of a plugin in a short list that holds only what they can run.      |
| A member in a group      | To open the list without the other members seeing it.                              |
| A person with a shortcut | To start one task in one tap from outside Telegram.                                |
| The author of a plugin   | To offer a task on Telegram with no command name and no rule of its own on access. |

## 3. Out of scope

- An input inside a start link. A bot action that needs an input asks for it.
- A start link that names a workspace.
- A favourite bot action, a pinned bot action, or an order that a person picks.
- An emoji or an image on a button of the bot menu.
- A typed command that runs a bot action.
- A key that the bot keeps under the text field.
- A web app inside Telegram.
- The plugin messages, their presses, and their replies. `TGMSG` keeps them.

## 4. Definitions

| Term       | Meaning                                                                                                 |
| ---------- | ------------------------------------------------------------------------------------------------------- |
| bot action | One task of a plugin that a person starts on Telegram from the bot menu or with a start link.           |
| bot menu   | The Telegram message of buttons that lists the plugins of the acting workspace and their bot actions.   |
| start link | A Telegram link that opens a private chat with the bot and starts one bot action.                       |
| link code  | The part of a start link that names one bot action. It never changes while the plugin keeps the action. |

## 5. Functional requirements

### The commands of the bot

### `BOTMENU-FR-001`

The bot must offer five commands and no other: `/start`, `/menu`, `/workspace`, `/help`, and `/cancel`.

**Why:** The list of commands stays the same for any count of plugins.

### `BOTMENU-FR-002`

The bot must run no bot action from a typed command. It must answer a command that it does not offer with one message that names `/menu`.

**Examples:**

- Normal case: a person sends `/dev_maroid_parking_start`. The bot names `/menu`, and starts no parking session.
- Limit case: a person sends `/start dev_maroid_parking_start`. `BOTMENU-FR-016` applies.

### `BOTMENU-FR-003`

`/help` must name the five commands, and must name no bot action.

**Why:** The bot menu holds the list of the bot actions. A second list grows with each plugin.

### `BOTMENU-FR-004`

`/cancel` must end the open conversation of the person. With no open conversation, the bot must answer that nothing is open.

**Examples:**

- Normal case: Nina starts a parking session and sends `/cancel` at the question about the place. The conversation ends, and the next message of Nina starts nothing.
- Limit case: Nina has no open conversation. The bot answers "Nothing to cancel."

### The bot menu

### `BOTMENU-FR-005`

The bot menu must list each plugin that the acting workspace enables and that holds one or more bot actions that the role of the person reaches.

**Why:** The menu offers nothing that the bot refuses.

**Examples:**

- Normal case: Pulse, Jasmine, and Tbilisi Parking are on in Home. Nina is an editor. The menu lists the three.
- Limit case: Tbilisi Parking offers Start and Stop to an editor, and Status and Balance to a viewer. Gio is a viewer. The menu lists Tbilisi Parking.
- Unwanted case: a manager turns Jasmine off. The next menu omits Jasmine.

### `BOTMENU-FR-006`

The bot menu must name each plugin with its plugin name, in alphabetical order.

**Example:** Jasmine, Pulse, Tbilisi Parking.

### `BOTMENU-FR-007`

A tap on a plugin must show the bot actions of the plugin that the role reaches, in the order that the plugin declares them, and a way back to the list of plugins.

**Examples:**

- Normal case: Nina taps Tbilisi Parking. The menu shows Start, Stop, Status, and Balance, then Back.
- Limit case: Nina taps Jasmine, which offers one bot action. The menu shows that bot action and Back, and runs nothing.
- Limit case: Gio, a viewer, taps Tbilisi Parking. The menu shows Status and Balance, then Back.

### `BOTMENU-FR-008`

The bot menu must name the acting workspace.

### `BOTMENU-FR-009`

The bot menu must offer a change of the selected workspace, and must show the bot menu of the new workspace after the selection.

**Example:** Nina taps Switch, then Work. The menu names Work and lists the plugins of Work.

### `BOTMENU-FR-010`

A tap on a button of the bot menu must change the bot menu in place, and must add no message to the chat.

**Why:** The chat keeps one bot menu for each request, not one message for each tap.

### `BOTMENU-FR-011`

The bot menu must say that it offers no bot action when no plugin passes `BOTMENU-FR-005`, and must still offer the change of the workspace.

### `BOTMENU-FR-012`

A tap on a bot action must run it in the workspace that the chat selected at the time of the tap. The bot must check the enablement and the permission at that time.

**Why:** A bot menu can stay in the chat for days. The enablement and the role can change after the bot sent it.

**Examples:**

- Normal case: Nina taps Start. The parking conversation starts in the chat.
- Unwanted case: a manager turned Tbilisi Parking off after the bot sent the menu. Nina taps Start. The bot answers as `PLUGACC-FR-038` gives, and runs nothing.
- Unwanted case: a manager made Nina a viewer after the bot sent the menu. Nina taps Start. The bot answers as `PERMS-FR-016` gives, and runs nothing.

### `BOTMENU-FR-013`

When the chat selected no workspace, the bot must ask for the selection before it shows the bot menu.

### `BOTMENU-FR-014`

In a group chat, `/menu`, the bot menu, and each change of it must be visible to the person who sent `/menu` and to the bot only.

**Why:** Each person selects their own workspace for a chat (`WSPACE-FR-015`). A menu that every member sees names the workspace of one member.

**Examples:**

- Normal case: Ana sends `/menu` in the family group. Beka sees neither the command nor the menu.
- Limit case: the bot sends the menu to Ana while Ana is offline, and Telegram does not deliver it. Ana sends `/menu` again.
- Normal case: Ana taps Start. The questions of the parking conversation are visible in the group, as before this feature.

### Start links

### `BOTMENU-FR-016`

A start link must run its bot action in the private chat, with the checks of `BOTMENU-FR-012`.

**Examples:**

- Normal case: the shortcut of Nina opens `tg://resolve?domain=<bot>&start=dev_maroid_parking_start`. The parking conversation starts.
- Unwanted case: the code names no bot action. The bot answers with one message that names `/menu`, and runs nothing.

### `BOTMENU-FR-017`

The link code of a bot action must be the command name of the same task before this feature.

**Why:** A shortcut of today keeps working with no change.

**Example:** `dev_maroid_parking_start`, `dev_maroid_jasmine_care`, `dev_maroid_pulse_pause`.

### `BOTMENU-FR-018`

When the chat selected no workspace, the bot must ask for the selection, and must then run the bot action of the start link in the selected workspace.

**Examples:**

- Normal case: Nina is in Home and Work, and opens the parking link in a new chat. Nina taps Home. The parking conversation starts in Home.
- Limit case: Nina taps the workspace more than 10 minutes after the link. The bot selects the workspace, and runs nothing.
- Unwanted case: Nina selects Work, which does not enable Tbilisi Parking. The bot answers as `PLUGACC-FR-038` gives.

### `BOTMENU-FR-019`

The plugin detail page must show the start link of each bot action of the plugin, beside its label and its permission.

**Why:** A person copies the link into a shortcut. The page already lists what a plugin offers (`PLGINFO`).

### The declaration

### `BOTMENU-FR-020`

A plugin must declare a bot action with an identifier, a label, and a permission.

### `BOTMENU-FR-021`

Maroid must refuse to load a plugin that declares a bot action with an empty label or a label of more than 32 characters.

**Why:** A long label does not fit on a button of a phone.

### `BOTMENU-FR-022`

Maroid must refuse to load a plugin that declares a bot action whose link code another bot action already uses.

**Examples:**

- Unwanted case: a plugin declares `start` two times.
- Unwanted case: the plugin `dev.maroid.a-b` declares `c`, and the plugin `dev.maroid.a` declares `b_c`. Both give `dev_maroid_a_b_c`. The hub refuses the plugin that it loads second.

## 6. Non-functional requirements

### `BOTMENU-NFR-001`

The hub must answer a tap on the bot menu in less than 300 milliseconds, with 20 plugins of 5 bot actions each. Measure at the hub, from the receipt of the update to the call to the Telegram API.

**Why:** A person taps two or three buttons to reach a bot action.

## 7. Invariants

### `BOTMENU-INV-001`

One link code names at most one bot action.

**Why:** A start link must name one task.

## 8. Constraints from the guidelines

| Rule      | Guideline     | Effect on this feature                                                                                           |
| --------- | ------------- | ---------------------------------------------------------------------------------------------------------------- |
| `TG-003`  | Telegram      | A plugin declares bot actions, not commands. `ADR-0033` changes the rule.                                        |
| `TG-004`  | Telegram      | The hub declares every command. `ADR-0033` changes the rule.                                                     |
| `TG-005`  | Telegram      | A bot action that asks questions starts a conversation.                                                          |
| `TG-008`  | Telegram      | A command and a press on the bot menu go to the hub first. `ADR-0033` changes the rule.                          |
| `SEC-012` | Security      | A bot action of a disabled plugin is absent from the bot menu.                                                   |
| `SEC-013` | Security      | Each bot action declares one permission. The hub checks it before the plugin runs.                               |
| `OWN-003` | Ownership     | The acting workspace of an update is the workspace that the chat selected.                                       |
| `PLG-006` | Plugin model  | The bot action is a capability with an interface, a registry, and a registrar. It replaces the Telegram command. |
| `PLG-012` | Plugin model  | The bot menu names a plugin with the plugin name of its metadata.                                                |
| `ARC-008` | Architecture  | The hub builds the bot menu with one rule for every plugin. No rule names a plugin.                              |
| `BLD-004` | Build release | The contract changes in `pluginapi`. Every plugin of both repositories changes and rebuilds.                     |

## 9. Open questions

| #   | Question                                                   | Owner  | Answer                                                                   |
| --- | ---------------------------------------------------------- | ------ | ------------------------------------------------------------------------ |
| 1   | The key of the feature.                                    | Temuri | `BOTMENU`.                                                               |
| 2   | Does the bot keep a key under the text field?              | Temuri | No. `/menu` opens the bot menu.                                          |
| 3   | Does a start link carry an input?                          | Temuri | No. A bot action asks for it.                                            |
| 4   | Does a start link name a workspace?                        | Temuri | No. It uses the selected workspace, and asks first. `BOTMENU-FR-018`.    |
| 5   | Does a typed command of a plugin keep working?             | Temuri | No. `BOTMENU-FR-002`.                                                    |
| 6   | Does the menu work in groups and threads?                  | Temuri | Yes. Visible to the person who asked only. `BOTMENU-FR-014`.             |
| 7   | The order of the plugins.                                  | Temuri | Alphabetical. `BOTMENU-FR-006`.                                          |
| 8   | Does a plugin with one bot action run it on the first tap? | Temuri | No. The menu always shows the bot actions. `BOTMENU-FR-007`.             |
| 9   | Does a button carry an emoji?                              | Temuri | No. A plugin shows its plugin name. `BOTMENU-FR-006`.                    |
| 10  | Where does a person find a start link?                     | Temuri | The plugin detail page. `BOTMENU-FR-019`.                                |
| 11  | How does Pause of Pulse ask for the end of the pause?      | Temuri | Buttons for set durations, and a typed date or duration. `PULSE-FR-003`. |

## Retired identifiers

| ID               | Retired    | Reason                                                           |
| ---------------- | ---------- | ---------------------------------------------------------------- |
| `BOTMENU-FR-015` | 2026-11-30 | The owner found the key a nuisance. The bot keeps no key at all. |
