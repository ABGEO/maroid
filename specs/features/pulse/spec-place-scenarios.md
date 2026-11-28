---
id: PULSE
title: The check-ins of a person, the scenarios of the place and the weather
type: spec
status: approved
created: 2026-11-28
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-28
constrained_by: [TST]
requirements: features/pulse/requirements-place.md
---

# Specification: The scenarios of the place and the weather

[`spec-place.md`](spec-place.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. A fake `PlaceSource` and a fake
`WeatherSource` count their calls and answer what the scenario gives. The clock is
fixed. Nina lives in `Asia/Tbilisi`, and her `location` value of "Evening" at 22:00
on 24 November sits at 41.7151, 44.8271.

### `PULSE-SC-055`

**Verifies:** `PULSE-FR-050`, `PULSE-FR-051`, `PULSE-FR-054`, `PULSE-NFR-003`
**Layer:** integration

**When** `lookup` runs at 00:05 on 25 November, and the sources answer Tbilisi,
Tbilisi, Georgia, `ge`, and a day of rain, 12.1 / 4.3 °C, 3.2 mm, 18 000 s of sun.
**Then** the value has a place Tbilisi, Tbilisi, Georgia, `GE`, and a day weather
`rain` with 5.0 hours of sun, 65 minutes after the local midnight.

### `PULSE-SC-056`

**Verifies:** `PULSE-FR-052`
**Layer:** integration

**Given** a value at 42.50, 34.00 in the Black Sea.
**When** the place source answers `{"error":"Unable to geocode"}`, and `lookup` runs
twice.
**Then** the place is `no_place` after the first run, the second run calls the place
source no more, and the day weather records.

### `PULSE-SC-057`

**Verifies:** `PULSE-FR-053`, `PULSE-NFR-006`
**Layer:** unit

**When** `zone.Finder.Zone` reads Tbilisi, New York, Berlin, and 0.00, -30.00 in the
Atlantic, with no network.
**Then** it answers `Asia/Tbilisi`, `America/New_York`, `Europe/Berlin`, and a zone
of -2 hours. A value of 22:00 Tbilisi on 24 November in New York has the local day
24 November and the day end 05:00 UTC on 25 November.

### `PULSE-SC-058`

**Verifies:** `PULSE-FR-055`
**Layer:** integration

**When** `lookup` runs at 23:05 on 24 November, then at 00:05 on 25 November.
**Then** the first run writes nothing and calls no source. The second adopts the value.

### `PULSE-SC-059`

**Verifies:** `PULSE-FR-056`
**Layer:** integration

**Given** location values of 24, 25, and 26 November, and no run since 24 November.
**When** `lookup` runs at 12:05 on 27 November.
**Then** each of the three values has a place and a day weather.

### `PULSE-SC-060`

**Verifies:** `PULSE-FR-057`
**Layer:** integration

**Given** a location value of 1 May 2026.
**When** `lookup` runs on 29 November.
**Then** its place records, its weather is `unknown`, and the weather source has no call.

### `PULSE-SC-061`

**Verifies:** `PULSE-FR-058` to `PULSE-FR-061`
**Layer:** integration

**Given** the place source answers 503 from 25 November 00:05 to 2 December, and the
weather source answers.
**When** `lookup` runs every hour.
**Then** the day weather records on 25 November. The place retries at 1, 2, 4, 8, 16,
then 24 hours, and is `unknown` at its first due run 7 days or more after the first
failure, at 07:05 on 2 December. Each
failure logs a warning with the value and the source, and no coordinate.

### `PULSE-SC-062`

**Verifies:** `PULSE-FR-062`, `PULSE-NFR-007`
**Layer:** integration

**When** `lookup` runs for Beka, who never turned pulse on, for Nina after a turn-off,
and for Nina in a pause.
**Then** the first two write nothing and call no source. The third looks the value up.

### `PULSE-SC-063`

**Verifies:** `PULSE-FR-063` to `PULSE-FR-066`
**Layer:** integration

**When** Nina reads `GET /questions/<location>/values` before the run, after the run of
`PULSE-SC-055`, and after the run of `PULSE-SC-056`, and then reads `GET /sources`.
**Then** the value reads `not_yet` twice, then `known` with Tbilisi and the weather,
then `no_place`. `GET /rounds` reads the same value. `GET /sources` answers the two
default attributions.

### `PULSE-SC-064`

**Verifies:** `PULSE-FR-067`
**Layer:** unit

**When** `config.Config` decodes an empty map, then `{"place": {"base_url": "x"}}`.
**Then** the first holds the defaults of section 4.3. The second is refused.

### `PULSE-SC-065`

**Verifies:** `PULSE-FR-068`, `PULSE-INV-006`
**Layer:** unit

**When** `PlaceClient.Reverse` and `WeatherClient.Day` call an `httptest` server for
the cell 41.72, 44.83.
**Then** the place request carries `lat=41.72`, `lon=44.83`, and the user agent
`Maroid/0.2.0 (pulse place lookup)`. Neither request carries a cookie, a header of
the hub, or more than two decimals. A status 500 answers `ErrPlaceSource` with the
status and the body.

### `PULSE-SC-066`

**Verifies:** `PULSE-NFR-004`
**Layer:** integration

**Given** a limiter that records each wait, and 25 values in 25 cells.
**When** `lookup` runs.
**Then** the run waits before each of 20 place requests, and leaves 5 for the next run.

### `PULSE-SC-067`

**Verifies:** `PULSE-NFR-005`
**Layer:** integration

**Given** two location values of Nina on 24 November in the cell 41.72, 44.83, and one
on 25 November in the same cell.
**When** `lookup` runs on 26 November.
**Then** the place source has one call, the weather source two.

### `PULSE-SC-068`

**Verifies:** `PULSE-FR-063` to `PULSE-FR-066`, `PULSE-DD-032`
**Layer:** manual

**Given** the compose stack with the default sources.
**When** Nina answers "Evening" with a location, the next `lookup` after her midnight
runs, and Nina opens Data and History.
**Then** each page shows the city, the weather line, and the two attributions with
their links.

### `PULSE-SC-069`

**Verifies:** `PULSE-INV-005`, `PULSE-INV-007`
**Layer:** integration

**When** an `UPDATE` sets a `done` lookup to `pending`, and another changes a row of
`places`. Then Beka reads `places`, `day_weathers`, and `location_lookups`.
**Then** both updates fail with `check_violation`, and Beka reads no row.

### `PULSE-SC-070`

**Verifies:** `PULSE-NFR-004`
**Layer:** unit

**When** `job.NewPlaceLimiter` answers five reservations at one moment.
**Then** they wait 0, 15, 30, 45, and 60 seconds: 4 requests in any minute.

### `PULSE-SC-071`

**Verifies:** `PULSE-FR-058`, `PULSE-FR-059`
**Layer:** integration

**Given** a lookup whose place another run recorded after this run listed it as due.
**When** the place source fails for this run.
**Then** the lookup keeps its place, the run answers no error, and logs no warning.

## Retired identifiers

This file has no retired identifier.
