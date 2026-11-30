---
id: PULSE
title: The flights of a person
type: spec
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [EXT, CFG, OWN, JOB, DAT, SEC, LOG, UI, RES, API]
requirements: features/pulse/requirements-jetlovers.md
---

# Specification: The flights of a person

This file holds the connection, the job `jetlovers-sync`, the client of JetLovers, and
the deck. [`spec-jetlovers-data.md`](spec-jetlovers-data.md) holds the tables, and
[`spec-jetlovers-scenarios.md`](spec-jetlovers-scenarios.md) the scenarios.

## 2. Coverage

| Requirement                      | Where this specification realizes it                                                 |
| -------------------------------- | ------------------------------------------------------------------------------------ |
| `PULSE-FR-128`                   | `PUT /jetlovers/connection`, `PULSE-DD-066`, `PULSE-SC-136`, `PULSE-SC-137`          |
| `PULSE-FR-129`                   | The connection, `PULSE-DD-068`, `PULSE-SC-138` to `PULSE-SC-140`                     |
| `PULSE-FR-130`                   | Sync steps 1 to 4, `PULSE-DD-067`, `PULSE-SC-141`                                    |
| `PULSE-FR-132`                   | Sync step 6, `PULSE-DD-068`, `PULSE-SC-142`                                          |
| `PULSE-FR-133`                   | Sync step 1, section 4.5, `PULSE-SC-142`, `PULSE-SC-143`                             |
| `PULSE-FR-134` to `PULSE-FR-137` | `spec-jetlovers-data.md`, the conversion, `PULSE-SC-144`                             |
| `PULSE-FR-138`                   | `flown_on`, the wire, `PULSE-DD-071`, `PULSE-SC-146`                                 |
| `PULSE-FR-139`, `PULSE-FR-140`   | `GET /jetlovers/flights`, `/flights`, `PULSE-DD-069`, `PULSE-SC-147`, `PULSE-SC-148` |
| `PULSE-FR-141` to `PULSE-FR-144` | `GET /locations`, the map, `PULSE-DD-070`, `PULSE-SC-149` to `PULSE-SC-151`          |
| `PULSE-FR-145`, `PULSE-FR-146`   | `GET /events`, the calendar, `PULSE-DD-071`, `PULSE-SC-152`, `PULSE-SC-153`          |
| `PULSE-FR-147`                   | `GET /sources`, `Sources.svelte`, `PULSE-SC-154`                                     |
| `PULSE-NFR-013`                  | `PULSE-DD-067`, `PULSE-SC-155`                                                       |
| `PULSE-NFR-015`                  | The limiter of the client, `PULSE-SC-156`                                            |
| `PULSE-NFR-016`                  | Sync step 1, `PULSE-SC-143`                                                          |
| `PULSE-INV-013`                  | `jetlovers_flights_jetlovers_key`, the triggers, `PULSE-SC-141`, `PULSE-SC-145`      |
| `PULSE-INV-014`                  | The keys of `spec-jetlovers-data.md`, `PULSE-DD-065`, `PULSE-SC-144`                 |
| `PULSE-INV-015`                  | The scope of `spec-jetlovers-data.md`, `PULSE-SC-138`                                |
| `PULSE-INV-016`                  | `PULSE-DD-066`, section 4.5, `PULSE-SC-157`                                          |
| `PULSE-INV-017`                  | The secret `jetlovers.token`, section 4.5, `PULSE-SC-157`                            |

Questions 8 to 10 of the requirements stay unverified. `PULSE-SC-158` checks them on
the first live connect.

## 3. Guideline compliance

