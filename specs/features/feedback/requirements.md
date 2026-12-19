---
id: FEEDBACK
title: The result of an action and the safety of unsaved input
type: requirements
status: approved
created: 2026-12-19
updated: 2026-12-19
approved_by: Temuri
approved_on: 2026-12-19
constrained_by: [UI, SEC, TS]
---

# Requirements: The result of an action and the safety of unsaved input

## 1. Problem

A person changes a record in the deck and often cannot tell whether the change
happened, and can lose what they typed.

- A form shows its result inside the form. On a long page the form sits below the
  fold, and the person who saved it reads nothing.
- Some actions report no success at all. A switch of a plugin, a change of a role,
  and a new member change the page and say nothing.
- A person who edits a form and then clicks a link, goes back, reloads, or closes the
  tab loses the input with no warning.
- A session can end while a form holds input. The next save answers 401, the deck
  starts a sign in (`WEBSESS-FR-009`), and the input is gone when the person returns.

## 2. Users

| Person                       | Needs                                                                |
| ---------------------------- | -------------------------------------------------------------------- |
| A person who changes records | To see that each change happened, and not to lose input by accident. |
| A person who uses a reader   | To hear each result once, with no move of the focus.                 |

## 3. Out of scope

- The pages of a plugin. `PluginHost` does not change.
- A failure. It keeps its place beside the form or at the head of the page.
- A notice that the hub does not answer, or that the browser is offline.
- The in-app inbox, and a history of past results.
- An undo of an action.
- A renewal of the session.

## 4. Definitions

`GLO-result-notice`, `GLO-edit-form`, `GLO-unsaved-input`, and `GLO-draft` give the
terms of this feature.

## 5. Functional requirements

### Result notices

### `FEEDBACK-FR-001`

The deck must show a result notice when an action that changes a stored record succeeds.

**Why:** The page often changes out of view, and some actions change nothing on screen.

**Examples:**

- Normal case: a person switches on a plugin for a workspace. A notice says that the plugin is on.
- Normal case: a manager changes the role of a member. A notice names the member and the new role.
- Limit case: a person creates an API key. The dialog still shows the value once (`APIKEY`), and a notice reports the new key.
- Unwanted case: a person reloads a list. No notice shows, because no record changed.

### `FEEDBACK-FR-002`

The deck must report each success in one place.

**Why:** A success inside the form and a notice over the page say the same thing twice.

**Example:** a person saves their name. The notice shows, and the form shows no success message of its own.

### `FEEDBACK-FR-003`

The deck must show a failure beside the form or the control that failed, or at the head of the page, and never as a result notice.

**Why:** A failure often asks the person to change a field. A notice that closes on its own can close before they read it.

**Examples:**

- Normal case: the hub refuses a new member. The failure shows in the form of the new member.
- Normal case: the hub refuses a change of role. The failure shows at the head of the members page.

### `FEEDBACK-FR-004`

A result notice must stay when the action opens another page.

**Example:** a person leaves a workspace. The deck opens its home and shows a notice that they left the workspace.

### `FEEDBACK-FR-005`

The person must be able to close a result notice before it closes on its own.

### `FEEDBACK-FR-006`

A result notice must stay open while the pointer rests on it or the focus is inside it.

**Why:** A person who reads slowly, or who moves to the close control, needs the notice to wait.

### `FEEDBACK-FR-007`

The deck must announce each result notice to assistive technology once, and must not move the focus to it.

**Example:** a person with a screen reader saves the time zone. The reader says the notice, and the focus stays on the save control.

### `FEEDBACK-FR-008`

The deck must show at most 3 result notices at a time. A fourth must close the oldest.

**Example:** a person switches on 4 plugins in a row. The first notice closes when the fourth shows.

### The guard of unsaved input

### `FEEDBACK-FR-009`

The deck must ask the person to confirm before it leaves a page whose edit form holds unsaved input.

**Examples:**

- Normal case: a person edits a setting and clicks a link of the navigation. The deck asks. They cancel, and the page stays with the input.
- Normal case: a person edits a notification route and goes back in the history of the browser. The deck asks.
- Limit case: a person signs out with unsaved input. The deck asks before the sign out.
- Unwanted case: a person opens a page and clicks a link without a change. The deck does not ask.

### `FEEDBACK-FR-010`

