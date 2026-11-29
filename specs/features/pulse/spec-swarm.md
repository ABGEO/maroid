---
id: PULSE
title: The Swarm check-ins of a person
type: spec
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [EXT, CFG, OWN, JOB, CLI, DAT, SEC, LOG, UI, RES, PLG, BLD]
requirements: features/pulse/requirements-swarm.md
---

# Specification: The Swarm check-ins of a person

This file holds the connection, the job `swarm-sync`, the backfill, the client of
Swarm, the change of the job `lookup`, and the deck.
[`spec-swarm-data.md`](spec-swarm-data.md) holds the tables, and
[`spec-swarm-scenarios.md`](spec-swarm-scenarios.md) the scenarios.

## 2. Coverage

| Requirement                      | Where this specification realizes it                                                  |
| -------------------------------- | ------------------------------------------------------------------------------------- |
| `PULSE-FR-106`                   | The connect flow, `PULSE-DD-058`, `PULSE-SC-112`, `PULSE-SC-113`                      |
| `PULSE-FR-107`                   | User scope of the tables and the secrets, `PULSE-SC-114`                              |
| `PULSE-FR-108`                   | `swarm_connections.swarm_user_id`, callback step 5, `PULSE-SC-115`                    |
| `PULSE-FR-109`                   | `GET /swarm/connection`, `SwarmConnection.svelte`, `PULSE-SC-116`                     |
| `PULSE-FR-110`                   | `DELETE /swarm/connection`, `PULSE-DD-063`, `PULSE-SC-117`                            |
| `PULSE-FR-111`                   | `SwarmConfig.Available`, `PULSE-SC-118`                                               |
| `PULSE-FR-112`                   | Sync steps 3 and 4, `PULSE-DD-059`, `PULSE-SC-119`, `PULSE-SC-120`                    |
| `PULSE-FR-113`                   | Sync step 6, `PULSE-DD-060`, `PULSE-SC-121`, `PULSE-SC-122`                           |
| `PULSE-FR-114`                   | Sync step 1, `PULSE-SC-123`                                                           |
| `PULSE-FR-115`                   | Section 4.5, `PULSE-SC-121`, `PULSE-SC-125`                                           |
| `PULSE-FR-116`, `PULSE-FR-117`   | `spec-swarm-data.md`, the conversion, `PULSE-SC-124`                                  |
| `PULSE-FR-118`                   | The wire, `PULSE-DD-062`, `PULSE-SC-124`                                              |
| `PULSE-FR-119`                   | `swarm_lookups`, lookup steps 5 and 6, `PULSE-DD-057`, `PULSE-SC-126`, `PULSE-SC-127` |
| `PULSE-FR-120`, `PULSE-FR-121`   | The command `swarm backfill`, `PULSE-DD-061`, `PULSE-SC-125`                          |
| `PULSE-FR-122` to `PULSE-FR-124` | `GET /swarm/checkins`, the page `/swarm`, `swarmTime`, `PULSE-SC-128`, `PULSE-SC-129` |
| `PULSE-FR-125`                   | `GET /locations`, the map, `PULSE-SC-130`                                             |
| `PULSE-FR-126`                   | `GET /events`, the calendar, `PULSE-SC-131`                                           |
| `PULSE-FR-127`                   | `GET /sources`, `Sources.svelte`, `PULSE-SC-128`                                      |
| `PULSE-NFR-010`                  | `PULSE-DD-059`, `PULSE-SC-132`                                                        |
| `PULSE-NFR-011`                  | The limiter of the client, `PULSE-DD-059`, `PULSE-SC-133`                             |
| `PULSE-NFR-012`                  | Sync step 1, `PULSE-SC-123`                                                           |
| `PULSE-INV-010`                  | `swarm_checkins_swarm_key` of `spec-swarm-data.md`, `PULSE-SC-125`                    |
| `PULSE-INV-011`                  | The scope of `spec-swarm-data.md`, `PULSE-SC-114`                                     |
| `PULSE-INV-012`                  | The secret `swarm.token`, section 4.5, `PULSE-SC-134`                                 |