| Rule                   | Guideline         | How this specification obeys it                                                                                 |
| ---------------------- | ----------------- | --------------------------------------------------------------------------------------------------------------- |
| `DAT-001`, `DAT-009`   | Data              | Five tables in `pulse`, each with `id UUID DEFAULT uuidv7()`.                                                   |
| `OWN-004` to `OWN-008` | Ownership         | The airlines and the aircraft are shared and name no person. The other three are scoped, and no query filters.  |
| `OWN-009`              | Ownership         | `jetlovers-sync` runs for each active user, and reads no workspace.                                             |
| `JOB-005` to `JOB-007` | Jobs              | `job.JetLoversSync` is a `pluginapi.CronJob`. A failed read of JetLovers is no run error.                       |
| `EXT-001` to `EXT-007` | External services | `service/jetlovers-client.go`, `dto/jetlovers.go`, `errs.ErrJetLoversSource`.                                   |
| `CFG-005` to `CFG-007` | Configuration     | `JetLoversConfig`. The address of JetLovers is a value of the installation.                                     |
| `API-007`              | HTTP API          | The connect is a `PUT`, which the idempotency store skips, so no digest of the password stays (`PULSE-DD-066`). |
| `SEC-013`              | Security          | Every route needs `checkins.use`, as the Swarm routes do. `GET /events` keeps `events.read`.                    |
| `LOG-008`              | Logging           | No log line holds the password, the token, or a body.                                                           |
| `RES-005`, `RES-006`   | REST              | `GET /jetlovers/flights` answers a page with a keyset cursor.                                                   |
| `UI-005`               | Web UI            | `/flights` is a new route of the pulse remote and a navigation entry.                                           |

## 4. Design

### 4.1 Components

Every path is under `plugins/pulse/`.

| Path                                                         | Change | Holds                                                                                                                  |
| ------------------------------------------------------------ | ------ | ---------------------------------------------------------------------------------------------------------------------- |
| `config/config.go`                                           | change | `JetLoversConfig` of section 4.3, and `Config.JetLovers`                                                               |
| `db/migrations/20261202100000_tables_jetlovers_create.*`     | create | The five tables of `spec-jetlovers-data.md`, `pulse_jetlovers_connection_fixed`, and the triggers                      |
| `model/swarm.go`                                             | change | The comment of `ConnectionState` names a connection of either source                                                   |
| `model/jetlovers.go`                                         | create | `JetLoversConnection`, `JetLoversAirline`, `JetLoversAircraft`, `JetLoversAirport`, `JetLoversFlight`, `JetLoversItem` |
| `repository/jetlovers_connection.go`                         | create | `JetLoversConnection.Get`, `Connect`, `SetState`, `Synced`, `Failed`                                                   |
| `repository/jetlovers_flight.go`                             | create | `JetLoversFlight.Store`, `List`, `ListRange`, `HasAny`                                                                 |
| `dto/jetlovers.go`                                           | create | The answers of JetLovers, and `JetLoversFlightDTO.Model() (model.JetLoversFlight, bool)`                               |
| `service/jetlovers-client.go`                                | create | `JetLoversSource`, `JetLoversClient`, `JetLoversPage`                                                                  |
| `errs/errs.go`                                               | change | `ErrJetLoversSource`, `ErrJetLoversRefused`, `ErrJetLoversAccountDiffers`                                              |
| `jetlovers/doc.go`, `service.go`, `sync.go`                  | create | `Service`: `Connection`, `Connect`, `Disconnect`, `Sync`, which the handler and the job share                          |
| `job/jetlovers_sync.go`                                      | create | `JetLoversSync`, the `pluginapi.CronJob` of section 4.4                                                                |
| `handler/jetlovers.go`                                       | create | `JetLoversHandler`, the four routes of section 4.3, `flightResponse`                                                   |
| `handler/location.go`, `handler/event.go`                    | change | The flights of the range, `PULSE-DD-070`, `PULSE-DD-071`                                                               |
| `handler/source.go`                                          | change | The member `jetlovers` of `GET /sources`                                                                               |
| `pulsetest/jetlovers.go`                                     | create | A fake JetLovers server that records each request                                                                      |
| `main.go`                                                    | change | The client, the service, the job, the routes, the entry `/flights`. `Meta.Version` becomes `0.4.0`                     |
| `ui/src/api/types.ts`, `api/index.ts`                        | change | `JetLoversConnection`, `Flight`, `FlightEvent`, `LocationList.flights`, `Sources.jetlovers`, `jetlovers.*`             |
| `ui/src/entry.ts`                                            | change | `/flights`                                                                                                             |
| `ui/src/lib/text.ts`                                         | change | `sourceLabel('jetlovers')` reads "Flights". `flightDesignator`, `flightTitle`, `flightLabels`, `jetloversProblem`      |
| `ui/src/lib/geo.ts`                                          | create | `greatCircle(from, to, segments)`                                                                                      |
| `ui/src/lib/FlightItem.svelte`, `JetLoversConnection.svelte` | create | One flight as `PULSE-FR-140` gives. The panel of Preferences                                                           |
| `ui/src/lib/map.ts`                                          | change | `LocationMap.fill` takes the flights: one layer of lines and airports, `PULSE-DD-070`                                  |
| `ui/src/lib/calendar.ts`                                     | change | An event with `allDay`, and the all-day row only when the view holds one                                               |
| `ui/src/lib/Sources.svelte`                                  | change | The attribution of JetLovers when the page shows a flight                                                              |
| `ui/src/pages/settings/Settings.svelte`                      | change | `JetLoversConnection` under `SwarmConnection`                                                                          |
| `ui/src/pages/flights/Flights.svelte`                        | create | The list of `PULSE-FR-139`                                                                                             |
| `ui/src/pages/map/Map.svelte`, `calendar/Calendar.svelte`    | change | The layer and the source "Flights", with `FlightItem` in the details and the dialog                                    |

