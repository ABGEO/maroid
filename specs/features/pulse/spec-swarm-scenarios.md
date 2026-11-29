---
id: PULSE
title: The Swarm check-ins of a person, the scenarios
type: spec
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [TST]
requirements: features/pulse/requirements-swarm.md
---

# Specification: The scenarios of the Swarm check-ins

[`spec-swarm.md`](spec-swarm.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. A fake Swarm server answers what the
scenario gives and records each request. A fake `PluginSecrets` and a fake
`PluginPages` serve the host, and the clock is fixed. Nina lives in `Asia/Tbilisi`,
her Swarm user id is `1415872141`, and "Palmebi" is a venue at 41.717039, 44.797151 in
Tbilisi, a "Restaurant". Beka is a second user.

### `PULSE-SC-112`

**Verifies:** `PULSE-FR-106`
**Layer:** integration

**When** Nina calls `POST /swarm/authorization`, then `GET /swarm/callback` with the
`state` of the answer and the code `abc`, and Swarm answers a token and `1415872141`.
**Then** the answer of the first call opens `{auth_url}/oauth2/authenticate` with the
`client_id`, `response_type=code`, the `redirect_uri` of `RouteURL`, and the `state`.
The callback exchanges `abc` with the same `redirect_uri`, stores `swarm.token`,
inserts a `connected` row with `connected_at` now, deletes `swarm.state`, and answers
`302` to `/preferences?swarm=connected`.

### `PULSE-SC-113`

**Verifies:** `PULSE-FR-106`
**Layer:** integration

**Given** a connect that Nina started.
**When** the callback carries `error=access_denied`, or a `state` that differs, or
arrives after the 10 minutes of `swarm.state`.
**Then** it answers `302` with `swarm=refused`, `swarm=invalid`, and `swarm=invalid`,
calls Swarm never, and writes no row and no `swarm.token`.

### `PULSE-SC-114`

**Verifies:** `PULSE-FR-107`, `PULSE-INV-011`
**Layer:** integration

**Given** Nina connected in the workspace "Home" and holds 3 Swarm check-ins.
**When** Nina reads `GET /swarm/connection` and `GET /swarm/checkins` in "Work", and
Beka reads both in "Home".
**Then** Nina reads `connected` and 3 items in "Work". Beka reads `not_connected` and
no item. A direct `SELECT` as Beka on each of the four scoped tables answers no row of
Nina. No route answers a row of `swarm_categories` outside a venue of the person.

### `PULSE-SC-115`

**Verifies:** `PULSE-FR-108`
**Layer:** integration

**Given** Nina's row with `1415872141`, `needs_reconnect`, or `disconnected`.
**When** the callback reads the Swarm user id `999`, then later `1415872141`.
**Then** the first answers `swarm=account_differs`, keeps the row, and stores no
`swarm.token`. The second sets `connected`, keeps `connected_at`, and stores the token.

### `PULSE-SC-116`

**Verifies:** `PULSE-FR-109`
**Layer:** integration

**When** `GET /swarm/connection` reads no row, a `disconnected` row, a `connected` row
synced at 11:30, and a row whose latest run failed with `503`.
**Then** it answers `not_connected`, `not_connected`, `connected` with `synced_at`, and
`connected` with `failure` and `failed_at`. No answer holds the token.

### `PULSE-SC-117`

**Verifies:** `PULSE-FR-110`
**Layer:** integration

**Given** Nina is connected, holds 3 Swarm check-ins, and the latest is at 12:00 on
1 November.
**When** Nina calls `DELETE /swarm/connection` twice, then connects the same account on
8 November, and `swarm-sync` runs.
**Then** both deletes answer 204. `swarm.token` is gone, the row is `disconnected`, and
the 3 Swarm check-ins stay. The sync after the reconnect asks Swarm with
`afterTimestamp` of 11:59:59 on 1 November.

### `PULSE-SC-118`

**Verifies:** `PULSE-FR-111`
**Layer:** unit

**When** the configuration holds no `swarm.client_id` and no `swarm.client_secret`,
then only `swarm.client_id`.
**Then** the first starts, `GET /swarm/connection` answers `available` false, and
`POST /swarm/authorization` answers 409 `swarm-unavailable`. The second fails the
start of the plugin.

### `PULSE-SC-119`

**Verifies:** `PULSE-FR-112`, `PULSE-FR-113`
**Layer:** integration

**Given** Nina connected at 10:20 and holds no Swarm check-in.
**When** `swarm-sync` runs at 11:30, and Swarm answers a public Swarm check-in at 10:50
and a private one at 11:05.
**Then** Swarm gets one request with `afterTimestamp` of 10:19:59 and
`sort=oldestfirst`. Both Swarm check-ins and the venue record, and `synced_at` is 11:30.

### `PULSE-SC-120`

**Verifies:** `PULSE-FR-112`
**Layer:** integration

**Given** Nina connected at 10:20 on 1 November, and her latest Swarm check-in is at
18:00 on 3 November.
**When** the worker is down until 6 November, Swarm holds 600 later Swarm check-ins,
and one at 09:00 on 1 November.
**Then** the run reads 3 pages from 17:59:59 on 3 November, oldest first, and records 600. The Swarm check-in of 09:00 on 1 November never records. A Swarm answer that
ignores `afterTimestamp` and repeats older items records nothing twice.

### `PULSE-SC-121`

**Verifies:** `PULSE-FR-113`, `PULSE-FR-115`
**Layer:** integration

**When** Swarm answers `401` with `invalid_auth`, then `swarm-sync` runs again.
**Then** the first run sets `needs_reconnect` with "Swarm refused the token", deletes
`swarm.token`, logs one warning with the user and the reason, and returns nil. The
second run sends no request.

### `PULSE-SC-122`

**Verifies:** `PULSE-FR-113`
**Layer:** integration

**When** Swarm answers `503` at 11:30, and `200` at 12:30.
**Then** at 11:30 the row stays `connected` with `failure` "503" and `failed_at`
11:30. At 12:30 `synced_at` is 12:30, and `failure` and `failed_at` are empty.

### `PULSE-SC-123`

**Verifies:** `PULSE-FR-114`, `PULSE-NFR-012`
**Layer:** integration

**When** `swarm-sync` runs for Nina with pulse off, for Nina paused until tomorrow, and
for Beka with no row.
**Then** the run with pulse off and the run of Beka send no request and write nothing.
The paused run syncs.

### `PULSE-SC-124`

**Verifies:** `PULSE-FR-116` to `PULSE-FR-118`
**Layer:** unit

**When** `SwarmCheckinDTO.Model` reads the answer of the probe of 2026-11-29: Palmebi,
`createdAt` 1792786474, `timeZoneOffset` 240, `shout` null, `cc` `GE`, and a second
item with no `city` and no category, and a third with no venue.
**Then** the first has the moment 2026-10-23 20:14 UTC, the offset 240, no shout, the
category "Restaurant", and the place Tbilisi, City of Tbilisi, Georgia, `GE`. The
second has no city and no category. The third is skipped and counted. No request goes
to the place source.

**When** `Store` writes the first item for Nina, then a Palmebi of Beka, then a read
where Swarm renames `4d4b7105d754a06374d81259` to "Restaurants and bars".
**Then** `swarm_categories` holds one row with the id, the code 13065, and the icon,
which both venues reference. After the rename the row reads "Restaurants and bars"
for both, and no second row exists.

### `PULSE-SC-125`

**Verifies:** `PULSE-FR-115`, `PULSE-FR-120`, `PULSE-FR-121`, `PULSE-INV-010`
**Layer:** integration

**Given** Nina is connected and holds 10 Swarm check-ins of March 2024.
**When** `swarm backfill --user <Nina> --from 2024-01-01 --to 2024-12-31` runs, Swarm
answers 300 Swarm check-ins of 2024 in 2 pages, and the second page fails once.
**Then** the requests carry `afterTimestamp` 1704067199 and `beforeTimestamp` 1735689600. The first run records the first page, logs the failure, and fails with the
count. A second run records the rest. The person holds 300 Swarm check-ins of 2024.
`--from` after `--to`, a bad `--user`, and a user with no connection each fail with no
request.

### `PULSE-SC-126`

**Verifies:** `PULSE-FR-119`
**Layer:** integration

**Given** a Swarm check-in at 13:00 on 24 November with the offset -300, at 40.7128,
-74.0060, and a location value of Nina in the same cell on the same local day.
**When** `lookup` runs at 05:05 UTC on 25 November.
**Then** `swarm_lookups` holds the local date 24 November and `America/New_York`. The
weather source gets one request for the cell and the day, and the Swarm check-in and
the value share one `day_weathers` row.

### `PULSE-SC-127`

**Verifies:** `PULSE-FR-119`
**Layer:** integration

**When** `lookup` runs at 23:00 Tbilisi on 24 November over a Swarm check-in of that
day, and over a Swarm check-in of 1 May 2023.
**Then** the first gets no row. The second gets a row with `weather_state` `unknown`,
and no request.

### `PULSE-SC-128`

**Verifies:** `PULSE-FR-122`, `PULSE-FR-123`, `PULSE-FR-127`
**Layer:** manual

**Given** Nina holds 126 Swarm check-ins.
**When** Nina opens Swarm in the deck at https://maroid.localhost.
**Then** the page shows 50 rows, newest first, each with the venue, the category, the
time, the place, the weather, and the shout when present, a link to the next page, and
"Powered by Foursquare" with the weather attribution under the list.

### `PULSE-SC-129`

**Verifies:** `PULSE-FR-124`
**Layer:** unit

**When** `swarmTime` reads 05:00 UTC with the offset 240 in `Asia/Tbilisi`, and 18:00
UTC with the offset -300 in `Asia/Tbilisi`.
**Then** it answers `09:00`, and `22:00 (13:00 local)`.

### `PULSE-SC-130`

**Verifies:** `PULSE-FR-125`
**Layer:** integration

**When** `GET /locations` reads a range with 2 location values and 3 Swarm check-ins,
then a range with 8,000 values and 3,000 Swarm check-ins.
**Then** the first answers 5 items newest first, 3 with `source` `swarm` and the member
`swarm_checkin`. The second answers 422 at `/to`.

### `PULSE-SC-131`

**Verifies:** `PULSE-FR-126`
**Layer:** integration

**When** `GET /events` reads a day with Morning and two Swarm check-ins.
**Then** it answers three items: one `round`, two `swarm_checkin` with the title of the
venue, and `sources` holds `telegram` and `swarm`.

### `PULSE-SC-132`

**Verifies:** `PULSE-NFR-010`
**Layer:** manual

**When** Nina checks in at a venue in Swarm at minute 31 of an hour, with the worker on.
**Then** the Swarm check-in shows on the page Swarm before minute 46 of the next hour,
measured from its time in Swarm to the row after a reload.

### `PULSE-SC-133`

**Verifies:** `PULSE-NFR-011`
**Layer:** unit

**When** the client sends 5 requests in a row with the limiter of the process.
**Then** the fake server receives them at least 1 second apart, 4 seconds or more from
the first to the last.

### `PULSE-SC-134`

**Verifies:** `PULSE-INV-012`
**Layer:** integration

**When** the connect, a sync, a refused sync, and a backfill run with a log handler
that records every line.
**Then** no line, no answer of a route, and no `failure` holds the token, the code, or
the `state`.

### `PULSE-SC-135`

**Verifies:** `PULSE-FR-106`
**Layer:** unit

**When** `RouteURL(ctx, "/swarm/callback")` runs for pulse with `external_url`
`https://hub.maroid.localhost/` and the acting workspace `W`, then with no workspace.
**Then** it answers
`https://hub.maroid.localhost/workspaces/W/plugins/dev.maroid.pulse/api/swarm/callback`,
then `ErrPageAddressAbsent`.

## Retired identifiers

This file has no retired identifier.
