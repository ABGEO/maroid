---
id: PULSE
title: The check-ins of a person, the scenarios of the calendar
type: spec
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [TST]
requirements: features/pulse/requirements-calendar.md
---

# Specification: The scenarios of the calendar

[`spec-calendar.md`](spec-calendar.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. Nina lives in `Asia/Tbilisi` (UTC+4), and
the clock reads 25 November 2026, a Wednesday.

### `PULSE-SC-100`

**Verifies:** `PULSE-FR-091`, `PULSE-FR-093`
**Layer:** integration

**Given** on 24 November Nina holds Morning, done with six values; Midday, started with
two values of five; Evening, expired after three values; Weekly, done with every
question skipped; and Afternoon, declined. Beka holds a round with a value on the same
day. Morning was renamed "Wake" after its round fired.
**When** Nina reads `GET /events?from=2026-11-24&to=2026-11-24`.
**Then** the list holds three items, oldest first: Morning with `title` "Morning" and
`round.value_count` 6, Midday with 2, and Evening with 3. Each has `type` `round`,
`source` `telegram`, `id` and `round.id` both the identifier of its round, and no
other member. No item is Weekly, Afternoon, or the round of Beka.

### `PULSE-SC-101`

**Verifies:** `PULSE-FR-092`
**Layer:** integration

**Given** Nina answers Evening of 22:00 on 24 November at 22:40.
**When** Nina reads the span of 24 November, then changes the zone of her profile to
`Europe/Berlin` and reads the span of 24 November again.
**Then** both items hold `starts_at` `2026-11-24T18:00:00Z`, the occurrence and not the
answer. The first span is 24 November 00:00 to 25 November 00:00 in Tbilisi, the
second the same days in Berlin.

### `PULSE-SC-102`

**Verifies:** `PULSE-INV-009`
**Layer:** integration

**Given** Nina answers Evening of 22:00 on 24 November with her location.
**When** Nina reads `GET /events`, `GET /rounds/{id}` of that round, and
`GET /locations` of 24 November.
**Then** `starts_at` of the event, `occurrence_at` of the round, and `occurred_at` of
the location value are the same moment.

### `PULSE-SC-103`

**Verifies:** `PULSE-FR-102`
**Layer:** integration

**Given** Nina holds one round with a value, on 3 November. Beka holds none.
**When** Nina reads the span of 24 November, and Beka reads the same span.
**Then** the answer of Nina holds no item and `sources` `["telegram"]`. The answer of
Beka holds no item and `sources` `[]`.

### `PULSE-SC-104`

**Verifies:** `PULSE-FR-094`
**Layer:** integration

**When** Nina reads `GET /events` with `to` before `from`, then 26 October to
6 December (42 days), then 26 October to 7 December (43 days).
**Then** the first answers 400. The second answers 200. The third answers 422 at `/to`.

### `PULSE-SC-105`

**Verifies:** `PULSE-FR-093` to `PULSE-FR-100`
**Layer:** manual

**Given** the harness of `PULSE-SC-100`, and on 23 November two check-ins at 18:00
and eight rounds with a value.
**When** the owner opens `/calendar`, presses next, today, the tab Month, the day
number of 24 November, and "+5 more" of 23 November.
**Then** the week of 23 November opens, Monday first, with 25 November marked. Each
event reads its hour and "Morning, 6 values". The two events of 18:00 stand side by
side. Next opens the week of 30 November, and today returns. The month starts each
row on Monday and shows 23 November as three events and "+5 more". The day number
opens the day of 24 November. "+5 more" opens the day of 23 November.

### `PULSE-SC-106`

**Verifies:** `PULSE-FR-101`
**Layer:** manual

**When** the owner opens `/calendar/week/2026-11-16`, reloads, opens an event and its
link to the round, presses back, then opens `/calendar/week/2026-02-31`,
`/calendar/week/2026-02-32`, and `/calendar/year/2026-11-16`.
**Then** the reload and the back button show the week of 16 November. Each of the
last three addresses shows the week of today.

### `PULSE-SC-107`

**Verifies:** `PULSE-FR-102`, `PULSE-FR-103`
**Layer:** manual

**When** the owner opens a week with no event, hides "Check-ins", moves to the week of
23 November, then to its month, and reloads.
**Then** "Check-ins" stays in the list of the empty week. After the hide, neither the
week nor the month shows an event. After the reload, "Check-ins" shows again.

### `PULSE-SC-108`

**Verifies:** `PULSE-FR-104`, `PULSE-FR-105`
**Layer:** manual

**When** the owner presses Evening of 24 November, which expired after three values.
**Then** a dialog shows its questions in the order of the round: three values, one
expired, and the rest not asked. Its link opens `/history/rounds/:round` of Evening.

### `PULSE-SC-109`

**Verifies:** `PULSE-FR-092`, `PULSE-FR-098`
**Layer:** manual

**Given** the profile holds `Asia/Tbilisi`, and the computer of the owner is set to
`Pacific/Auckland`, where it is 30 November 02:45 while Tbilisi reads 29 November
17:45.
**When** the owner opens `/calendar`.
**Then** today is marked on 29 November, and Midday of 13:00 on 29 November sits at
13:00.

### `PULSE-SC-110`

**Verifies:** `PULSE-NFR-009`
**Layer:** manual

**Given** Nina holds 300 rounds with a value in December 2026, written by the fixture.
**When** the owner opens `/calendar/month/2026-11-01` and presses next, with the
recording of the performance panel of the browser on.
**Then** less than 1 second passes from the press to the paint of the last event, on
the local network of the hub.

### `PULSE-SC-111`

**Verifies:** `PULSE-FR-091`
**Layer:** unit

**When** the test reads `Routes` of `EventHandler` and `Permissions` of the plugin.
**Then** `GET /events` names `events.read`, and `Permissions` declares `events.read`
with the lowest role `viewer`, beside `checkins.use`.

## Retired identifiers

This file has no retired identifier.