### 4.2 Data model

[`spec-jetlovers-data.md`](spec-jetlovers-data.md) holds the five tables, their
constraints, and their triggers.

### 4.3 Declarations

**HTTP routes.** The prefix is that of `spec.md` section 4.3. `api.yaml` holds the
bodies.

| Method   | Path                    | Access         | Change                                                 | Realizes                         |
| -------- | ----------------------- | -------------- | ------------------------------------------------------ | -------------------------------- |
| `GET`    | `/jetlovers/connection` | `checkins.use` | create: the state of the connection                    | `PULSE-FR-129`                   |
| `PUT`    | `/jetlovers/connection` | `checkins.use` | create: the sign in with the email and the password    | `PULSE-FR-128`, `PULSE-FR-129`   |
| `DELETE` | `/jetlovers/connection` | `checkins.use` | create: the disconnect                                 | `PULSE-FR-129`                   |
| `GET`    | `/jetlovers/flights`    | `checkins.use` | create: a page of flights, the latest date first       | `PULSE-FR-139`, `PULSE-FR-140`   |
| `GET`    | `/locations`            | `checkins.use` | change: the member `flights`, the flights of the range | `PULSE-FR-141` to `PULSE-FR-144` |
| `GET`    | `/events`               | `events.read`  | change: an event `flight` for each flight              | `PULSE-FR-145`, `PULSE-FR-146`   |
| `GET`    | `/sources`              | `checkins.use` | change: the member `jetlovers`                         | `PULSE-FR-147`                   |

**Cron jobs.**

| Identifier       | Schedule     | Acts for  | Behavior                                 | Realizes                                          |
| ---------------- | ------------ | --------- | ---------------------------------------- | ------------------------------------------------- |
| `jetlovers-sync` | `15 3 * * *` | Each user | Reads every flight, records the new ones | `PULSE-FR-130` to `PULSE-FR-133`, `PULSE-NFR-013` |

**Pages.**

| Path       | Entry   | Shows                     | Realizes                       |
| ---------- | ------- | ------------------------- | ------------------------------ |
| `/flights` | Flights | The flights of the person | `PULSE-FR-139`, `PULSE-FR-140` |

**Configuration scheme.** Under the entry of `pulse.so` in `config.yaml`.

| Key                         | Type     | Default                     | Secret | Realizes       |
| --------------------------- | -------- | --------------------------- | ------ | -------------- |
| `jetlovers.api_url`         | URL      | `https://api.jetlovers.com` | no     | `PULSE-FR-128` |
| `jetlovers.attribution`     | string   | `Data from JetLovers`       | no     | `PULSE-FR-147` |
| `jetlovers.attribution_url` | URL      | `https://www.jetlovers.com` | no     | `PULSE-FR-147` |
| `jetlovers.timeout`         | duration | `10s`, at most `30s`        | no     | `PULSE-FR-132` |

**Plugin secrets.** Scope `user`: `jetlovers.token` holds the JetLovers token with no
expiry. No secret holds the password (`PULSE-INV-016`).