The deck must have the browser ask the person to confirm before it reloads or closes a page whose edit form holds unsaved input.

**Why:** The deck cannot hold the page when the browser unloads it. The browser asks with its own text.

### `FEEDBACK-FR-011`

An edit form must not hold unsaved input when its values equal the stored values.

**Examples:**

- Normal case: a person saves a form. The deck does not ask when they leave.
- Limit case: a person types a value and then types the stored value back. The deck does not ask.

### `FEEDBACK-FR-012`

The deck must discard the unsaved input when the person confirms that they leave, and must keep it when the person cancels.

### Drafts across a sign in

### `FEEDBACK-FR-013`

The deck must keep a draft of each edit form that holds unsaved input when the hub refuses a request because the session ended.

**Why:** The deck starts a sign in at once (`WEBSESS-FR-009`), and the browser leaves the page.

**Examples:**

- Normal case: a person edits the settings of a plugin for 2 hours. The save answers 401. The deck keeps the draft and starts the sign in.
- Limit case: a person reads a page with no unsaved input when the session ends. The deck keeps no draft.

### `FEEDBACK-FR-014`

After the sign in opens the return address (`WEBSESS-FR-009`), the deck must put the draft back into its edit form and show that the input is not saved yet.

**Examples:**

- Normal case: the person returns to the settings page. The form shows their values, and a message says that the input is not saved.
- Limit case: the stored record changed while the person signed in. The save answers the conflict that it answers today.

### `FEEDBACK-FR-015`

A draft must leave out the value of each secret field and of each field that holds a password.

**Examples:**

- Normal case: a person edits a notification provider and its token when the session ends. After the return, every other field holds its value, and the token field is empty.
- Normal case: the session ends while a person changes their password. After the return, the password fields are empty.

### `FEEDBACK-FR-016`

The deck must put a draft back only for the user who left it, at the address where they left it.

**Examples:**

- Unwanted case: a second person signs in on the same browser. The deck discards the draft of the first.
- Unwanted case: the sign in opens the home of the deck (`WEBSESS-FR-010`). The deck discards the draft.

### `FEEDBACK-FR-017`

The deck must discard a draft after the first page that the deck opens once the sign in returns.

**Why:** A draft that waits can fill a form days later with values that the person forgot.

## 6. Non-functional requirements

### `FEEDBACK-NFR-001`

A result notice must show less than 100 milliseconds after the browser receives the answer of the action. Measure in the browser.

### `FEEDBACK-NFR-002`

A result notice that no pointer and no focus rests on must close between 5 and 8 seconds after it shows. Measure in the browser.

**Why:** 5 seconds lets a person read a short sentence. A notice that stays longer covers the page.

## 7. Invariants

### `FEEDBACK-INV-001`

No secret and no password leaves the field that holds it, except in the request that saves it.

**Why:** The tab storage of the browser holds plain text that any script of the origin reads.

### `FEEDBACK-INV-002`

The deck shows a draft to no user but the one who typed it.

## 8. Constraints from the guidelines

| Rule      | Guideline        | Effect on this feature                                                                   |
| --------- | ---------------- | ---------------------------------------------------------------------------------------- |
| `UI-001`  | Web UI           | The deck carries every change. No plugin changes.                                        |
| `UI-008`  | Web UI           | `PluginHost` does not change, so a plugin page shows no result notice.                   |
| `SEC-005` | Security         | The session lives in a cookie. A refused request starts the sign in of `WEBSESS-FR-009`. |
| `TS-005`  | TypeScript style | Tailwind CSS and daisyUI give the style of the notice and of the confirmation.           |

## 9. Open questions

| #   | Question                                       | Owner  | Answer                                                             |
| --- | ---------------------------------------------- | ------ | ------------------------------------------------------------------ |
| 1   | The key of the feature.                        | Temuri | `FEEDBACK`.                                                        |
| 2   | Which results become a result notice.          | Temuri | Every success. A failure stays inline. `FEEDBACK-FR-003`.          |
| 3   | Input that a 401 would lose.                   | Temuri | A draft in the tab, without secrets. `FEEDBACK-FR-013`.            |
| 4   | Which forms the guard covers, and which exits. | Temuri | Every edit form, every exit. `FEEDBACK-FR-009`, `FEEDBACK-FR-010`. |

## Retired identifiers

This file has no retired identifier.
