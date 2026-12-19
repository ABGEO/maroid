---
id: FEEDBACK
title: The scenarios of the result notices and of the unsaved input
type: spec
status: approved
created: 2026-12-19
updated: 2026-12-19
approved_by: Temuri
approved_on: 2026-12-19
constrained_by: [TST, TRC]
requirements: features/feedback/requirements.md
---

# Specification: The scenarios of the result notices and of the unsaved input

Every scenario runs in Chrome against `pnpm hub:serve` and `pnpm deck:dev`. To end a
session, the tester deletes the session cookie in DevTools.

## `FEEDBACK-SC-001`

**Verifies:** `FEEDBACK-FR-001`
**Layer:** manual

**Given** a manager on the plugins page of workspace W, and a plugin P that is off.
**When** they switch P on.
**Then** a notice says `P is on for W.`

## `FEEDBACK-SC-002`

**Verifies:** `FEEDBACK-FR-001`
**Layer:** manual

**Given** a manager on the members page of W, and a member M who is a Viewer.
**When** they make M an Editor.
**Then** a notice says `M is now Editor.`

## `FEEDBACK-SC-003`

**Verifies:** `FEEDBACK-FR-001`
**Layer:** manual

**Given** a person on the profile.
**When** they create an API key named K.
**Then** the form shows the value of the key once, and a notice says `The API key K is created.`

## `FEEDBACK-SC-004`

**Verifies:** `FEEDBACK-FR-001`
**Layer:** manual

**Given** a person on the members page.
**When** they reload the page, then open the plugins page.
**Then** no notice shows.

## `FEEDBACK-SC-005`

**Verifies:** `FEEDBACK-FR-002`
**Layer:** manual

**Given** a person on the profile.
**When** they change their first name and save.
**Then** a notice says `Your name is saved.`, and the form shows no success message.

## `FEEDBACK-SC-006`

**Verifies:** `FEEDBACK-FR-003`
**Layer:** manual

**Given** the hub stops, and a manager has the members page of W open.
**When** they add a member, then change a role.
**Then** the failure of the first shows in the form of the new member, and the failure of the second at the head of the page. No notice shows.

## `FEEDBACK-SC-007`

**Verifies:** `FEEDBACK-FR-004`
**Layer:** manual

**Given** a member of W, and a second workspace.
**When** they leave W on its members page.
**Then** the deck opens its home, and a notice says `You left W.`

## `FEEDBACK-SC-008`

**Verifies:** `FEEDBACK-FR-005`
**Layer:** manual

**Given** a notice shows.
**When** the tester clicks its close control.
**Then** the notice closes at once.

## `FEEDBACK-SC-009`

**Verifies:** `FEEDBACK-FR-006`
**Layer:** manual

**Given** a notice shows.
**When** the pointer rests on it for 15 seconds, then leaves, and the tester then moves the focus to its close control with Tab.
**Then** the notice stays for the 15 seconds, closes 2 to 8 seconds after the pointer leaves, and stays while the focus rests on it.

## `FEEDBACK-SC-010`

**Verifies:** `FEEDBACK-FR-007`
**Layer:** manual

**Given** a person on the profile, with the accessibility tree of DevTools open.
**When** they save the time zone with the keyboard.
**Then** the notice appears inside the one `status` region, and the focus stays on the save control.

## `FEEDBACK-SC-011`

**Verifies:** `FEEDBACK-FR-008`
**Layer:** manual

**Given** 4 plugins that are off in W.
**When** the manager switches all 4 on within 5 seconds.
**Then** at most 3 notices show at one time, and the notice of the first plugin closes when the fourth shows.

## `FEEDBACK-SC-012`

**Verifies:** `FEEDBACK-NFR-001`
**Layer:** manual

**Given** a script in the page records the time at which a notice enters the stack.
**When** the person saves the name 10 times.
**Then** each notice enters less than 100 milliseconds after the `responseEnd` of its request.

## `FEEDBACK-SC-013`

**Verifies:** `FEEDBACK-NFR-002`
**Layer:** manual

**Given** a script in the page records the time at which a notice enters and leaves the stack.
**When** the person saves the name, and the pointer and the focus stay away.
**Then** the notice leaves between 5 and 8 seconds after it enters.

## `FEEDBACK-SC-014`

**Verifies:** `FEEDBACK-FR-009`
**Layer:** manual

**Given** a person edits a field of the settings of a plugin and does not save.
**When** they click an entry of the navigation, then `Stay`.
**Then** the dialog `Leave this page?` shows, and after `Stay` the page, the address, and the input stay.

