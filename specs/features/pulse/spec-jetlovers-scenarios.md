---
id: PULSE
title: The flights of a person, the scenarios
type: spec
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [TST]
requirements: features/pulse/requirements-jetlovers.md
---

# Specification: The scenarios of the flights

[`spec-jetlovers.md`](spec-jetlovers.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. A fake JetLovers server answers what the
scenario gives and records each request. A fake `PluginSecrets` serves the host, and
the clock is fixed. Nina lives in `Asia/Tbilisi`, and her JetLovers user id is `501`.
Flight A is TBS Tbilisi → WAW Warsaw on 2026-03-04: LOT (`LO`, `LOT`, JetLovers id
`77`), number `722`, an `E195` "Embraer 195", 1,300 miles, reason `L`. Flight B is
WAW → AMS on 2026-03-08, and flight C is AMS → TBS on 2026-03-10. Beka is a second
user.

### `PULSE-SC-136`

**Verifies:** `PULSE-FR-128`
**Layer:** integration

**When** Nina calls `PUT /jetlovers/connection` with her email and the password
`s3cret`, and JetLovers answers a token and the user id `501`.
**Then** JetLovers receives one `POST /login/email` with the two values. Pulse stores
`jetlovers.token`, inserts a `connected` row with `connected_at` now and
`jetlovers_user_id` 501, and answers 200 with `state` `connected` and no `synced_at`.
No request reads a flight.

### `PULSE-SC-137`

**Verifies:** `PULSE-FR-128`
**Layer:** integration

**When** JetLovers answers the sign in with 401, then with 503, then Nina sends an
empty password.
**Then** the answers are 422 `jetlovers-refused`, 502 `jetlovers-failed`, and 422
`validation-failed`. The third sends no request. No call writes a row or a secret.

### `PULSE-SC-138`

**Verifies:** `PULSE-FR-129`, `PULSE-INV-015`
**Layer:** integration

**Given** Nina connected in the workspace "Home" and holds flights A and B.
**When** Nina reads `GET /jetlovers/connection` and `GET /jetlovers/flights` in "Work",
and Beka reads both in "Home".
**Then** Nina reads `connected` and 2 items in "Work". Beka reads `not_connected` and no
item. A direct `SELECT` as Beka on each of the three scoped tables answers no row of
Nina. No route answers an airline or an aircraft outside a flight of the person.

### `PULSE-SC-139`

**Verifies:** `PULSE-FR-129`
**Layer:** integration

**Given** Nina's row names the JetLovers user id 501, and she disconnected.
**When** she connects, and JetLovers answers the user id 502.
**Then** the answer is 409 `jetlovers-account-differs`. JetLovers receives one
`DELETE /login` with the new token. The row and the secrets do not change.

### `PULSE-SC-140`

**Verifies:** `PULSE-FR-129`
**Layer:** integration

**Given** Nina is connected and holds flight A.
**When** she calls `DELETE /jetlovers/connection`, then `GET /jetlovers/connection`,
then connects the account 501 again.
**Then** the delete answers 204, deletes `jetlovers.token`, sets `disconnected`, and
sends one `DELETE /login`. The read answers `not_connected`, and flight A stays. The
connect answers `connected` with the first `connected_at`. A disconnect with no row
answers 204.

### `PULSE-SC-141`

**Verifies:** `PULSE-FR-130`, `PULSE-INV-013`
**Layer:** integration

**Given** Nina is connected, and JetLovers lists 21 flights on 2 pages, flight A among
them.
**When** `jetlovers-sync` runs, JetLovers then adds a flight of 2019-05-02, and the job
runs again three days later.
**Then** the first run reads pages 1 and 2 with `order_by=dt&order_dir=asc`, records
21 flights, and sets `synced_at`. The second run reads both pages and records the one
new flight alone. Each flight holds one row.

### `PULSE-SC-142`

**Verifies:** `PULSE-FR-132`, `PULSE-FR-133`
**Layer:** integration

**Given** Nina is connected.
**When** JetLovers answers a read with 503, then a run reads with success, then
JetLovers answers 403.
**Then** the first run keeps `connected`, sets `failed_at` and a `failure` that names
the status, and logs a warning with `user_id` and `error`. The second run clears both.
The third sets `needs_reconnect` with "JetLovers refused the token" and deletes
`jetlovers.token`. A later run sends no request.

### `PULSE-SC-143`

**Verifies:** `PULSE-FR-133`, `PULSE-NFR-016`
**Layer:** integration

**Given** three users: Beka has no row, Nina turned pulse off, and a third user is
paused and connected.
**When** `jetlovers-sync` runs for each.
**Then** JetLovers receives no request for Beka or for Nina, and no row changes. The
paused user syncs.

### `PULSE-SC-144`

**Verifies:** `PULSE-FR-134` to `PULSE-FR-137`, `PULSE-INV-014`
**Layer:** unit and integration

**Given** a page with flight A in full, flight B with no aircraft, no seat, and the
class `X`, and an item whose arrival has no `geo`.
**When** the DTO converts the page, and `Store` records it for Nina and for Beka.
**Then** flight A holds every field, with the reason `leisure`. Flight B holds no
aircraft, no seat, and no class. The third item is skipped and counted. The instance
holds one row of LOT and one of `E195`. Nina and Beka each hold their own row of TBS
and of WAW.

### `PULSE-SC-145`

**Verifies:** `PULSE-INV-013`
**Layer:** integration

**Given** Nina holds flight A with no registration.
**When** JetLovers answers flight A again with the registration `SP-LIA` and another
reason, and a direct `UPDATE` of the flight, of TBS, of LOT, and of `E195` runs.
**Then** the run changes no column of flight A. Each `UPDATE` fails with
`check_violation`.

### `PULSE-SC-146`

**Verifies:** `PULSE-FR-138`
**Layer:** integration

**Given** Nina holds flight A.
**When** she reads `GET /jetlovers/flights` and `GET /events?from=2026-03-04&to=2026-03-04`
in `Asia/Tbilisi`, then in `Pacific/Honolulu`.
**Then** each answer holds `date` `2026-03-04`. The event lies in both answers.

### `PULSE-SC-147`

**Verifies:** `PULSE-FR-139`, `PULSE-FR-140`
**Layer:** integration

**Given** Nina holds 51 flights, two of them on 2026-03-04.
**When** she reads `GET /jetlovers/flights?limit=50`, then the page `next`.
**Then** the first page holds 50 flights, the latest date first, and the two flights of
one day in the order of `id`. The second page holds the oldest one. Flight A reads
`distance_km` 2092, `airline.iata` `LO`, `flight_number` 722, and `aircraft.name`
"Embraer 195".

### `PULSE-SC-148`

**Verifies:** `PULSE-FR-140`
**Layer:** unit

**When** `flightDesignator`, `flightTitle`, and the `FlightItem` text format flight A,
then flight A with `icao` alone, then flight A with no number.
**Then** they read `LO722`, `TBS → WAW LO722`, and "4 Mar 2026, TBS Tbilisi → WAW
Warsaw" with "LOT LO722, Embraer 195, 2,092 km, Leisure". Then `LOT722`. Then no
designator, and the title `TBS → WAW`.

### `PULSE-SC-149`

**Verifies:** `PULSE-FR-141`, `PULSE-FR-142`
**Layer:** integration

**Given** Nina holds flights A, B, and C, and 9,998 location values in March.
**When** she reads `GET /locations` for 1 to 7 March, then for March.
**Then** the first answer holds flight A alone in `flights`. The second answers 422,
because 9,998 values and 3 flights pass 10,000.

### `PULSE-SC-150`

**Verifies:** `PULSE-FR-141` to `PULSE-FR-144`, `PULSE-FR-147`
**Layer:** manual

**Given** Nina holds flights A, B, and C, and opens the map on March.
**Then** the layer "Flights" draws 3 curved lines and 3 airports. A press on the line
TBS → WAW shows flight A. A press on TBS lists C, then A. "Data from JetLovers" shows
in the details. A hidden "Flights" draws no line and no airport, and stays hidden
after a change of the range.

### `PULSE-SC-151`

**Verifies:** `PULSE-FR-141`
**Layer:** unit

**When** `greatCircle` runs for TBS → WAW, and for NRT Tokyo (35.76, 140.39) → SFO
San Francisco (37.62, -122.38), with 64 segments.
**Then** each answers 65 points that start and end at the airports. The first line
bends north of the straight segment. In the second, no two neighbours differ by more
than 180 degrees of longitude.

### `PULSE-SC-152`

**Verifies:** `PULSE-FR-145`, `PULSE-FR-146`
**Layer:** integration

**Given** Nina holds flight A and a round of 09:00 on 2026-03-04.
**When** she reads `GET /events?from=2026-03-02&to=2026-03-08`.
**Then** the answer holds an event `flight` with `source` `jetlovers`, `all_day` true,
`date` `2026-03-04`, `title` `TBS → WAW LO722`, and the member `flight`, and the event
of the round. `sources` holds `jetlovers`.

### `PULSE-SC-153`

**Verifies:** `PULSE-FR-145`, `PULSE-FR-146`
**Layer:** manual

**Given** the data of `PULSE-SC-152`, and flight B moved to 2026-03-04 as well.
**Then** the week shows an all-day row with both flights side by side, and the round at
09:00. The month shows both flights before the round on 4 March. A week with no flight
shows no all-day row. A press on a flight opens its `FlightItem`.

### `PULSE-SC-154`

**Verifies:** `PULSE-FR-147`
**Layer:** integration

**When** a person reads `GET /sources`.
**Then** the answer holds `jetlovers` with `attribution` "Data from JetLovers" and the
`url` of the configuration.

### `PULSE-SC-155`

**Verifies:** `PULSE-NFR-013`
**Layer:** manual

**Given** Nina is connected, and the worker runs.
**When** she enters a flight at JetLovers, and notes the moment.
**Then** the flight shows on `/flights` less than 25 hours after that moment.

### `PULSE-SC-156`

**Verifies:** `PULSE-NFR-015`
**Layer:** unit

**When** the client reads 5 pages for Nina from the fake server.
**Then** the 5 requests arrive at least 1 second apart, measured at the fake server.

### `PULSE-SC-157`

**Verifies:** `PULSE-INV-016`, `PULSE-INV-017`
**Layer:** integration

**Given** a logger that records every line.
**When** Nina connects with the password `s3cret` and the token `t0ken`, a run reads with
a 503, a run reads with a 403, and she reads `GET /jetlovers/connection`.
**Then** no log line, no `failure`, and no answer holds `s3cret` or `t0ken`. No secret
and no row holds `s3cret`. The idempotency store holds no row for the connect.

### `PULSE-SC-158`

**Verifies:** `PULSE-FR-128`, `PULSE-FR-132`
**Layer:** manual

**Given** the owner is signed in at JetLovers in the browser.
**When** the owner connects JetLovers on Preferences, reloads the JetLovers site, then
signs out there, and the next `jetlovers-sync` runs.
**Then** the record of the run answers questions 8 to 10 of the requirements: the
browser stays signed in or not, and the run records or needs a reconnect. Each outcome
passes when Preferences shows it as `PULSE-FR-132` gives.

## Retired identifiers

This file has no retired identifier.
