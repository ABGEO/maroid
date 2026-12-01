---
id: APIKEY
title: The scenarios of the API keys
type: spec
status: approved
created: 2026-12-01
updated: 2026-12-01
approved_by: Temuri
approved_on: 2026-12-01
constrained_by: [TST, OWN, TRC]
requirements: features/apikey/requirements.md
---

# Specification: The scenarios of the API keys

`spec.md` holds the design. This file holds the scenarios. `SPC-001` divides them.

Every integration scenario runs against the container that `testdb.Start` gives, with
the migrations of the hub applied, and calls the router that `server` builds. Unless a
scenario says otherwise, workspace H has Ana as `manager`, Beka as `editor`, and Gio as
`viewer`. Workspace O has Beka as `manager`. Ana's time zone is `Asia/Tbilisi`. A probe
plugin, enabled in H and O, declares `notes.read` at viewer and `notes.write` at editor,
with a route for each.

## `APIKEY-SC-001`

**Verifies:** `APIKEY-FR-001`, `APIKEY-FR-009`
**Layer:** manual

**Given** Ana signed in at the deck.
**When** she opens the profile, presses "Create API key", fills the form, submits it,
and presses the copy button.
**Then** the panel shows the value, the clipboard holds the same value, and the list
holds the key.

## `APIKEY-SC-002`

**Verifies:** `APIKEY-FR-002`
**Layer:** integration

**Given** Ana's session.
**When** she creates a key named "Home Assistant", a second key named "Home
Assistant", a key with an empty name, and a key with a name of 101 characters.
**Then** the first two answer 201. The third and the fourth answer 422
`validation-failed` that names `name`.

## `APIKEY-SC-003`

**Verifies:** `APIKEY-FR-003`
**Layer:** integration

**Given** Ana's session.
**When** she creates a key for H, then a key for O.
**Then** H answers 201. O answers 404 `not-found`, and the table holds one row.

## `APIKEY-SC-004`

**Verifies:** `APIKEY-FR-004`
**Layer:** manual

**Given** Beka signed in, with H opened last.
**When** she opens the form, then picks O.
**Then** the form starts on H with "This key acts with your role in H: editor", then
reads "This key acts with your role in O: manager".

## `APIKEY-SC-005`

**Verifies:** `APIKEY-FR-005`
**Layer:** manual

**Given** Ana signed in on 2026-12-01.
**When** she opens the form.
**Then** the expiry select offers 7, 30, 60, 90 days, "Custom date", and "No expiry",
and starts on 30 days. A create with no change names `expires_on` 2026-12-31.

## `APIKEY-SC-006`

**Verifies:** `APIKEY-FR-006`
**Layer:** integration

**Given** Ana's session, at 2026-12-01 23:30 in `Asia/Tbilisi`, which is 19:30 UTC.
**When** she creates keys with `expires_on` 2026-12-01, 2026-12-02, and null.
**Then** 2026-12-01 answers 422 that names `expires_on`. 2026-12-02 and null answer 201.

## `APIKEY-SC-007`

**Verifies:** `APIKEY-FR-007`
**Layer:** integration

**Given** Ana creates a key with `expires_on` 2026-12-08 in `Asia/Tbilisi`.
**When** she changes her time zone to `Europe/Lisbon`, and the clock reads
2026-12-08T19:59:59Z, then 2026-12-08T20:00:00Z.
**Then** `expires_at` is 2026-12-08T20:00:00Z. The first request with the key answers
200, the second 401.

## `APIKEY-SC-008`

**Verifies:** `APIKEY-FR-008`
**Layer:** integration

**Given** Ana's session.
**When** she creates a key, then lists the keys.
**Then** the 201 body holds `value`. No item of the list holds `value`, and no member
of the list holds the text of the value.

## `APIKEY-SC-009`

**Verifies:** `APIKEY-FR-010`, `APIKEY-NFR-005`
**Layer:** unit