## `FEEDBACK-SC-015`

**Verifies:** `FEEDBACK-FR-009`
**Layer:** manual

**Given** a person edits a notification route and does not save.
**When** they go back in the history of the browser, then select `Leave`.
**Then** the dialog shows, and after `Leave` the previous page opens.

## `FEEDBACK-SC-016`

**Verifies:** `FEEDBACK-FR-009`
**Layer:** manual

**Given** a person edits their name and does not save.
**When** they select `Sign out` in the user menu.
**Then** the dialog shows before the sign out, and `Stay` keeps the session.

## `FEEDBACK-SC-017`

**Verifies:** `FEEDBACK-FR-009`
**Layer:** manual

**Given** a person opens the settings of a plugin and changes nothing.
**When** they click an entry of the navigation.
**Then** the next page opens with no dialog.

## `FEEDBACK-SC-018`

**Verifies:** `FEEDBACK-FR-010`
**Layer:** manual

**Given** a person edits the name of a workspace and does not save.
**When** they reload the tab, cancel, and then save and reload again.
**Then** the browser asks the first time, and the page stays with the input. The second reload asks nothing.

## `FEEDBACK-SC-019`

**Verifies:** `FEEDBACK-FR-011`
**Layer:** manual

**Given** a person on the profile.
**When** they type a new first name, type the stored name back, and click a link. Then they change it, save, and click a link.
**Then** neither link asks.

## `FEEDBACK-SC-020`

**Verifies:** `FEEDBACK-FR-012`
**Layer:** manual

**Given** a person edits their time zone and does not save.
**When** they click a link, select `Leave`, and come back to the profile.
**Then** the form shows the stored time zone.

## `FEEDBACK-SC-021`

**Verifies:** `FEEDBACK-FR-013`, `FEEDBACK-FR-014`
**Layer:** manual

**Given** a person edits two fields of the settings of a plugin, and the tester deletes the session cookie.
**When** the person saves, signs in, and saves again.
**Then** the settings page opens with both values and the banner `The changes that you typed before the sign in are back.`, and the second save succeeds.

## `FEEDBACK-SC-022`

**Verifies:** `FEEDBACK-FR-013`
**Layer:** manual

**Given** a person reads the members page with no form changed, and the tester deletes the session cookie.
**When** the next read answers 401, and the tester reads the session storage during the sign in.
**Then** the storage holds no `maroid.drafts`.

## `FEEDBACK-SC-023`

**Verifies:** `FEEDBACK-FR-014`
**Layer:** manual

**Given** a draft of the name of workspace W comes back after a sign in.
**When** a second tab renames W, and the first tab saves its draft.
**Then** the first tab shows the conflict message of the form, and the name of the second tab stays.

## `FEEDBACK-SC-024`

**Verifies:** `FEEDBACK-FR-015`, `FEEDBACK-INV-001`
**Layer:** manual

**Given** a person edits the name and the token of a notification provider in its dialog, and a second person edits the password form.
**When** the session of each ends at the save, and the tester reads the session storage during each sign in.
**Then** the storage holds the name and no token, and no key of the password form. After the return, the token field and the password fields are empty.

## `FEEDBACK-SC-025`

**Verifies:** `FEEDBACK-FR-016`, `FEEDBACK-INV-002`
**Layer:** manual

**Given** a draft of person A is in the storage of the tab.
**When** person B signs in at the same address in that tab.
**Then** no form takes a value of A, no banner shows, and the storage holds no `maroid.drafts`.

## `FEEDBACK-SC-026`

**Verifies:** `FEEDBACK-FR-016`
**Layer:** manual

**Given** a draft of the settings of a plugin is in the storage of the tab.
**When** the sign in opens the home of the deck.
**Then** no banner shows, and the settings page later shows the stored values.

## `FEEDBACK-SC-027`

**Verifies:** `FEEDBACK-FR-017`, `FEEDBACK-INV-002`
**Layer:** manual

**Given** a draft came back on the profile.
**When** the person opens another page with `Leave`, and then opens the profile again.
**Then** the profile shows the stored values, and no banner shows.

## `FEEDBACK-SC-028`

**Verifies:** `FEEDBACK-FR-014`
**Layer:** manual

**Given** a person edits a notification route in its dialog, and the session ends at the save.
**When** they sign in.
**Then** the notifications page opens the dialog of that route with the values that they typed.

## Retired identifiers

This file has no retired identifier.