### 4.4 Flow

```mermaid
sequenceDiagram
    participant P as Preferences
    participant H as pulse
    participant J as JetLovers
    P->>H: PUT /jetlovers/connection {email, password}
    H->>J: POST /login/email
    J-->>H: token, user.id
    H->>H: the row, then Put jetlovers.token
    H-->>P: 200 connected
    Note over H,J: 03:15 each day, for each user
    H->>J: GET /users/{id}/flights?page=1..n
    H->>H: Store each page
```

**The connect.** `PUT /jetlovers/connection` with `{email, password}`:

1. `email` holds 3 to 254 characters with an `@`, and `password` 1 to 200 characters.
   Otherwise 422 `validation-failed`, and no request.
2. `SignIn(ctx, email, password)` answers the JetLovers token and the JetLovers user
   id. `errs.ErrJetLoversRefused`: 422 `jetlovers-refused`. `errs.ErrJetLoversSource`:
   502 `jetlovers-failed`. Nothing is written.
3. `JetLoversConnection.Get`. A row with another `jetlovers_user_id`: `SignOut(token)`,
   then 409 `jetlovers-account-differs`, and no write.
4. `Put(user, jetlovers.token, token)`, then `Connect`: an insert with
   `connected_at = now`, or the state `connected` with no failure on the row of the
   same account. A failed `Connect` deletes the secret and calls `SignOut`: 500.
5. 200 with the connection, as `GET` answers it.

**The disconnect.** `DELETE /jetlovers/connection` reads the token, deletes the secret,
sets `disconnected`, then calls `SignOut(token)`. A failed `SignOut` logs a warning and
still answers 204. A person with no connection gets 204.

**The sync.** `job.JetLoversSync.Run(ctx)` calls `jetlovers.Service.Sync(ctx, logger)`.

1. Read `settings` and the connection. Pulse off, or no `connected` row: return with no
   write and no request (`PULSE-FR-133`, `PULSE-NFR-016`). A pause syncs.
2. `Get(user, jetlovers.token)`. `ErrSecretAbsent`: step 6.
3. Pages `1` to `total_pages` of `Flights(ctx, token, jetlovers_user_id, page)`, at
   most 250 pages (5,000 flights). A page with no item ends the read.
4. Each page stores in one transaction through `JetLoversFlight.Store`
   (`spec-jetlovers-data.md`). A flight that pulse holds writes nothing.
5. Success: `Synced(now)` sets `synced_at`, and clears `failed_at` and `failure`.
6. `errs.ErrJetLoversRefused`, or no token: `SetState(needs_reconnect)` with the failure
   "JetLovers refused the token", then `Delete(user, jetlovers.token)`.
7. Another failure of JetLovers: `Failed(now, reason)`. The stored pages stay. Only a
   failure of the database returns an error (`JOB-007`).

**The client.** `JetLoversClient` holds one `rate.Limiter` of 1 request per second for
the process, which each request waits on (`PULSE-NFR-015`). A request to
`/users/...` carries `Authorization: <token>` with no scheme, as the site of JetLovers
sends it.

| Method                              | Request                                                               | Refusal  |
| ----------------------------------- | --------------------------------------------------------------------- | -------- |
| `SignIn(ctx, email, password)`      | `POST {api_url}/login/email`, JSON `{email, password}`                | 401, 422 |
| `SignOut(ctx, token)`               | `DELETE {api_url}/login`                                              | none     |
| `Flights(ctx, token, userID, page)` | `GET {api_url}/users/{userID}/flights?page&order_by=dt&order_dir=asc` | 403      |

A refusal answers `errs.ErrJetLoversRefused`. Another status that is not 200, or a body
that is not the JSON of the table, answers `errs.ErrJetLoversSource` with the status.
`SignIn` answers `token` and `user.id`, and `Flights` answers `data` and
`meta.pagination.total_pages`.

**The conversion.** `JetLoversFlightDTO.Model` answers false, and the read counts a
skip, when the item has no `id`, no valid `dt`, no `miles`, or an airport with no code
or no `geo`. Otherwise:

