---
id: SHELL
title: The frame of the deck
type: requirements
status: approved
created: 2026-12-19
updated: 2026-12-19
approved_by: Temuri
approved_on: 2026-12-19
constrained_by: [UI, PLG, API, SEC, RES, ERR]
---

# Requirements: The frame of the deck

## 1. Problem

The deck draws a frame around every page: the header, the navigation, and a line at
the foot of the page. Parts of that frame show values that no part of Maroid
computes, and parts of it fail in a way that leaves the person with no way out.

- The foot of every page shows a fixed version, a fixed uptime of 14 days and 2
  hours, and a green dot that never changes. The header shows a fixed deck version.
  The user menu shows the fixed host name `maroid.local`.
- The foot of the page counts the plugins on the plugin allowlist of the person, and
  calls them the plugins that run. A person with 2 plugins on their allowlist reads
  "2 plugins running" on an instance that loads 9.
- The navigation entry "Alerts" and the user menu item "Settings" open nothing. A
  click on either one does nothing, and nothing tells the person why.
- When the hub does not answer at the start, the deck shows a wait indicator that
  never ends.
- When a page fails, the deck replaces the whole frame with an error page. A plugin
  whose user interface does not load takes the navigation with it.

## 2. Users

| Person                      | Needs                                                                  |
| --------------------------- | ---------------------------------------------------------------------- |
| A person who signs in       | True values in the frame, and a way back when a page or the hub fails. |
| A person who deploys Maroid | The version and the uptime of the hub without a read of the log.       |

## 3. Out of scope

- A count of the plugins that failed to load. The hub stops when a plugin fails (`PLG-004`).
- The state of each dependency of the hub. `HEALTH` owns it.
- The inbox behind "Alerts" and the page behind "Settings".
- A failure inside a plugin page after the page opened. The remote owns its own rendering.
- A notice for a browser that is offline.
- One uptime across two or more hub processes.

## 4. Definitions

`GLO-status-line`, `GLO-instance-status`, `GLO-session-check`, and `GLO-soon-entry`
give the terms of this feature.

## 5. Functional requirements

### The status line

### `SHELL-FR-001`

The hub must answer the instance status to every caller that it authenticates.

**Why:** The values tell a person which build runs. They hold no record of a workspace.

**Examples:**

- Normal case: a viewer of one workspace reads the instance status.
- Unwanted case: a request with no credential reads the version of the hub.

### `SHELL-FR-002`

The status line must show the version of the hub that the instance status gives.

**Examples:**

- Normal case: the hub carries the version `1.4.0`. The status line shows `1.4.0`.
- Limit case: the hub was built with no version. The status line shows `dev`.

### `SHELL-FR-024`

The status line must show the commit of the hub that the instance status gives.

**Why:** Two builds of one version can differ. The commit names the source that runs.

**Examples:**

- Normal case: the hub was built from the commit `eedc650e0d44…`. The status line shows `eedc650`.
- Limit case: the hub was built with no commit. The status line shows no commit.

### `SHELL-FR-003`

The status line must show the time since the start of the hub process.

**Examples:**

- Normal case: the hub started 14 days and 2 hours ago. The status line shows 14 days and 2 hours.
- Limit case: the hub started 20 minutes ago. The status line shows 20 minutes.
- Limit case: the hub restarts. The next read of the status line shows the new, shorter time.

### `SHELL-FR-004`

The status line must show the count of the plugins that the hub loaded.

**Why:** The plugin allowlist of one person is not the set of plugins that run.

**Examples:**

- Normal case: the hub loads 9 plugins, and the allowlist of the person holds 2. The status line shows 9.
- Limit case: the configuration turns off the entry of one plugin (`PLG-010`). The count leaves it out.
- Limit case: no workspace enables a loaded plugin. The count holds it.

### `SHELL-FR-005`

The status line must show that the hub answers while the last read of the instance status succeeded.

### `SHELL-FR-006`

The status line must show that the hub does not answer while the last read of the instance status failed.

**Examples:**

- Normal case: the hub stops. Within the time of `SHELL-NFR-002`, the status line shows that the hub does not answer.
- Normal case: the hub starts again. The next read shows that the hub answers.
- Limit case: the hub refuses the read because the session ended. The deck starts a sign in (`WEBSESS-FR-009`), and the status line does not change.

### `SHELL-FR-007`

The status line must show that it waits, and no value, until the first read of the instance status ends.

**Example:** the deck opens on a slow network. The status line shows that it waits, and no version.

### `SHELL-FR-008`

The deck must show its own version.

**Why:** The deck and the hub ship as two builds. Each version can differ.

**Examples:**

- Normal case: the deck build carries `1.4.1`, and the hub carries `1.4.0`. The deck shows both, and names each one.
- Limit case: the deck was built with no version. It shows `dev`.

### `SHELL-FR-009`

The status line must show the current year in the copyright.

**Example:** on 2027-01-01 the copyright shows 2027.

### `SHELL-FR-010`

The user menu must show the host name of the address that the deck serves.

**Example:** the deck serves `maroid.example.org`. The user menu shows `maroid.example.org`.

### Soon entries

### `SHELL-FR-011`

The deck must mark each soon entry with the word "Soon".

The soon entries are the navigation entry "Alerts" and the user menu item "Settings".

**Example:** the navigation folds to its narrow form. "Alerts" still shows that it opens no page.

### `SHELL-FR-012`

A click on a soon entry must change neither the page nor the address.

### `SHELL-FR-013`

The deck must declare each soon entry as not available to assistive technology.

