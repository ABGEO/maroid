---
id: PULSE
title: The check-ins of a person, the scenarios of the year grid
type: spec
status: approved
created: 2026-12-06
updated: 2026-12-06
approved_by: Temuri
approved_on: 2026-12-06
constrained_by: [TST]
requirements: features/pulse/requirements-grid.md
---

# Specification: The scenarios of the year grid

[`spec-grid.md`](spec-grid.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. Nina lives in `Asia/Tbilisi` (UTC+4), and
the clock reads 6 December 2026, a Sunday.

### `PULSE-SC-188`

**Verifies:** `PULSE-FR-177`, `PULSE-FR-180`
**Layer:** integration

**Given** on 24 November Nina holds Evening, done with five values; Midday, expired with
no value; two Swarm check-ins; one flight; and the Health values of the steps and of the
weight. Her first event is a Swarm check-in of 3 March 2024. Beka holds a round with a
value on the same day.
**When** Nina reads `GET /event-days?from=2026-01-01&to=2026-12-31`.
**Then** the item of 24 November holds `counts` `{"telegram": 1, "swarm": 2,
"jetlovers": 1, "apple_health": 2}`. `first_date` is `2024-03-03`. `sources` holds
`telegram`, `swarm`, `jetlovers`, and `apple_health`. No count holds the round of Beka.

**When** Nina reads the span of 1 January to 2 January 2027.
**Then** the answer is 422 at `/to`.

**Given** Nina holds an event on each of the 365 days of 2025.
**When** Nina reads `GET /event-days?from=2025-01-01&to=2025-12-31&limit=100`, and
follows `next` until a page holds none.
**Then** four pages answer 100, 100, 100, and 65 items, oldest first, with no date
twice. Each page holds `self`, `first`, the same `first_date`, and the same `sources`.
The first page holds no `prev`. A cursor of the first page sent with `to=2025-06-30`
answers 400, `cursor-stale`.

### `PULSE-SC-189`

**Verifies:** `PULSE-INV-022`
**Layer:** integration

**Given** Nina answers Morning of 02:00 on 24 November, Tbilisi time, which is
23 November 22:00 UTC. She holds a flight on 24 November and a Health value of
24 November.
**When** Nina reads `GET /event-days` and `GET /events` of 24 November.
**Then** the item of 24 November counts 3, and `GET /events` of 24 November lists 3
events. No item holds 23 November.

### `PULSE-SC-190`

**Verifies:** `PULSE-FR-186`
**Layer:** integration

**Given** a choice question with "Sunny" at position 0 and "Rain" at position 1. On
24 November Nina answers "Rain" twice and "Sunny" once. On 25 November she answers
"Rain" once and "Sunny" once.
**When** Nina reads `GET /questions/{id}/days` of 24 and 25 November with `limit=1`.
**Then** the first page holds 24 November with `choice_id` of "Rain", and `next`. The
next page holds 25 November with that of "Sunny", and no `next`. A day of a scale holds
no `choice_id`.

### `PULSE-SC-191`

**Verifies:** `PULSE-FR-179`, `PULSE-FR-181`, `PULSE-FR-182`
**Layer:** unit

**When** the test calls `yearWeeks(2026, '2026-12-06')`.
**Then** the first column starts on Monday 29 December 2025, with 29 to 31 December as
blank slots. The last column ends on Sunday 3 January 2027, with 1 to 3 January as
blank slots. 7 December 2026 is marked as a day that has not come yet. 6 December is
not.

### `PULSE-SC-192`

**Verifies:** `PULSE-FR-183` to `PULSE-FR-185`, `PULSE-FR-187`
**Layer:** unit

**When** the test calls `countShades` with the counts 1 to 12, then with twenty
counts of 1.
**Then** 12 takes shade 4 and 1 takes shade 1, and no higher count takes a lower shade.
Twenty counts of 1 each take shade 4.

**When** the test calls `scaleShade` of 4.5, 0, and 2.5 between 0 and 5, and
`booleanCell` of a `count` 2 with `yes_count` 2, 0, and 1.
**Then** the shades are 4, 1, and 2, and the cells are yes, no, and both.

### `PULSE-SC-193`

**Verifies:** `PULSE-FR-176`, `PULSE-FR-178`, `PULSE-FR-180`, `PULSE-FR-188` to `PULSE-FR-190`
**Layer:** manual

**Given** the compose stack, and Nina with check-ins, Swarm check-ins, flights, and Health
values in 2025 and 2026, and no JetLovers connection in a second account.
**When** the owner opens Data.
**Then** the owner checks each step:

1. The activity grid of 2026 shows above the subjects, with the months over Monday weeks.
2. The subjects end with "Swarm" and "Flights". The second account shows neither.
3. Mood shows a scale grid, Gym a yes and no grid, a choice grid a legend of its
   choices, and Swarm a count grid. Each legend and each total read in both themes.
4. A screen reader reads "12 Mar 2026: 4 activities" on a cell.
5. Previous shows 2025 in both grids, and stops at the year of the first event. Next
   stops at 2026.
6. On a phone width, the grid box scrolls, the page does not, and today shows.

### `PULSE-SC-194`

**Verifies:** `PULSE-FR-191` to `PULSE-FR-194`
**Layer:** manual

**Given** the data of `PULSE-SC-193`.
**When** the owner presses cells.
**Then** the owner checks each step:

1. A day of the activity grid lists its events, oldest first, and a round links to its
   page.
2. A day of Mood lists its values, each with a link to its round.
3. A day of Swarm lists the Swarm check-ins alone, and a day of Flights the flights alone.
4. An empty day and a day after today open nothing.

### `PULSE-SC-195`

**Verifies:** `PULSE-NFR-018`
**Layer:** manual

**Given** Nina holds 5,000 events in 2025, written by the fixture.
**When** the owner opens Data on 2026, picks Mood, and presses previous, with the
recording of the performance panel of the browser on.
**Then** less than 1 second passes from the press to the paint of the last cell of both
grids, on the local network of the hub.

### `PULSE-SC-196`

**Verifies:** `PULSE-FR-192`
**Layer:** integration

**Given** Nina answered Mood in the round Evening at 21:00 on 24 November, and holds a
second Mood value at 10:00 that no round recorded.
**When** Nina reads `GET /questions/{mood}/values?from=2026-11-24&to=2026-11-24`.
**Then** the value of 21:00 holds `round_id` of Evening, and the value of 10:00 holds
no `round_id`.

## Retired identifiers

This file has no retired identifier.