| JetLovers                           | Pulse                                                                                                    |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `id`, `dt`, `miles`, `created`      | `jetlovers_id`, `flown_on`, `distance_miles`, `entered_at`                                               |
| `departure`, `arrival`              | `code` in upper case, `name`, `city`, `country.name`, `country.code` in upper case, `geo.lat`, `geo.lon` |
| `airline`                           | `id`, `name`, `iata` and `icao` when they match the check, `country`. Absent: no airline                 |
| `aircraft`                          | `code` and `name` when the code matches the check. Else no aircraft                                      |
| `flightnum`, `aircraft_reg`, `seat` | Kept when they pass the check of the column, else empty                                                  |
| `class`                             | `E` economy, `P` premium_economy, `B` business, `F` first, `J` private_jet, `P_` pilot, `C_` crew        |
| `reason`                            | `L` leisure, `B` business, `C` crew, `P` pilot                                                           |
| `seat_type`                         | `W` window, `M` middle, `A` aisle, `P_` pilot, `C_` jumpseat                                             |

A code that the table does not name stores empty.

**The wire.** `flightResponse` serves the list, the member `flights` of a location
list, and the member `flight` of an event (`PULSE-DD-069`):

| Member                         | Holds                                                                                     |
| ------------------------------ | ----------------------------------------------------------------------------------------- |
| `id`                           | The identifier of the flight in pulse                                                     |
| `date`                         | `flown_on` as `YYYY-MM-DD`                                                                |
| `departure`, `arrival`         | `code`, `name`, `latitude`, `longitude`, and `city`, `country`, `country_code` when known |
| `airline`                      | `name`, and `iata`, `icao` when known. Absent with no airline                             |
| `flight_number`                | Absent when empty                                                                         |
| `aircraft`                     | `code`, `name`. Absent with no aircraft                                                   |
| `registration`, `seat`         | Absent when empty                                                                         |
| `distance_km`                  | `distance_miles × 1.609344`, rounded to the nearest whole number                          |
| `class`, `reason`, `seat_type` | The words of the conversion. Absent when empty                                            |

`GET /locations` answers `{items, flights}`. It reads the values, then the Swarm
check-ins, then at most `10,001 - n` flights whose `flown_on` lies from the first to
the last day of the range, the latest first. The three together hold at most 10,000,
else 422 (`PULSE-FR-072`, `PULSE-FR-141`).

An event of a flight has `type` `flight`, `source` `jetlovers`, `all_day` true, `date`
the `flown_on`, `starts_at` the midnight that starts `date` in the zone of the person,
and `title` `TBS → WAW LO722` (`PULSE-DD-071`). `sources` holds `jetlovers` when the
person holds a flight.

**The deck.**

| Where       | Shows                                                                                                                                                                                                                                                                                                                                   |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Preferences | `JetLoversConnection`: a form with the email and the password and "Connect JetLovers", "Connected" with the last sync and the last failure, or "Reconnect JetLovers" with the reason and the form. "Disconnect" asks once in a dialog. The password field empties after each answer. A refusal shows one message of `jetloversProblem`. |
| `/flights`  | 50 `FlightItem` rows a page, with the links `next` and `prev`, and `Sources` under the list                                                                                                                                                                                                                                             |
| `/map`      | The layer "Flights": a great circle line for each flight, and one marker for each airport. A press on a line shows its `FlightItem`. A press on an airport lists the `FlightItem` of its flights, the latest first                                                                                                                      |
| `/calendar` | The source "Flights". The all-day row reads "TBS → WAW LO722". A press opens the dialog with `FlightItem`                                                                                                                                                                                                                               |

`FlightItem` reads "4 Mar 2026, TBS Tbilisi → WAW Warsaw" and "LOT LO722, Embraer 195,
2,092 km, Leisure". `flightDesignator` joins `iata`, else `icao`, with the flight
number. With no number it is absent. The deck formats `date` as a calendar date, with
no zone.

`greatCircle(from, to, 64)` answers 65 points on the great circle between two airports.
Each longitude moves from the one before it by at most 180 degrees, so a line across
the 180th meridian stays one line.

### 4.5 Errors