**Why:** A screen reader announces a control that does nothing as a working control.

### The session check

### `SHELL-FR-014`

The deck must show a message that the hub does not answer when the session check fails.

The session check fails when the hub does not answer, or answers a failure that is not a refused credential.

**Examples:**

- Normal case: the hub process is down, and the proxy answers 502. The deck shows the message.
- Normal case: the hub answers 500. The deck shows the message.
- Limit case: the hub refuses the credential. The deck starts a sign in (`WEBSESS-FR-009`).
- Unwanted case: the deck shows a wait indicator that never ends.

### `SHELL-FR-015`

The message of `SHELL-FR-014` must offer a control that repeats the session check.

### `SHELL-FR-016`

The deck must repeat the session check while it shows the message of `SHELL-FR-014`.

### `SHELL-FR-017`

The deck must open the address that the person asked for when a repeated session check succeeds.

**Examples:**

- Normal case: the person opens the members page during a restart of the hub. The hub answers, and the deck opens the members page.
- Limit case: the repeated check finds no session. The deck starts a sign in with that address as the return address.

### Failures inside the frame

### `SHELL-FR-018`

The deck must show the failure of a page inside the frame, with the header, the navigation, and the status line in place.

**Examples:**

- Normal case: the person opens the address of a workspace that does not exist. The deck shows "Not found" inside the frame.
- Normal case: the hub answers 500 for the read of a workspace. The deck shows the failure inside the frame.
- Limit case: the page that follows a sign out fails. That page has no frame, and the deck shows the failure on the whole page.

### `SHELL-FR-019`

A failure inside the frame must link to the home page of the acting workspace, or to the home of the deck when no workspace acts.

### `SHELL-FR-020`

The deck must show a message that names the plugin when the remote of the plugin does not load.

**Examples:**

- Normal case: the network fails while the deck loads the remote. The message names the plugin.
- Normal case: the hub no longer loads the plugin, and a person opens a saved link to its page. The message names the plugin.

### `SHELL-FR-021`

The message of `SHELL-FR-020` must offer a control that loads the remote again.

### `SHELL-FR-022`

The deck must show a message that names the plugin when the route mounter of the page fails.

**Example:** the route mounter throws an error. The deck shows the message inside the frame, and the rest of the frame works.

### `SHELL-FR-023`

A person must open another page with one click in the navigation after a plugin page fails.

**Example:** the page of one plugin fails. The person clicks the page of another plugin, and it opens.

## 6. Non-functional requirements

### `SHELL-NFR-001`

The deck must repeat a failed session check 10 seconds after the end of the last check.
Measure from the end of one check to the start of the next.

**Why:** A restart of the hub takes a few seconds. The person must not need a click to come back.

### `SHELL-NFR-002`

The status line must show that the hub does not answer less than 75 seconds after the hub stops.
Measure from the stop of the hub process to the change of the status line, in a tab that stays open.

**Why:** A read every 60 seconds, with a time limit of 10 seconds for each read, fits this limit.

### `SHELL-NFR-003`

The hub must answer the instance status in less than 100 milliseconds. Measure at the
hub, from the arrival of the request to the last byte of the answer.

**Why:** Each open tab reads the instance status every minute. The values need no read of a dependency.

## 7. Invariants

### `SHELL-INV-001`

The frame of the deck shows no value about the hub that the hub did not answer.

**Why:** A fixed value in the frame looks true and is false.

## 8. Constraints from the guidelines

| Rule      | Guideline    | Effect on this feature                                                                     |
| --------- | ------------ | ------------------------------------------------------------------------------------------ |
| `UI-001`  | Web UI       | The deck carries every change. No plugin changes.                                          |
| `UI-008`  | Web UI       | `PluginHost` does not change. The deck catches the failure of a route mounter around it.   |
| `PLG-004` | Plugin model | The hub stops when a plugin fails to load, so the instance status counts no failed plugin. |
| `PLG-010` | Plugin model | An entry whose flag is off loads no plugin, and the count of `SHELL-FR-004` leaves it out. |
| `API-001` | HTTP API     | The route of the instance status joins the router of the hub.                              |
| `API-006` | HTTP API     | The instance status is a JSON body.                                                        |
| `SEC-005` | Security     | The route reads the credential as every other route of the hub does.                       |
| `RES-007` | REST         | `hub.yaml` describes the route of the instance status.                                     |
| `RES-010` | REST         | The deck is a shipped client, and reads the route as that rule binds it.                   |
| `ERR-001` | Errors       | A refused read of the instance status is a problem.                                        |

## 9. Open questions

| #   | Question                                                           | Owner  | Answer                                                    |
| --- | ------------------------------------------------------------------ | ------ | --------------------------------------------------------- |
| 1   | The key of the feature.                                            | Temuri | `SHELL`.                                                  |
| 2   | Fixed values in the frame: remove them, or read them from the hub. | Temuri | Read them from the hub.                                   |
| 3   | A count of the plugins that failed to load.                        | Temuri | No. The count of the loaded plugins only.                 |
| 4   | Who reads the instance status.                                     | Temuri | Every caller that the hub authenticates. `SHELL-FR-001`.  |
| 5   | "Alerts" and "Settings": remove them, or keep them.                | Temuri | Keep them, marked "Soon". `SHELL-FR-011`.                 |
| 6   | Recovery when the hub does not answer.                             | Temuri | A control and a repeat every 10 seconds. `SHELL-NFR-001`. |

## Retired identifiers

This file has no retired identifier.
