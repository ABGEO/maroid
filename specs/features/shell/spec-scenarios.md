---
id: SHELL
title: The scenarios of the frame of the deck
type: spec
status: approved
created: 2026-12-19
updated: 2026-12-19
approved_by: Temuri
approved_on: 2026-12-19
constrained_by: [TST, TRC]
requirements: features/shell/requirements.md
---

# Specification: The scenarios of the frame of the deck

The hub scenarios run with `go test`. The deck has no test runner, so its scenarios run
by hand in Chrome at `https://maroid.localhost`.

## `SHELL-SC-001`

**Verifies:** `SHELL-FR-001`
**Layer:** unit

**Given** a session of a viewer of one workspace.
**When** a client sends `GET /instance`.
**Then** the answer is 200, and the body holds `version`, `revision`, `started_at`, and `plugin_count`.

## `SHELL-SC-002`

**Verifies:** `SHELL-FR-001`
**Layer:** unit

**Given** a request with no credential.
**When** it sends `GET /instance`.
**Then** the answer is 401 `access-denied`, and the body holds no version.

## `SHELL-SC-003`

**Verifies:** `SHELL-FR-001`
**Layer:** unit

**Given** a request with an API key in `Authorization` and no cookie.
**When** it sends `GET /instance`.
**Then** the answer is 401 `access-denied`.

## `SHELL-SC-004`

**Verifies:** `SHELL-FR-002`
**Layer:** unit

**Given** a handler built with the version `1.4.0`, and a second one built with `dev`.
**When** a client reads `/instance` from each.
**Then** `version` is `1.4.0`, then `dev`.

## `SHELL-SC-005`

**Verifies:** `SHELL-FR-003`
**Layer:** unit

**Given** a handler built with the start `2026-12-05T12:12:44+04:00`.
**When** a client reads `/instance` two times, one second apart.
**Then** both answers hold `started_at` `2026-12-05T08:12:44Z`.

## `SHELL-SC-006`

**Verifies:** `SHELL-FR-004`
**Layer:** unit

**Given** a plugin counter with 3 entries, and no workspace enables one of them.
**When** a client reads `/instance`.
**Then** `plugin_count` is 3.

## `SHELL-SC-007`

**Verifies:** `SHELL-FR-002`
**Layer:** unit

**Given** `buildinfo.Version` holds `1.4.0`.
**When** a client reads `/readyz`, and an MCP client initializes.
**Then** the component of `/readyz` and the implementation of the MCP server both report `1.4.0`.

## `SHELL-SC-008`

**Verifies:** `SHELL-NFR-003`
**Layer:** integration

**Given** the router of the hub with a session stub.
**When** the test sends 1000 reads of `/instance`.
**Then** the 99th percentile of the time at the handler is under 100 milliseconds.

## `SHELL-SC-009`

**Verifies:** `SHELL-FR-002`, `SHELL-FR-008`
**Layer:** manual

**Given** the hub image built with `VERSION=1.4.0`, and the deck image with `VERSION=1.4.1`.
**When** a person opens the deck.
**Then** the status line shows `hub 1.4.0`, and the header shows `deck · 1.4.1`.

## `SHELL-SC-010`

**Verifies:** `SHELL-FR-005`, `SHELL-FR-008`, `SHELL-INV-001`
**Layer:** manual

**Given** `pnpm hub:serve` and `pnpm deck:dev` run.
**When** a person opens the deck.
**Then** the status line shows a green dot, `hub dev`, the uptime, and the count of the
enabled entries of the configuration. The header shows `deck · dev`.

## `SHELL-SC-011`

**Verifies:** `SHELL-FR-004`
**Layer:** manual

**Given** the hub loads 9 plugins, and the allowlist of a person holds 2.
**When** the person opens the deck.
**Then** the status line shows `9 plugins loaded`.

## `SHELL-SC-012`

**Verifies:** `SHELL-FR-006`, `SHELL-NFR-002`, `SHELL-INV-001`
**Layer:** manual

**Given** the deck is open, and the status line is green.
**When** the tester stops the hub, and starts it again 2 minutes later.
**Then** within 75 seconds of the stop, the status line shows a red dot, `hub not answering`,
and no value. After the next read that follows the start, it shows the green dot and the values.

## `SHELL-SC-013`

**Verifies:** `SHELL-FR-006`
**Layer:** manual

**Given** the deck is open.
**When** the tester deletes the session cookie and waits 60 seconds.
**Then** the next status read starts a sign in, and the status line does not turn red before it.

## `SHELL-SC-014`