## 3. Guideline compliance

| Rule                   | Guideline         | How this specification obeys it                                                                                                           |
| ---------------------- | ----------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `DAT-001`, `DAT-009`   | Data              | Five tables in `pulse`, each with `id UUID DEFAULT uuidv7()`.                                                                             |
| `OWN-004` to `OWN-008` | Ownership         | `swarm_categories` is shared and names no person. Every other table is scoped to a user, forces row level security, and no query filters. |
| `OWN-009`              | Ownership         | `swarm-sync` runs for each active user, and reads no workspace.                                                                           |
| `JOB-005` to `JOB-007` | Jobs              | `job.SwarmSync` is a `pluginapi.CronJob`. A failed read of Swarm is no run error.                                                         |
| `CLI-002` to `CLI-006` | Command line      | `cli.SwarmBackfill`, with `PreRunE` for the flags, added through `Commands`.                                                              |
| `EXT-001` to `EXT-007` | External services | `service/swarm-client.go`, `dto/swarm.go`, `errs.ErrSwarmSource`.                                                                         |
| `CFG-005` to `CFG-007` | Configuration     | `SwarmConfig`. The client secret is a value of the installation.                                                                          |
| `PLG-007`              | Plugin model      | The callback address comes from `PluginPages.RouteURL` of the host.                                                                       |
| `BLD-004`              | Build             | `libs/pluginapi` changes, so every plugin builds again.                                                                                   |
| `SEC-008`              | Security          | The `Lax` session cookie carries the return from Swarm. No route is public.                                                               |
| `LOG-008`              | Logging           | No log line holds the Swarm token, the code, or the state.                                                                                |
| `RES-005`, `RES-006`   | REST              | `GET /swarm/checkins` answers a page with a keyset cursor.                                                                                |

## 4. Design

### 4.1 Components

Every path is under `plugins/pulse/` unless it starts with `libs/` or `apps/`.