| Condition                                   | Behavior                                                                |
| ------------------------------------------- | ----------------------------------------------------------------------- |
| A body with no valid email or password      | 422 `validation-failed`. No request to JetLovers                        |
| JetLovers answers 401 or 422 to the sign in | 422 `/problems/dev.maroid.pulse/jetlovers-refused`. Nothing changes     |
| JetLovers fails the sign in, or times out   | 502 `/problems/dev.maroid.pulse/jetlovers-failed`. Nothing changes      |
| The sign in names another JetLovers account | 409 `/problems/dev.maroid.pulse/jetlovers-account-differs`, a `SignOut` |
| A read answers 403                          | `needs_reconnect`, the token deleted, a warning                         |
| A read answers another error, or a timeout  | `Failed(now, reason)`, a warning. The connection stays `connected`      |
| An item that the conversion skips           | The run logs the count at the level `info`                              |
| `SignOut` fails                             | A warning. The disconnect or the refusal goes on                        |
| A read or a write of the database fails     | The route answers 500, or the run answers the error                     |

A warning names the user, the job or the route, and the reason as `error` (`LOG-005`),
with `component` `worker` and `worker` `jetlovers-sync` in the job. The request struct
of the connect has no `String` method and is never logged. No log line and no
`failure` holds the password, the token, the email, or a body (`LOG-008`).

## 5. Design decisions

### `PULSE-DD-065`

**Realizes:** `PULSE-FR-134` to `PULSE-FR-137`, `PULSE-INV-013` to `PULSE-INV-015`
**Decision:** `jetlovers_airlines` and `jetlovers_aircraft` are shared, keyed by the
JetLovers airline id and the type code. `jetlovers_airports` and `jetlovers_flights`
are scoped. Every row is written once and never changes.
**Rationale:** The owner chose shared rows for the entities that name no person, as
`swarm_categories` is. An airport stays personal, as a Swarm venue does. The owner
chose append only, so an insert with `DO NOTHING` and a trigger that refuses an update
keep each row as its first read.
**Alternatives:** Every table scoped: the same airline again for each person. The
latest read wins: a later edit at JetLovers would reach a recorded flight.

### `PULSE-DD-066`

**Realizes:** `PULSE-FR-128`, `PULSE-INV-016`
**Decision:** `PUT /jetlovers/connection` signs in inside the request, with the
timeout of the configuration, and keeps the password in the request alone.
**Rationale:** The idempotency store of the hub keeps a SHA-256 digest of a keyed
`POST` body. A `PUT` passes through it, so no digest of the password stays. A `PUT`
sets the one connection of the person, which repeats with the same result. The sign
in is one request, inside the 15 second write timeout of the hub.
**Alternatives:** `POST` with no `Idempotency-Key`: a client that sends one stores the
digest. A redirect to the sign in page of JetLovers: JetLovers offers no such flow.

### `PULSE-DD-067`

**Realizes:** `PULSE-FR-130`, `PULSE-NFR-013`
**Decision:** `jetlovers-sync` runs once a day at 03:15, reads every page oldest date
first, and stores each page in one transaction. The first run after a connect reads
the whole history.
**Rationale:** JetLovers filters by no entry time, and a person enters a flight of any
date, so only a full read finds every new flight. 20 flights a page and one request a
second read 500 flights in 25 seconds. A flight entered at 03:16 waits 24 hours and one
run, inside the 25 hours of `PULSE-NFR-013`. A stopped run leaves stored pages, and the
next run completes it (`PULSE-INV-013`).
**Alternatives:** The newest date first until a known flight: a flight of an old date
sits on a later page and is missed. An hourly run: 24 times the requests for a log
that changes after a trip.

### `PULSE-DD-068`

**Realizes:** `PULSE-FR-129`, `PULSE-FR-132`
**Decision:** A 403 on a read deletes the token and sets `needs_reconnect`. Another
failure sets `failed_at` and `failure`, and a success clears them. A disconnect, an
account that differs, and a failed connect sign out the token at JetLovers. The row
keeps `jetlovers_user_id` and `connected_at` after a disconnect.
**Rationale:** The probe of 2026-11-30 shows 403 with an empty body for a token that
JetLovers refuses. A sign out ends the session that pulse opened, so no orphan token
stays valid. The kept row refuses a second account, as `PULSE-DD-063` does for Swarm.
**Alternatives:** No sign out: each reconnect leaves one more valid session at
JetLovers.