**Given** `apikey.Generate`.
**When** a test generates 100 000 values, then changes one character of one value.
**Then** each value is 56 characters, starts with `maroid_`, and passes `Parse`. No two
values repeat. Over the 43 positions together, each of the 62 characters appears at a
frequency within 2 % of 1/62, which is 5 standard deviations. In each position, each
character appears at a frequency within 25 % of 1/62. The changed value fails `Parse`.

## `APIKEY-SC-010`

**Verifies:** `APIKEY-FR-011`, `APIKEY-FR-012`
**Layer:** integration

**Given** Ana holds a key with no expiry, and a key whose `expires_at` passed.
**When** she lists the keys.
**Then** each item holds `id`, `name`, `workspace_id`, `last_four`, `created_at`,
`expires_on`, `last_used_at`, and `state`. The first reads `active` with `expires_on`
null and `last_used_at` null. The second reads `expired`.

## `APIKEY-SC-011`

**Verifies:** `APIKEY-FR-013`
**Layer:** integration

**Given** Ana holds an active key and an expired key, and Beka holds a key.
**When** Ana revokes both of hers, then the identifier of Beka's key.
**Then** her two revokes answer 204 and her list is empty. The third answers 404, and
Beka's key still works.

## `APIKEY-SC-012`

**Verifies:** `APIKEY-FR-014`
**Layer:** manual

**Given** Ana holds a key named "Backup".
**When** she presses "Revoke", then "Cancel", then "Revoke" and the confirm.
**Then** the dialog asks "Revoke Backup?". After "Cancel" the key stays. After the
confirm the key leaves the list.

## `APIKEY-SC-013`

**Verifies:** `APIKEY-FR-015`, `APIKEY-FR-016`
**Layer:** integration

**Given** Beka holds a key for H.
**When** a request calls the `notes.read` route of H with `Authorization: Bearer
<value>`.
**Then** it answers 200. The handler reads Beka as the acting user and H as the acting
workspace.

## `APIKEY-SC-014`

**Verifies:** `APIKEY-FR-017`, `APIKEY-INV-003`
**Layer:** integration

**Given** Beka holds a key for H.
**When** the key calls `notes.write`. Ana lowers Beka to viewer. The key calls
`notes.write`, then `notes.read`.
**Then** the first answers 200, the second 403 `permission-denied` that names
`notes.write` and `editor`, and the third 200.

## `APIKEY-SC-015`

**Verifies:** `APIKEY-FR-018`
**Layer:** integration

**Given** a valid value that no row holds, a revoked key, an expired key, and a value
with a bad checksum.
**When** each calls the `notes.read` route of H.
**Then** each answers 401 with one body and one `WWW-Authenticate` header, byte for
byte, except `X-Flow-ID` and the instance member of the problem.

## `APIKEY-SC-016`

**Verifies:** `APIKEY-FR-019`
**Layer:** integration

**Given** Gio holds a key for H.
**When** an administrator blocks Gio, and the key calls `notes.read`.
**Then** it answers 401 `access-denied`.

## `APIKEY-SC-017`

**Verifies:** `APIKEY-FR-020`
**Layer:** integration

**Given** Beka holds a key for H, and is a member of O.
**When** the key calls the `notes.read` route of H, then of O.
**Then** H answers 200. O answers 404 `not-found`.

## `APIKEY-SC-018`

**Verifies:** `APIKEY-FR-021`
**Layer:** integration

**Given** Ana holds a key for H.
**When** the key calls `GET /workspaces`, `GET /users/self`, `GET /auth/api-keys`,
`POST /auth/api-keys`, `GET /plugins`, and `/mcp`, then the settings of the probe
plugin in H.
**Then** each of the first six answers 401. The settings answer 200.

## `APIKEY-SC-019`

**Verifies:** `APIKEY-FR-021`
**Layer:** unit

**Given** the router that `server` builds with every handler of the hub.
**When** a test walks it with `chi.Walk`.
**Then** every route that mounts `auth.Credential` starts with
`/workspaces/{workspaceId}/`, or is `/workspaces/{workspaceId}`.

## `APIKEY-SC-020`

**Verifies:** `APIKEY-FR-022`
**Layer:** integration