| Path                                                      | Change | Holds                                                                                                                           |
| --------------------------------------------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------- |
| `libs/pluginapi/page.go`                                  | change | `PluginPages.RouteURL(ctx, pattern string) (string, error)`                                                                     |
| `apps/hub/internal/plugin/host/page.go`                   | change | `boundPages.externalURL`, and `RouteURL` of `PULSE-DD-058`                                                                      |
| `apps/hub/internal/plugin/host/host.go`                   | change | Passes `Config.Server.ExternalURL` to `boundPages`                                                                              |
| `config/config.go`                                        | change | `SwarmConfig` of section 4.3, `SwarmConfig.Available() bool`, and `Config.Swarm`                                                |
| `db/migrations/20261201100000_*`                          | create | The five tables of `spec-swarm-data.md`, `pulse_swarm_lookup_final`, and the triggers                                           |
| `model/swarm.go`                                          | create | `SwarmCategory`, `SwarmConnection`, `ConnectionState`, `SwarmVenue`, `SwarmCheckin`, `SwarmLookup`, `SwarmItem`                 |
| `repository/swarm_connection.go`                          | create | `SwarmConnection.Get`, `Connect`, `SetState`, `Synced`, `Failed`                                                                |
| `repository/swarm_checkin.go`                             | create | `SwarmCheckin.Store` (categories, venues, then Swarm check-ins), `Latest`, `List`, `ListRange`, `HasAny`                        |
| `repository/swarm_lookup.go`                              | create | `SwarmLookup.ListUnadopted`, `Insert`, `ListDue`, `SetWeather`, `FailWeather`                                                   |
| `repository/lookup.go`                                    | change | `set` and `fail` take the table, so `SwarmLookup` shares them                                                                   |
| `dto/swarm.go`                                            | create | The answers of Swarm, and `SwarmCheckinDTO.Model() (model.SwarmCheckin, bool)`                                                  |
| `service/swarm-client.go`                                 | create | `SwarmSource`, `SwarmClient`, `SwarmWindow`                                                                                     |
| `errs/errs.go`                                            | change | `ErrSwarmSource`, `ErrSwarmRefused`, `ErrSwarmUnavailable`, `ErrSwarmAccountDiffers`, `ErrNotConnected`                         |
| `swarm/doc.go`, `swarm/service.go`                        | create | `Service`: `Start`, `Finish`, `Disconnect`, `Sync`, `Backfill`, which the handler, job, and CLI share                           |
| `job/swarm_sync.go`                                       | create | `SwarmSync`, the `pluginapi.CronJob` of section 4.4                                                                             |
| `job/lookup.go`                                           | change | Steps 5 and 6 of `PULSE-DD-057`                                                                                                 |
| `handler/swarm.go`                                        | create | `SwarmHandler`, the five routes of section 4.3, `swarmCheckinResponse`                                                          |
| `handler/location.go`, `handler/event.go`                 | change | The Swarm check-ins of the range, `PULSE-DD-062`                                                                                |
| `handler/source.go`                                       | change | The member `swarm` of `GET /sources`                                                                                            |
| `cli/doc.go`, `cli/swarm.go`                              | create | `SwarmBackfill`, `NewSwarmBackfill(logger, service)`, `Command()`                                                               |
| `main.go`                                                 | change | `PluginSecrets`, `PluginPages`, the client, `Commands`, the job, the routes, the entry `/swarm`. `Meta.Version` becomes `0.3.0` |
| `ui/src/api/types.ts`, `api/index.ts`                     | change | `SwarmConnection`, `SwarmCheckin`, `swarm.connection`, `swarm.start`, `swarm.disconnect`, `swarm.checkins`                      |
| `ui/src/entry.ts`                                         | change | `/swarm`                                                                                                                        |
| `ui/src/lib/text.ts`                                      | change | `sourceLabel('swarm')` reads "Swarm". `swarmTime(item, zone)`, `swarmOutcome(code)`                                             |
| `ui/src/lib/SwarmItem.svelte`, `SwarmConnection.svelte`   | create | One Swarm check-in as `PULSE-FR-123` gives. The panel of Preferences                                                            |
| `ui/src/lib/Sources.svelte`                               | change | The attribution of Swarm when the page shows a Swarm check-in                                                                   |
| `ui/src/pages/settings/Settings.svelte`                   | change | `SwarmConnection` under the turn-on                                                                                             |
| `ui/src/pages/swarm/Swarm.svelte`                         | create | The list of `PULSE-FR-122`                                                                                                      |
| `ui/src/pages/map/Map.svelte`, `calendar/Calendar.svelte` | change | The layer and the source "Swarm", with `SwarmItem` in the details and the dialog                                                |
| `ui/src/lib/map.ts`                                       | change | One group layer for every source, as `PULSE-DD-064` gives                                                                       |

### 4.2 Data model

[`spec-swarm-data.md`](spec-swarm-data.md) holds the five tables, their constraints,
and their triggers.

### 4.3 Declarations

**HTTP routes.** The prefix is that of `spec.md` section 4.3. `api.yaml` holds the
bodies.

| Method   | Path                   | Access         | Change                                                   | Realizes                         |
| -------- | ---------------------- | -------------- | -------------------------------------------------------- | -------------------------------- |
| `GET`    | `/swarm/connection`    | `checkins.use` | create: the state of the connection                      | `PULSE-FR-109`, `PULSE-FR-111`   |
| `POST`   | `/swarm/authorization` | `checkins.use` | create: a state, and the address of Swarm to open        | `PULSE-FR-106`                   |
| `GET`    | `/swarm/callback`      | `checkins.use` | create: the return from Swarm, a `302` to Preferences    | `PULSE-FR-106` to `PULSE-FR-108` |
| `DELETE` | `/swarm/connection`    | `checkins.use` | create: the disconnect                                   | `PULSE-FR-110`                   |
| `GET`    | `/swarm/checkins`      | `checkins.use` | create: a page of Swarm check-ins, newest first          | `PULSE-FR-122` to `PULSE-FR-124` |
| `GET`    | `/locations`           | `checkins.use` | change: the Swarm check-ins of the range, source `swarm` | `PULSE-FR-125`                   |
| `GET`    | `/events`              | `events.read`  | change: an event `swarm_checkin` for each Swarm check-in | `PULSE-FR-126`                   |
| `GET`    | `/sources`             | `checkins.use` | change: the member `swarm`                               | `PULSE-FR-127`                   |