**Verifies:** `SHELL-FR-007`
**Layer:** manual

**Given** DevTools delays `/instance` by 8 seconds.
**When** the tester reloads the deck.
**Then** the status line shows `waiting for the hub` and no version, then the values.

## `SHELL-SC-015`

**Verifies:** `SHELL-FR-003`
**Layer:** manual

**Given** the hub started 20 minutes ago.
**When** the tester opens the deck, then restarts the hub.
**Then** the status line shows `up 20m`, then, after the next read, a shorter time.

## `SHELL-SC-016`

**Verifies:** `SHELL-FR-009`, `SHELL-FR-010`
**Layer:** manual

**Given** the deck at `maroid.localhost`.
**When** the tester opens the user menu and reads the copyright.
**Then** the menu shows `maroid.localhost`, and the copyright shows the year of the browser clock.

## `SHELL-SC-017`

**Verifies:** `SHELL-FR-011`, `SHELL-FR-012`, `SHELL-FR-013`
**Layer:** manual

**Given** the navigation is open.
**When** the tester clicks "Alerts" and "Settings", reads the accessibility tree, and folds
the navigation to its narrow form.
**Then** both entries show `Soon`, and the address does not change. The tree marks both
disabled. The narrow navigation shows "Alerts" dimmed.

## `SHELL-SC-018`

**Verifies:** `SHELL-FR-014`, `SHELL-FR-015`, `SHELL-FR-016`, `SHELL-NFR-001`
**Layer:** manual

**Given** the hub is down, and the proxy answers 502.
**When** the tester opens the deck and watches the network panel for 30 seconds.
**Then** the panel with `Try again` shows. A check starts 10 seconds after the end of each
check. A click on `Try again` starts a check at once.

## `SHELL-SC-019`

**Verifies:** `SHELL-FR-014`
**Layer:** manual

**Given** DevTools overrides `/auth/sessions/self` with a 500.
**When** the tester opens the deck.
**Then** the panel shows, and no wait indicator stays.

## `SHELL-SC-020`

**Verifies:** `SHELL-FR-017`
**Layer:** manual

**Given** the hub is down, and the person opens the members page of workspace W.
**When** the tester starts the hub.
**Then** within 10 seconds the members page opens with its members, and the address does not change.

## `SHELL-SC-021`

**Verifies:** `SHELL-FR-018`, `SHELL-FR-019`
**Layer:** manual

**Given** a member of workspace W.
**When** they open `/w/<a random UUID>`. Then the tester stops the hub, and they open the
members page of W.
**Then** the first page shows "Not found" inside the frame, with a link to the home of the
deck. The second shows the failure inside the frame, with a link to the home page of W.

## `SHELL-SC-022`

**Verifies:** `SHELL-FR-018`
**Layer:** manual

**Given** the deck is open.
**When** the person opens `/no-such-page`.
**Then** the root error page shows, with no frame.

## `SHELL-SC-023`

**Verifies:** `SHELL-FR-020`, `SHELL-FR-021`
**Layer:** manual

**Given** DevTools blocks `mf-manifest.json` of one plugin.
**When** the person opens a page of the plugin. Then the tester unblocks the file, and the
person clicks `Try again`.
**Then** the message names the plugin, and the frame works. The retry opens the page.

## `SHELL-SC-024`

**Verifies:** `SHELL-FR-020`
**Layer:** manual

**Given** a saved link to a page of a plugin that the hub no longer loads.
**When** the person opens the link.
**Then** the message names the plugin identifier.

## `SHELL-SC-025`

**Verifies:** `SHELL-FR-022`, `SHELL-FR-023`
**Layer:** manual

**Given** a local build of a plugin whose route mounter throws.
**When** the person opens its page, then clicks the page of another plugin.
**Then** the message names the plugin. The other page opens with one click.

## `SHELL-SC-026`

**Verifies:** `SHELL-FR-024`
**Layer:** unit

**Given** a handler built with the revision `eedc650e0d449840a57f6b7b0b5831de8be9d662`, and a second one built with `unknown`.
**When** a client reads `/instance` from each.
**Then** `revision` is `eedc650e0d449840a57f6b7b0b5831de8be9d662`, then `unknown`.

## `SHELL-SC-027`

**Verifies:** `SHELL-FR-024`
**Layer:** manual

**Given** the hub image built with `REVISION` set to a commit, and `pnpm hub:serve` with no commit.
**When** a person opens the deck against each.
**Then** the status line shows `hub {version} (` and the first 7 characters of the commit `)`, then `hub dev` with no commit.