**Given** Ana holds a key for H, and Gio holds a key for H.
**When** Ana's key adds a member, changes Beka's role, removes Beka, lists the member
candidates, and removes H. Gio's key leaves H. Ana's key reads the members and H.
**Then** the six changes answer 401 `access-denied` and change nothing. The reads
answer 200, and the `permissions` of H hold no `members.write`, `membership.leave`, or
`workspace.remove`.

## `APIKEY-SC-021`

**Verifies:** `APIKEY-FR-023`
**Layer:** integration

**Given** Nino is an administrator, a viewer of H, and no member of O. He holds a key
for H.
**When** the key calls `GET /users`, renames H, and reads O.
**Then** `GET /users` answers 401. The rename answers 403 `permission-denied`. O
answers 404.

## `APIKEY-SC-022`

**Verifies:** `APIKEY-FR-024`
**Layer:** integration

**Given** Ana's session cookie and Ana's key for H.
**When** one request carries both to the `notes.read` route of H, and another carries
both to `GET /users/self`.
**Then** each answers 400 `request-invalid`.

## `APIKEY-SC-023`

**Verifies:** `APIKEY-FR-025`
**Layer:** integration

**Given** Beka holds a key for H and a key for O, and Gio holds a key for H.
**When** Ana removes Beka from H, and Gio leaves H. Ana adds Beka back.
**Then** Beka's key for H is gone and stays gone. Her key for O works. Gio holds no key.

## `APIKEY-SC-024`

**Verifies:** `APIKEY-FR-026`
**Layer:** integration

**Given** Ana and Beka each hold a key for H, and Beka holds a key for O.
**When** Ana removes H.
**Then** the table holds Beka's key for O alone.

## `APIKEY-SC-025`

**Verifies:** `APIKEY-FR-027`
**Layer:** integration

**Given** Ana holds a key that no request used.
**When** the list is read, the key calls `notes.read`, and the list is read again.
**Then** the first list shows `last_used_at` null. The second shows a time within 1
second of the request.

## `APIKEY-SC-026`

**Verifies:** `APIKEY-FR-028`
**Layer:** integration

**Given** Ana holds a key, and the logger writes to a buffer.
**When** the key calls `notes.read`, and a bad value calls it.
**Then** the access record of the first holds `api_key_id` with the identifier of the
key. No record in the buffer holds either value or the hexadecimal digest of either.

## `APIKEY-SC-027`

**Verifies:** `APIKEY-NFR-001`
**Layer:** integration

**Given** Ana holds a key that answered 200 one time.
**When** she revokes it, and the key calls `notes.read` at once after the 204.
**Then** the call answers 401.

## `APIKEY-SC-028`

**Verifies:** `APIKEY-NFR-002`
**Layer:** integration

**Given** a key whose `expires_at` a statement sets to 1 second from now.
**When** the key calls `notes.read`, the test waits 1.1 seconds, and the key calls it
again.
**Then** the first answers 200, the second 401.

## `APIKEY-SC-029`

**Verifies:** `APIKEY-NFR-003`
**Layer:** integration

**Given** Ana holds a key, and a statement counts the updates of its row.
**When** the key sends 50 requests in 10 seconds, 20 of them in parallel, the test sets
`last_used_at` to 61 seconds ago, and the key sends one more.
**Then** the 50 requests cause one update. The last request causes one more, and
`last_used_at` lies within 1 second of it.

## `APIKEY-SC-030`

**Verifies:** `APIKEY-NFR-004`
**Layer:** integration

**Given** 1 000 keys in the table, and `auth.Credential` in front of a handler that
answers 204.
**When** one key sends 1 000 requests, then the session cookie sends 1 000.
**Then** the 95th percentile of the time in `Credential` for the key is no more than
5 milliseconds above that of the cookie. The test reports both numbers.

## `APIKEY-SC-031`

**Verifies:** `APIKEY-INV-001`
**Layer:** integration

**Given** Ana creates a key with a session and an `Idempotency-Key` header.
**When** a test reads every text and byte column of every table of every schema.
**Then** no column holds the value. `public.idempotency_keys` holds no row for the
request.

## Retired identifiers

This file has no retired identifier.