**Cron jobs.**

| Identifier   | Schedule     | Acts for  | Behavior                                        | Realizes                                          |
| ------------ | ------------ | --------- | ----------------------------------------------- | ------------------------------------------------- |
| `swarm-sync` | `30 * * * *` | Each user | Records the new Swarm check-ins of the person   | `PULSE-FR-112` to `PULSE-FR-115`, `PULSE-NFR-010` |
| `lookup`     | `5 * * * *`  | Each user | change: adopts and looks up the Swarm check-ins | `PULSE-FR-119`                                    |

**CLI commands.** Under the group that the hub mounts for pulse (`CLI-005`).

| Command          | Flags                                                                   | Does                                                              | Realizes                       |
| ---------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------- | ------------------------------ |
| `swarm backfill` | `--user` (UUID), `--from` and `--to` (`YYYY-MM-DD`, UTC), each required | Records the Swarm check-ins of the UTC days, and prints the count | `PULSE-FR-120`, `PULSE-FR-121` |

**Pages.**

| Path     | Entry | Shows                             | Realizes                         |
| -------- | ----- | --------------------------------- | -------------------------------- |
| `/swarm` | Swarm | The Swarm check-ins of the person | `PULSE-FR-122` to `PULSE-FR-124` |

**Configuration scheme.** Under the entry of `pulse.so` in `config.yaml`.

| Key                     | Type     | Default                      | Secret | Realizes       |
| ----------------------- | -------- | ---------------------------- | ------ | -------------- |
| `swarm.client_id`       | string   | empty                        | no     | `PULSE-FR-111` |
| `swarm.client_secret`   | string   | empty                        | yes    | `PULSE-FR-111` |
| `swarm.api_url`         | URL      | `https://api.foursquare.com` | no     | `PULSE-FR-112` |
| `swarm.auth_url`        | URL      | `https://foursquare.com`     | no     | `PULSE-FR-106` |
| `swarm.version`         | string   | `20261129`, `^\d{8}$`        | no     | `PULSE-FR-112` |
| `swarm.attribution`     | string   | `Powered by Foursquare`      | no     | `PULSE-FR-127` |
| `swarm.attribution_url` | URL      | `https://foursquare.com`     | no     | `PULSE-FR-127` |
| `swarm.timeout`         | duration | `10s`, at most `30s`         | no     | `PULSE-FR-113` |

`client_id` and `client_secret` are both set or both empty. One of the two alone fails
the start of the plugin. `Available` answers true when both are set.

**Plugin secrets.** Scope `user` (`PULSE-FR-107`): `swarm.token` holds the Swarm token
with no expiry, and `swarm.state` the `state` of one connect for 10 minutes.

### 4.4 Flow

```mermaid
sequenceDiagram
    participant P as Preferences
    participant H as pulse
    participant S as Swarm
    P->>H: POST /swarm/authorization
    H->>H: PutUntil swarm.state, RouteURL /swarm/callback
    H-->>P: url
    P->>S: open url, Nina allows Maroid
    S-->>P: 302 to /swarm/callback?code&state
    P->>H: GET /swarm/callback, with the session cookie
    H->>S: GET oauth2/access_token, then GET users/self
    H->>H: the row, then Put swarm.token
    H-->>P: 302 to /preferences?swarm=connected
```

**The connect.** `POST /swarm/authorization`:

1. `Available` false: 409 `swarm-unavailable`.
2. `state` is 32 random bytes in `base64url`. `PutUntil(user, swarm.state, state, now + 10m)`.
3. `redirect = RouteURL(ctx, "/swarm/callback")`. The answer is
   `{auth_url}/oauth2/authenticate?client_id&response_type=code&redirect_uri&state`.

