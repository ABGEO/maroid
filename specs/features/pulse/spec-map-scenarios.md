---
id: PULSE
title: The check-ins of a person, the scenarios of the map
type: spec
status: approved
created: 2026-11-29
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [TST]
requirements: features/pulse/requirements-map.md
---

# Specification: The scenarios of the map

[`spec-map.md`](spec-map.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. Nina lives in `Asia/Tbilisi`. Her location
values sit at home in Vake, 41.7151, 44.8271, and the clock reads 25 November.

### `PULSE-SC-072`

**Verifies:** `PULSE-FR-069`, `PULSE-FR-070`, `PULSE-FR-077`
**Layer:** integration

**Given** Nina answers "Evening" with her location on 23 and 24 November, the lookup
records the place of 24 November, and Beka answers with a location on 24 November.
**When** Nina reads `GET /locations?from=2026-11-24&to=2026-11-24`.
**Then** the list holds the value of 24 November alone, with `source` `telegram`,
`checkin_name` "Evening", its `round_id`, its place Tbilisi, and no value of Beka.

### `PULSE-SC-073`

**Verifies:** `PULSE-FR-070`, `PULSE-FR-175`
**Layer:** integration

**Given** Nina holds a value of "Evening" at 23:30 on 7 November.
**When** Nina reads the range that ends on 7 November, then a range whose `to` lies
before `from`, then 1 January 2024 to 31 December 2025.
**Then** the first list holds the value of 23:30. The second answers 400. The third
answers 200 with its 731 days.

### `PULSE-SC-074`

**Verifies:** `PULSE-FR-072`
**Layer:** integration

**Given** Nina holds 10,000 location values in November, written by the fixture.
**When** Nina reads November, then adds one more value and reads November again.
**Then** the first read answers 10,000 items. The second answers 422 at `/to`.

### `PULSE-SC-075`

**Verifies:** `PULSE-FR-079`
**Layer:** integration

**Given** the round of "Evening" of 24 November of Nina, and a round of Beka.
**When** Nina reads `GET /rounds/{id}` of her round, of the round of Beka, and of an
identifier that is no UUID.
**Then** the first answers her round with its questions as `GET /rounds` gives it.
The second and the third answer 404.

### `PULSE-SC-076`

**Verifies:** `PULSE-FR-080`, `PULSE-FR-081`
**Layer:** unit

**When** Nina reads `GET /sources` with the default configuration, and with
`map.tile_url` set to `https://tiles.example.com/{z}/{x}/{y}.png`.
**Then** the first `map` holds the tile layer and the attribution of OpenStreetMap
and `max_zoom` 19. The second holds the address of the configuration.

### `PULSE-SC-077`

**Verifies:** `PULSE-FR-081`
**Layer:** unit

**When** the configuration gives `map.tile_url` without `{y}`, then `map.max_zoom` 23.
**Then** each decode fails, and names the key.

### `PULSE-SC-078`

**Verifies:** `PULSE-FR-073` to `PULSE-FR-078`
**Layer:** manual

**Given** the compose stack, and Nina with 25 values at home and 3 at the office, 4 km
away, in the last 30 days.
**When** Nina opens Map.
**Then** the owner checks each step:

1. The map frames the 28 values, and a group reads "28" at the zoom of the country.
2. A closer zoom divides it into "25" and "3", and both badges read in both themes.
3. At the closest zoom "25" stays one group, and a press lists 25 values, newest first.
4. A press on one value shows "Evening", its moment, its place, its weather, and its
   coordinates, with a link that opens `/history/rounds/<id>` on that round.
5. Hiding "Check-ins" removes every marker. A range of 7 days keeps it hidden.
6. A range with no value shows the world and says that no location falls in it.
7. The attribution of the map, of the place, and of the weather shows on the page.

### `PULSE-SC-079`

**Verifies:** `PULSE-NFR-008`
**Layer:** manual

**Given** a fixture that writes 5,000 location values of Nina over 366 days on the
local stack.
**When** Nina changes the range from 30 days to those 366 days, with the map
background loaded.
**Then** the performance panel of the browser shows less than 2 seconds from the
change to the last marker.

### `PULSE-SC-080`

**Verifies:** `PULSE-INV-008`
**Layer:** manual

**When** Nina opens Map and pans, with the network panel of the browser open.
**Then** each request to the tile source names `/{z}/{x}/{y}.png` alone, its
`Referer` holds the origin of the deck with no path, and it carries no cookie.

### `PULSE-SC-186`

**Verifies:** `PULSE-FR-175`
**Layer:** integration

**Given** Nina holds a location value on 3 March 2020 and one on 24 November 2026, and
Beka holds one on 24 November 2026.
**When** Nina reads `GET /locations` with no `from` and no `to`, then with `from` alone.
**Then** the first list holds the two values of Nina, newest first, and no value of
Beka. The second answers 400.

### `PULSE-SC-187`

**Verifies:** `PULSE-FR-175`
**Layer:** manual

**Given** Nina holds location values over more than one year on the local stack.
**When** Nina opens Map, presses All, then presses 7 days.
**Then** All draws the values of every year, the period reads "All days", and both
date inputs are empty. 7 days brings back the last 7 days in the inputs.

## Retired identifiers

This file has no retired identifier.