### `PULSE-DD-069`

**Realizes:** `PULSE-FR-140`, `PULSE-FR-143`, `PULSE-FR-145`
**Decision:** One object `Flight` serves the list, the map, and the calendar. The hub
converts the distance to kilometres, and the codes of JetLovers to words.
**Rationale:** Three pages draw one `FlightItem`. The words keep the codes of JetLovers
out of the deck, and `P` means two things there (Economy+ and Pilot).
**Alternatives:** The deck converts the miles: each page repeats the rule.

### `PULSE-DD-070`

**Realizes:** `PULSE-FR-141` to `PULSE-FR-144`
**Decision:** The flights travel in the member `flights` of `GET /locations` and share
its bound. The map draws them in one layer outside the groups of `PULSE-DD-064`: a
great circle line for each flight, and one marker for each airport code.
**Rationale:** One answer keeps one bound for the range. An airport already joins its
flights by code, and a year of travel holds tens of airports, so a group adds nothing,
and a press on a mixed group would list two kinds. The owner chose great circles, which
the deck computes in `geo.ts` with no new library.
**Alternatives:** A route `GET /jetlovers/flights?from&to`: two answers and a bound
split across them. Straight lines: a flight across the Pacific draws across the world.

### `PULSE-DD-071`

**Realizes:** `PULSE-FR-138`, `PULSE-FR-145`, `PULSE-FR-146`
**Decision:** An event of a flight carries `all_day` and `date`, and the deck gives the
calendar `allDay` with that date. The all-day row shows only when the view holds an
all-day event. `starts_at` keeps the order of the answer.
**Rationale:** The calendar draws an all-day event across its day in the week and the
day, and before the events at an hour in the month. `date` never moves with the zone of
the person.
**Alternatives:** The event at 00:00: it sits in the night, and a change of zone moves
it to another day.

## 7. Build plan

| #   | Step                                                                                                                                                                 | Realizes                                                             | Done |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- | ---- |
| 1   | `JetLoversConfig`                                                                                                                                                    | `PULSE-FR-128`, `PULSE-FR-147`                                       | [x]  |
| 2   | The migration, the models, the repositories, with `PULSE-SC-138`, `PULSE-SC-144`, `PULSE-SC-145` first                                                               | `PULSE-FR-134` to `PULSE-FR-137`, `PULSE-INV-013` to `PULSE-INV-015` | [x]  |
| 3   | The client, its DTO, and the fake server, with `PULSE-SC-144` and `PULSE-SC-156` first                                                                               | `PULSE-NFR-015`                                                      | [x]  |
| 4   | `jetlovers.Service` connect and the three connection routes, with `PULSE-SC-136` to `PULSE-SC-140` and `PULSE-SC-157` first                                          | `PULSE-FR-128`, `PULSE-FR-129`, `PULSE-INV-016`, `PULSE-INV-017`     | [x]  |
| 5   | `Sync`, `jetlovers-sync`, with `PULSE-SC-141` to `PULSE-SC-143` first                                                                                                | `PULSE-FR-130` to `PULSE-FR-133`, `PULSE-NFR-016`                    | [x]  |
| 6   | `GET /jetlovers/flights`, `/locations`, `/events`, `/sources`, `api.yaml`, with `PULSE-SC-146`, `PULSE-SC-147`, `PULSE-SC-149`, `PULSE-SC-152`, `PULSE-SC-154` first | `PULSE-FR-138` to `PULSE-FR-147`                                     | [x]  |
| 7   | The deck: `text.ts`, `geo.ts`, Preferences, `/flights`, the map, the calendar, with `PULSE-SC-148` and `PULSE-SC-151` first                                          | `PULSE-FR-128`, `PULSE-FR-139` to `PULSE-FR-147`                     | [x]  |
| 8   | The build of the remote and the `.so` with `GOWORK=off`, then `PULSE-SC-150`, `PULSE-SC-153`, `PULSE-SC-155`, `PULSE-SC-158`                                         | `PULSE-NFR-013`                                                      | [x]  |

## Retired identifiers

This file has no retired identifier.