**The callback.** `GET /swarm/callback` answers `302` to `PageURL(ctx, "/preferences")`
with the query `swarm=<outcome>`. Each step that fails stops with its outcome.

1. `Get(user, swarm.state)`, then `Delete` it. Absent, or not equal in constant time
   to the query `state`: `invalid`. The query holds `error`: `refused`.
2. `Exchange(ctx, code, redirect)`, with the same `redirect`, answers the Swarm token.
3. `Self(ctx, token)` answers the Swarm user id. A failure of step 2 or 3: `failed`.
4. `SwarmConnection.Get`. A row with another `swarm_user_id`: `account_differs`, and no
   write (`PULSE-FR-108`).
5. `Put(user, swarm.token, token)`, then `Connect`: an insert with `connected_at = now`,
   or the state `connected` with no failure on the row. A failed `Connect` deletes the
   secret: `failed`. Success: `connected`.

**The sync.** `job.SwarmSync.Run(ctx)` calls `swarm.Service.Sync(ctx, now)`.

1. Read `settings` and the connection. Pulse off, or no `connected` row: return with no
   write and no request (`PULSE-FR-114`, `PULSE-NFR-012`).
2. `Get(user, swarm.token)`. `ErrSecretAbsent`: step 6.
3. `after` is the later of `connected_at` and `SwarmCheckin.Latest`, less 1 second.
4. Pages of 250 with `afterTimestamp = after` and `sort = oldestfirst`, offset 0, 250,
   and on, at most 20 pages. The client keeps the items whose `createdAt` is after
   `after`. Each page stores in one transaction: `Store` upserts each venue, then
   inserts each Swarm check-in with `ON CONFLICT ON CONSTRAINT swarm_checkins_swarm_key
DO NOTHING`. A page of fewer than 250 items ends the read.
5. Success: `Synced(now)` sets `synced_at`, and clears `failed_at` and `failure`.
6. `errs.ErrSwarmRefused`, or no token: `SetState(needs_reconnect)` with the failure
   "Swarm refused the token", then `Delete(user, swarm.token)`.
7. Another failure of Swarm: `Failed(now, reason)`. The pages of step 4 stay. Only a
   failure of the database returns an error (`JOB-007`).

**The backfill.** `swarm backfill --user U --from F --to T`:

1. `PreRunE`: `U` is a UUID, `F` and `T` are dates, `F` is not after `T`.
2. `RunE` acts for `U` (`ContextWithActingUser`). No connection, or not `connected`:
   `errs.ErrNotConnected`, and no request.
3. Pages as sync step 4, with `afterTimestamp = F 00:00 UTC - 1s` and
   `beforeTimestamp = T + 1 day 00:00 UTC`, with no limit of pages.
4. The first failure stops the command with the error and the count so far. A refused
   token changes the connection as sync step 6 does (`PULSE-FR-121`). Success prints
   `Recorded N Swarm check-ins of F to T (M read).`

**The lookup.** `spec-place.md` section 4.4 gains two steps, after step 4:

5. **Adopt Swarm check-ins.** `SwarmLookup.ListUnadopted(ctx, 500)` answers the Swarm
   check-ins with no row in `swarm_lookups`, oldest first, with the venue. For each:
   `local_date` is the date of `occurred_at + offset_minutes`, and `day_end` is the
   midnight that follows it at that offset. `day_end > now`: skip. Otherwise insert the
   cell of the venue, `zone = finder.Zone(lat, lng)`, the local date, and
   `weather_state` `pending`, or `unknown` when `now - day_end > 90 days`.
6. **Swarm day weathers.** `SwarmLookup.ListDue(ctx, now, 100)`, as step 4 of
   `spec-place.md`, with `DayWeather.GetByCellDay`, `WeatherSource.Day`, and
   `FailWeather` on `swarm_lookups`.

**The client.** `SwarmClient` holds one `rate.Limiter` of 1 request per second for
the process, which each request waits on (`PULSE-NFR-011`).

| Method                          | Request                                                                                                                         |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `Exchange(ctx, code, redirect)` | `GET {auth_url}/oauth2/access_token` with `client_id`, `client_secret`, `grant_type=authorization_code`, `redirect_uri`, `code` |
| `Self(ctx, token)`              | `GET {api_url}/v2/users/self?v={version}`                                                                                       |
| `Checkins(ctx, token, window)`  | `GET {api_url}/v2/users/self/checkins?v&limit=250&offset&sort=oldestfirst&afterTimestamp&beforeTimestamp`                       |

A request to `api_url` carries `Authorization: Bearer <token>`. A 401 with
`meta.errorType` `invalid_auth` answers `errs.ErrSwarmRefused`. Another status that is
not 200 answers `errs.ErrSwarmSource` with the status and `meta.errorType`.

**The conversion.** `createdAt` is a Unix second, in UTC. `timeZoneOffset` is minutes.
An empty `shout` stores `NULL`. The category is the one with `primary` true, else
none: its `id`, `categoryCode`, `name`, `pluralName`, `shortName`, and `icon`.
`location.city`, `state`, `country`, and `cc` in upper case fill the venue. An item
with no venue, or a venue with no coordinate, is skipped and counted.

**The wire.** `swarmCheckinResponse` serves the list, the member `swarm_checkin` of a
location, and the member `swarm_checkin` of an event:

| Member           | Holds                                                                   |
| ---------------- | ----------------------------------------------------------------------- |
| `id`             | The identifier of the Swarm check-in in pulse                           |
| `occurred_at`    | The moment, in UTC                                                      |
| `offset_minutes` | The offset of the local time at the venue                               |
| `shout`          | Absent when empty                                                       |
| `venue`          | `name`, `category` when known, `latitude`, `longitude`                  |
| `place`          | `known` with `city`, `region`, `country`, `country_code`, or `no_place` |
| `weather`        | As `DayWeather`. No row in `swarm_lookups` reads `not_yet`              |

A location of a Swarm check-in has `source` `swarm`, the coordinate and the place and
the weather of the venue, and no `round_id`. An event has `type` `swarm_checkin`,
`source` `swarm`, `starts_at` the moment, and `title` the name of the venue.
`GET /locations` reads 10,001 values, then at most `10,001 - n` Swarm check-ins, and
answers 422 when the two hold more than 10,000 (`PULSE-FR-072`).

**The deck.**

| Where       | Shows                                                                                                                                                                                                                                                                          |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Preferences | `SwarmConnection`: not available, "Connect Swarm", "Connected" with the last sync and the last failure, or "Reconnect Swarm" with the reason. "Disconnect" asks once in a dialog. The query `swarm` shows one message of `swarmOutcome`, then `history.replaceState` drops it. |
| `/swarm`    | 50 `SwarmItem` rows a page, with the links `next` and `prev`, and `Sources` under the list                                                                                                                                                                                     |
| `/map`      | The layer "Swarm". A press shows `SwarmItem` and the coordinate                                                                                                                                                                                                                |
| `/calendar` | The source "Swarm". The event reads "Palmebi". A press opens the dialog with `SwarmItem`                                                                                                                                                                                       |

`swarmTime(item, zone)` formats `occurred_at` in the zone of the person. When the
offset of that zone at the moment differs from `offset_minutes`, it adds the local
time at the venue: `22:00 (13:00 local)` (`PULSE-FR-124`).

### 4.5 Errors

| Condition                                       | Behavior                                                           |
| ----------------------------------------------- | ------------------------------------------------------------------ |
| `POST /swarm/authorization` with no credentials | 409 `/problems/dev.maroid.pulse/swarm-unavailable`                 |
| The callback with no session                    | The hub answers 401. Nothing changes                               |
| Each failed step of the callback                | `302` with its outcome. A warning names the step, never the code   |
| Swarm answers 401 `invalid_auth`                | `needs_reconnect`, the token deleted, a warning                    |
| Swarm answers another error, or a timeout       | `Failed(now, reason)`, a warning. The connection stays `connected` |
| An item with no venue or no coordinate          | Skipped. The run logs the count at the level `info`                |
| A read or a write of the database fails         | The run or the command answers the error                           |

A warning names the user, the job or the route, and the reason as `error` (`LOG-005`),
with `component` `worker` and `worker` `swarm-sync` in the job. No log line and no
`failure` holds the token, the code, the state, a body, or a coordinate (`LOG-008`).

## 5. Design decisions

### `PULSE-DD-056`

**Realizes:** `PULSE-FR-116`, `PULSE-FR-117`, `PULSE-INV-010`
**Decision:** `swarm_connections`, `swarm_venues`, and `swarm_checkins` hold the Swarm
data of a person. `swarm_categories` is shared, keyed by the Swarm id, and a venue
references it. A Swarm check-in never changes. A venue and a category take the latest
read.
**Rationale:** A category is an entity of Swarm with an id, a code, a plural, and an
icon, and it names no person, as `employers` of the pension plugin does. The probe
found 60 categories in 126 Swarm check-ins. The id keeps a later count by category
right after Swarm renames one. A venue stays personal: a shared venue tells where
another person was.
**Alternatives:** The name as text on the venue: a rename splits a count. A category
table for each person: the same 60 rows again for each person. A value of
`question_values`: a Swarm check-in answers no question (`PULSE-DD-012`).

### `PULSE-DD-057`

**Realizes:** `PULSE-FR-119`
**Decision:** `swarm_lookups` holds the weather half of a lookup and shares
`day_weathers`. The job `lookup` adopts and looks up both kinds. The local day comes
from `offset_minutes`, the zone of the request from the finder.
**Rationale:** One cell and one day cost one request, for a value or a Swarm check-in
(`PULSE-NFR-005`). `location_lookups` and its triggers stay as they are.
**Alternatives:** A `checkin_id` on `location_lookups`: an empty place half and a new
state in a merged table. Columns on `swarm_checkins`: a retry state on a frozen row.

### `PULSE-DD-058`

**Realizes:** `PULSE-FR-106`, `PULSE-FR-107`
**Decision:** Pulse hosts `GET /swarm/callback`. `PluginPages.RouteURL(ctx, pattern)`
answers `<server.external_url>/workspaces/<acting workspace>/plugins/<id>/api<pattern>`,
or `ErrPageAddressAbsent` with no acting workspace (`ADR-0031`). `state` lives 10 minutes in a user
secret and serves once.
**Rationale:** The `Lax` session cookie reaches the callback, so no route is public.
Swarm accepts any path under the registered host. The hub knows its own address.
**Alternatives:** `swarm.hub_url` in the pulse configuration: one value written twice.
A callback on a deck page: the code passes through the remote.

### `PULSE-DD-059`

**Realizes:** `PULSE-FR-112`, `PULSE-NFR-010`, `PULSE-NFR-011`
**Decision:** `swarm-sync` runs at minute 30. It reads oldest first after the later of
the first connection and the latest Swarm check-in, at most 20 pages a run, and keeps
only the items after `after`. One request a second serves the process.
**Rationale:** A Swarm check-in waits at most 60 minutes and a run, inside 75. Oldest
first moves `after` with each page, so a stopped run loses nothing. `afterTimestamp` is
undocumented. The probe of 2026-11-29 shows it works, and the filter of the client
keeps the sync correct without it. Swarm allows 500 requests an hour.
**Alternatives:** Newest first until a known id: a run that stops leaves a gap.

### `PULSE-DD-060`

**Realizes:** `PULSE-FR-109`, `PULSE-FR-113`
**Decision:** A 401 with `invalid_auth` deletes the Swarm token and sets
`needs_reconnect`. Another failure sets `failed_at` and `failure`, and a success
clears them.
**Rationale:** The probe shows `invalid_auth` for a token Swarm refused. The deck shows
a failure only while the latest run failed.
**Alternatives:** A failure that outlives a success: an old reason confuses the person.

### `PULSE-DD-061`

**Realizes:** `PULSE-FR-120`, `PULSE-FR-121`
**Decision:** The backfill reads with `afterTimestamp` and `beforeTimestamp` around the
UTC days, oldest first, one transaction a page, and stops at the first failure.
**Rationale:** The probe shows both filters work. A year of 1,500 Swarm check-ins is 6
requests. A second run completes the first (`PULSE-INV-010`).
**Alternatives:** An offset from the newest: a period of 2023 reads each later page.

### `PULSE-DD-062`

**Realizes:** `PULSE-FR-118`, `PULSE-FR-123` to `PULSE-FR-126`
**Decision:** One object `SwarmCheckin` serves the list, the map, and the calendar.
Its place is `known` when the venue names one part, else `no_place`. The moment
travels in UTC with `offset_minutes`.
**Rationale:** Three pages draw one `SwarmItem`. The deck places the moment in the zone
of the person and builds the local time from the offset.
**Alternatives:** The local time as a string: the calendar cannot place it.

### `PULSE-DD-063`

**Realizes:** `PULSE-FR-108`, `PULSE-FR-110`
**Decision:** A disconnect deletes the Swarm token and sets `disconnected`. The row
keeps `swarm_user_id` and `connected_at`.
**Rationale:** The row refuses a reconnect with another account, and a reconnect reads
the gap after the latest Swarm check-in.
**Alternatives:** Delete the row: a second account mixes two histories.

### `PULSE-DD-064`

**Realizes:** `PULSE-FR-076`, `PULSE-FR-125`
**Decision:** The map holds one group layer for every source. A hidden source takes its
markers out of the layer, and a shown source puts them back. Step 4 of section 4.4 of
`spec-map.md` gives the same order.
**Rationale:** A group holds the values whose markers overlap on the screen. With a
group layer for each source, the 3 location values at home hid the group of 32 Swarm
check-ins at the same point.
**Alternatives:** A group layer for each source with an offset: the groups still split
the values of one point.

## 7. Build plan

| #   | Step                                                                                                              | Realizes                                                         | Done |
| --- | ----------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- | ---- |
| 1   | `PluginPages.RouteURL` in `libs/pluginapi` and the hub, with `PULSE-SC-135` first; build every plugin (`BLD-004`) | `PULSE-FR-106`                                                   | [x]  |
| 2   | `SwarmConfig`, with `PULSE-SC-118` first                                                                          | `PULSE-FR-111`                                                   | [x]  |
| 3   | The migration, the models, the repositories, with `PULSE-SC-114` and `PULSE-SC-125` first                         | `PULSE-FR-116`, `PULSE-FR-117`, `PULSE-INV-010`, `PULSE-INV-011` | [x]  |
| 4   | The client and its DTO, with `PULSE-SC-121` and `PULSE-SC-133` first                                              | `PULSE-NFR-011`                                                  | [x]  |
| 5   | `swarm.Service` connect and the four connection routes, with `PULSE-SC-112` to `PULSE-SC-117` first               | `PULSE-FR-106` to `PULSE-FR-110`                                 | [x]  |
| 6   | `Sync`, `swarm-sync`, with `PULSE-SC-119` to `PULSE-SC-124` first                                                 | `PULSE-FR-112` to `PULSE-FR-117`, `PULSE-NFR-012`                | [x]  |
| 7   | The backfill command, with `PULSE-SC-125` first                                                                   | `PULSE-FR-120`, `PULSE-FR-121`                                   | [x]  |
| 8   | Lookup steps 5 and 6, with `PULSE-SC-126` and `PULSE-SC-127` first                                                | `PULSE-FR-119`                                                   | [x]  |
| 9   | `GET /swarm/checkins`, `/locations`, `/events`, `/sources`, `api.yaml`                                            | `PULSE-FR-122` to `PULSE-FR-127`                                 | [x]  |
| 10  | The deck: Preferences, `/swarm`, the map, the calendar                                                            | `PULSE-FR-106`, `PULSE-FR-109`, `PULSE-FR-122` to `PULSE-FR-127` | [x]  |
| 11  | The build of the remote and the `.so` with `GOWORK=off`, then `PULSE-SC-128` to `PULSE-SC-132`                    | `PULSE-NFR-010`                                                  | [ ]  |

## Retired identifiers

This file has no retired identifier.
