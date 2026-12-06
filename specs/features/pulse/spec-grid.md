---
id: PULSE
title: The check-ins of a person, the year grid of the days
type: spec
status: approved
created: 2026-12-06
updated: 2026-12-06
approved_by: Temuri
approved_on: 2026-12-06
constrained_by: [UI, TS, RES, OWN, SEC, ERR, BLD]
requirements: features/pulse/requirements-grid.md
---

# Specification: The year grid of the days

`spec.md` holds the design of pulse. This file holds the two grids of the page `/data`
and the route that counts the events of each day.
[`spec-grid-scenarios.md`](spec-grid-scenarios.md) holds the scenarios.

## 2. Coverage

| Requirement                      | Realized by                                                                   |
| -------------------------------- | ----------------------------------------------------------------------------- |
| `PULSE-FR-176`                   | The activity grid of `/data`, `PULSE-DD-088`, `PULSE-SC-193`                  |
| `PULSE-FR-177`                   | `Activity.Days`, `GET /event-days`, `PULSE-DD-083`, `PULSE-SC-188`            |
| `PULSE-FR-178`                   | `sources`, `/data/swarm`, `/data/flights`, `PULSE-DD-088`, `PULSE-SC-193`     |
| `PULSE-FR-179`, `PULSE-FR-181`   | `yearWeeks` of `lib/grid.ts`, `PULSE-DD-086`, `PULSE-SC-191`                  |
| `PULSE-FR-180`                   | `first_date` of `GET /event-days`, the year bar, `PULSE-DD-088`, `SC-193`     |
| `PULSE-FR-182`                   | The empty cell of `DayGrid`, `PULSE-DD-086`, `PULSE-SC-191`                   |
| `PULSE-FR-183`, `PULSE-FR-187`   | `countShades` of `lib/grid.ts`, `PULSE-DD-087`, `PULSE-SC-192`                |
| `PULSE-FR-184`                   | `scaleShade` of `lib/grid.ts`, `PULSE-DD-087`, `PULSE-SC-192`                 |
| `PULSE-FR-185`                   | `booleanCell` of `lib/grid.ts`, `PULSE-DD-087`, `PULSE-SC-192`                |
| `PULSE-FR-186`                   | `choice_id` of `GET /questions/{id}/days`, `PULSE-DD-085`, `DD-090`, `SC-190` |
| `PULSE-FR-188` to `PULSE-FR-190` | The legend, the labels, and the total of `DayGrid`, `PULSE-SC-193`            |
| `PULSE-FR-191` to `PULSE-FR-194` | The dialog of a day, `PULSE-DD-089`, `PULSE-SC-194`, `PULSE-SC-196`           |
| `PULSE-NFR-018`                  | Pages of 100 days, `PULSE-DD-083`, `PULSE-DD-090`, `PULSE-SC-195`             |
| `PULSE-INV-022`                  | The day of an event as the calendar places it, `PULSE-DD-084`, `SC-189`       |

## 3. Guideline compliance

| Rule      | Guideline | How this specification obeys it                                                       |
| --------- | --------- | ------------------------------------------------------------------------------------- |
| `UI-005`  | Web UI    | `/data/swarm` and `/data/flights` are pages of the route `/data/:question`, no entry. |
| `UI-007`  | Web UI    | The page reads through `createPulseApi`, over `host.api`.                             |
| `UI-008`  | Web UI    | The subjects, and the link to a round in the dialog, are `host.href` addresses.       |
| `TS-002`  | Frontend  | `DayGrid` takes its props with `$props()`. The math lives in `lib/grid.ts`.           |
| `TS-005`  | Frontend  | Every shade and color reads a daisyUI variable through `color-mix`.                   |
| `RES-005` | REST      | `GET /event-days` and `GET /questions/{id}/days` answer pages (`PULSE-DD-090`).       |
| `Z-118`   | REST      | Every new member is snake_case: `first_date`, `choice_id`.                            |
| `Z-143`   | REST      | `/event-days` is a collection of its own, not a word in place of an event identifier. |
| `Z-159`   | REST      | A list of up to 366 days pages, with a keyset of the date (`RES-006`).                |
| `ERR-003` | Errors    | A span over 366 days answers 422 at `/to`.                                            |
| `OWN-006` | Ownership | The read unites four tables that each force row level security on `user_id`.          |
| `OWN-008` | Ownership | `Activity.Days` filters on no `user_id`.                                              |
| `SEC-013` | Security  | `GET /event-days` needs `events.read`, as `GET /events`.                              |
| `BLD-003` | Build     | The remote builds before the `.so`. The grid adds no package.                         |

## 4. Design

### 4.1 Components

| File                                  | Change | Holds                                                                                        |
| ------------------------------------- | ------ | -------------------------------------------------------------------------------------------- |
| `model/activity.go`                   | create | `ActivityDay{Day, Counts}`, the count of each source on one day                              |
| `repository/activity.go`              | create | `Activity`, `NewActivity(tx)`, `Days(ctx, from, to, zone, seek)`, `FirstDay(ctx, zone)`      |
| `model/value.go`                      | change | `Day.ChoiceID *string`                                                                       |
| `repository/value.go`                 | change | `Days` takes a `page.Seek`, and adds the most frequent choice of the day                     |
| `handler/event.go`                    | change | `GET /event-days`, `Days`, `eventDayResponse{Date, Counts}`                                  |
|                                       |        | `eventDayPageResponse`: `page.Page[eventDayResponse]` embedded, `FirstDate`, `Sources`       |
| `handler/value.go`                    | change | `Days` answers a page through `listPage`, keyed by the date. `dayResponse.ChoiceID`          |
|                                       |        | `List` answers `valueResponse.RoundID`, the round that recorded the value                    |
| `repository/value.go` `List`          | change | Answers `model.Mapped`, each value with its round, as `ListLocations` does                   |
| `libs/rest/page`                      | change | `Key`, `UUIDKey`, `DateKey`. `Options.Key` checks the identifier of a cursor, UUID if nil    |
| `ui/src/api/types.ts`, `api/index.ts` | change | `EventDay`, `EventDayPage`, `events.days(range, link)`, `questions.days(id, range, link)`    |
|                                       |        | answers a page, `Day.choice_id`                                                              |
| `ui/src/lib/grid.ts`                  | create | `yearWeeks(year, today)`, `countShades(counts)`, `scaleShade(mean, min, max)`, `booleanCell` |
| `ui/src/lib/grid.test.ts`             | create | The tests of `lib/grid.ts`                                                                   |
| `ui/src/lib/DayGrid.svelte`           | create | One grid: the weeks, the month names, the cells, the legend, and the total                   |
| `ui/src/lib/EventItem.svelte`         | create | One event of a day: a round, a Swarm check-in, a flight, or a Health value                   |
| `ui/src/pages/data/Data.svelte`       | change | The year bar, the two grids, the subjects, the dialog of a day. Every read of days pages     |

### 4.2 Data model

No table and no migration. `Activity.Days` counts the events of each local day of a
span, for each source, with the day that the calendar gives each event. One row holds
one day, so a page of 100 rows holds 100 days:

```sql
SELECT day, jsonb_object_agg(source, count) AS counts FROM (
SELECT day, source, count(*) AS count FROM (
    SELECT CAST(r.occurrence_at AT TIME ZONE :zone AS date) AS day, 'telegram' AS source
    FROM rounds r
    WHERE EXISTS (SELECT 1 FROM prompts p JOIN question_values v ON v.prompt_id = p.id
                  WHERE p.round_id = r.id)
    UNION ALL
    SELECT CAST(s.occurred_at AT TIME ZONE :zone AS date), 'swarm' FROM swarm_checkins s
    UNION ALL
    SELECT f.flown_on, 'jetlovers' FROM jetlovers_flights f
    UNION ALL
    SELECT CAST(v.occurred_at AT TIME ZONE 'UTC' AS date), 'apple_health'
    FROM question_values v WHERE v.source = 'apple_health'
) e
WHERE day BETWEEN CAST(:from AS date) AND CAST(:to AS date)
GROUP BY day, source
) d
WHERE <the keyset of the seek on day>
GROUP BY day
ORDER BY day
LIMIT :limit;
```

`FirstDay` answers `min(day)` of the same union with no span, or no row. A year of
5,000 events reads about 5,000 rows of four tables of one person, under 50
milliseconds on the local network.

`Value.Days` takes the same keyset on the day, and adds the most frequent choice of
the day. A tie goes to the lowest
`position` of the choice (`PULSE-FR-186`):

```sql
(SELECT v2.choice_id FROM question_values v2 JOIN choices c ON c.id = v2.choice_id
 WHERE v2.question_id = :question_id AND <valueDay of v2> = <valueDay of v>
 GROUP BY v2.choice_id, c.position
 ORDER BY count(*) DESC, c.position LIMIT 1) AS choice_id
```

### 4.3 Declarations

**HTTP routes.** The prefix is that of `spec.md` section 4.3.

| Method | Path                   | Access         | Change                                             | Realizes                       |
| ------ | ---------------------- | -------------- | -------------------------------------------------- | ------------------------------ |
| `GET`  | `/event-days`          | `events.read`  | create: the count of events of each day and source | `PULSE-FR-177`, `PULSE-FR-180` |
| `GET`  | `/questions/{id}/days` | `checkins.use` | change: `choice_id` on a day of a choice           | `PULSE-FR-186`                 |

A press on a day reads `GET /events` of `spec-calendar.md` for that day, or
`GET /questions/{id}/values` of `spec.md` for that day.

**Pages.**

| Path            | Entry | Shows                                                     | Realizes                       |
| --------------- | ----- | --------------------------------------------------------- | ------------------------------ |
| `/data`         | Data  | The activity grid, and the subjects with none picked      | `PULSE-FR-176`, `PULSE-FR-178` |
| `/data/swarm`   | none  | The activity grid, and the Swarm check-ins as the subject | `PULSE-FR-178`, `PULSE-FR-187` |
| `/data/flights` | none  | The activity grid, and the flights as the subject         | `PULSE-FR-178`, `PULSE-FR-187` |

### 4.4 Flow

```mermaid
sequenceDiagram
    participant P as /data/:question
    participant H as pulse
    par the activity
        P->>H: GET /event-days?from=2026-01-01&to=2026-12-31&limit=100
        H-->>P: items, next, first_date, sources
        P->>H: GET next, to the last page
    and the question
        P->>H: GET /questions/{id}/days?from=2026-01-01&to=2026-12-31&limit=100
        H-->>P: items, next
        P->>H: GET next, to the last page
    end
    Note over P: a press on 12 March
    P->>H: GET /events?from=2026-03-12&to=2026-03-12
    H-->>P: the events of the day
```

1. The year starts at the current year in the zone of the person. The year bar sits in
   the actions of the page header: previous, the year, and next. Previous stops at the
   year of `first_date`, next at the current year.
2. A change of the year reads `GET /event-days` for the year, and the days of the
   subject for the same year, at the same time. A question reads
   `GET /questions/{id}/days`. Each read asks `limit=100` and follows `next` with
   `readAll` to the last page. The Swarm check-ins and the flights read the counts of
   `swarm` and of `jetlovers` from the pages of `GET /event-days`, with no read of their own.
3. The subjects list the questions as today, then "Swarm" when `sources` of the answer
   holds `swarm`, and "Flights" when it holds `jetlovers`. A subject is a link to
   `/data/<id>`, `/data/swarm`, or `/data/flights`.
4. The span chips and the day chart of `PULSE-FR-033` stay under the source grid of a
   question. The Swarm check-ins and the flights show no chart.
5. A press on a cell with a value opens `DetailDialog` (`PULSE-DD-089`).

An item of `GET /event-days` holds `date` and `counts`, a map from a source to its
count, with no source that counts 0. Every page holds `first_date`, the first day with
an event of the person at any time, absent when the person holds no event, and
`sources` as `GET /events` gives them (`PULSE-DD-052`).

### 4.5 Errors

| Condition                                       | Result                                                              |
| ----------------------------------------------- | ------------------------------------------------------------------- |
| `from` or `to` is no date, or `to` is before it | 400, the shared `request-invalid`                                   |
| The span holds more than 366 days               | 422 at `/to`: "must lie at most 366 days after from"                |
| A cursor whose span or sort differs             | 400, the shared `cursor-stale` (`RES-006`)                          |
| `GET /event-days` fails in the deck             | An alert with a retry in place of the activity grid. The rest stays |
| `GET /questions/{id}/days` fails in the deck    | An alert with a retry in place of the source grid                   |
| A read of the dialog fails                      | An alert in the dialog with a retry. The grids stay                 |
| The person lacks `events.read`                  | No activity grid, no Swarm and Flights subjects, no lower year      |

## 5. Design decisions

### `PULSE-DD-083`

**Realizes:** `PULSE-FR-177`, `PULSE-FR-180`, `PULSE-NFR-018`
**Decision:** `GET /event-days?from&to` answers `EventDayPage`: one item for each day
with an event, oldest first, each with the count of each source, and on every page
`first_date` and `sources`. The page reads every page of a year, and draws the activity
grid and the source grids of the Swarm check-ins and of the flights from those pages.
**Rationale:** A year is at most 366 items of under 100 bytes, four pages of under
10 KB. Four counts by source serve three grids, so a change of the year runs two chains
of at most four reads side by side, inside the second of `PULSE-NFR-018`. `GET /events` of a
year is 5,000 items of about 200 bytes, and a span of 42 days.
**Alternatives:** `GET /events` in 9 spans of 42 days: 1 MB and 9 reads for a count.
One route for each source: four reads, and a change of the page for a later source.
A total with no source: the Swarm and flight grids need a read of their own.

### `PULSE-DD-084`

**Realizes:** `PULSE-INV-022`
**Decision:** `Activity.Days` gives each event the day on which the calendar places it:
a round and a Swarm check-in on the local day of their moment in the zone of the
person, a flight on `flown_on`, a Health value on its date.
**Rationale:** The calendar places a flight and a Health value at 00:00 of their date in
the zone of the person (`spec-jetlovers.md`, `PULSE-DD-079`). The same day in SQL keeps the
count of a day equal to the events of the calendar on it.
**Alternatives:** The UTC day of each moment: a round at 02:00 in Tbilisi falls on the
day before.

### `PULSE-DD-085`

**Realizes:** `PULSE-FR-186`
**Decision:** A day of `GET /questions/{id}/days` of a choice holds `choice_id`, the
choice of the day with the most values. A tie goes to the lowest `position`.
**Rationale:** The deck finds the color and the name of the choice in the question it
holds. One member serves the grid, where a count for each choice serves no page today.
**Alternatives:** A count for each choice: up to 12 numbers a day for one color.
A read of every value of a year in the deck: up to 366 pages of values.

### `PULSE-DD-086`

**Realizes:** `PULSE-FR-179`, `PULSE-FR-181`, `PULSE-FR-182`
**Decision:** `yearWeeks(year, today)` answers the weeks of the year: a column from the
Monday on or before 1 January to the Sunday on or after 31 December, 53 or 54
columns of 7 days. A day outside the year is a blank slot. `DayGrid` draws a CSS grid of
11 px cells with a gap of 2 px, inside a box with `overflow-x-auto`. A cell with a
value is a `button`. An empty day is a `span` in `base-200`. A day after today is a
`span` with a dashed border of `base-300` and no fill. The name of a month sits above
the column of its first Monday.
**Rationale:** 54 columns of 13 px are 702 px. A phone scrolls the box, and the page
does not scroll sideways. The current year scrolls the box to the column of today. A
press needs a `button`. A span keeps an empty day out of the order of the tab key.
**Alternatives:** SVG: a press and a focus on 366 shapes need a role and a key handler
each. A chart package: a heat map of a package draws no Monday weeks of a calendar.

### `PULSE-DD-087`

**Realizes:** `PULSE-FR-183` to `PULSE-FR-185`, `PULSE-FR-187`
**Decision:** A shade is `color-mix(in oklab, var(--color-primary) N%, var(--color-base-200))`
with N 30, 55, 80, and 100. `countShades(values)` takes the nearest rank quartiles
Q1, Q2, and Q3 of the values of the days with a value. A value equal to the highest
value takes shade 4. Another value takes 1 plus the count of the quartiles it passes.
`scaleShade(mean, min, max)` takes `ceil(4 × (mean − min) / (max − min))`, at least 1.
A number takes `countShades` of the day means. `booleanCell` answers yes for a day
whose `yes_count` equals `count`, no for 0, and both between: `--color-success`,
`--color-error`, and `--color-warning`. A choice at place `i` of the question takes
`oklch(68% 0.14 (i × 30)deg)`.
**Rationale:** The quartiles divide the days into four parts as far as the values
allow. A year with a single value, such as one flight on each flight day, shows every
day in the darkest shade, which reads. Twelve hues 30 degrees apart separate the 12
choices that a question holds at most, at one lightness that reads in both themes.
**Alternatives:** Shades from fixed steps: the owner chose the spread of the year.
`--color-primary` at one opacity with no mix: a dark theme draws a light shade near the
background.

### `PULSE-DD-088`

**Realizes:** `PULSE-FR-176`, `PULSE-FR-178`, `PULSE-FR-180`
**Decision:** `/data/:question` takes a question identifier, `swarm`, or `flights`.
The year lives in the state of the page and starts at the current year on each mount.
The activity grid sits above the subjects, and the source grid under them.
**Rationale:** A question identifier is a UUID, so `swarm` and `flights` never collide
with it, and the route of the page stays one. The owner kept the year out of the
address (requirements, section 3). A change of the subject keeps the year: the page
does not mount again on a change of the parameter.
**Alternatives:** Pages `/swarm/days` and `/flights/days`: the year bar and the activity
grid repeat on two more pages. A year in the address: out of scope.

### `PULSE-DD-089`

**Realizes:** `PULSE-FR-191` to `PULSE-FR-194`
**Decision:** A press on a cell of the activity grid, of the Swarm check-ins, or of the
flights reads `GET /events?from=<day>&to=<day>` and opens `DetailDialog` with one
`EventItem` for each event, oldest first. The Swarm and flight grids keep the events of
their source. A press on a cell of a question reads every page of
`GET /questions/{id}/values` of the day and lists the values as the data page lists
them. A value carries `round_id` when a round recorded it (`PULSE-SC-196`), and a round
links to `/history/rounds/:round`.
**Rationale:** `GET /events` already answers every type of event with its members, and
`SwarmItem` and `FlightItem` draw two of them. `EventItem` draws a round by its title,
its hour, and the count of its values, so the dialog reads no round. A day holds a few
values, so the dialog reads one page in practice.
**Alternatives:** The round of each event in the dialog: one read for each round of the
day. The calendar of the day in place of a dialog: the person leaves the year.

### `PULSE-DD-090`

**Realizes:** `PULSE-FR-177`, `PULSE-FR-186`, `PULSE-NFR-018`
**Decision:** `GET /event-days` and `GET /questions/{id}/days` page through `listPage`,
with `limit` and `cursor` and no `sort`. The date of an item is its keyset and the
identifier of its boundary row, since one page holds a date once. `from` and `to` are
the filters that a cursor carries. Both routes declare `Key: page.DateKey` in
`page.Options`, so a cursor names its boundary day, and a cursor of another key
answers 400. A route that declares no key keeps the UUID. `eventDayPageResponse` embeds
`page.Page`, so `first_date` and `sources` sit beside `items` and the links. The deck
reads with `limit=100` and `readAll`.
**Rationale:** `Z-159` pages a list that passes a few hundred items, and a year holds
366 days. `RES-005` answers every item in one page only for a collection that the
deployment bounds, and a span bounds this one. `/traffic-days` of magti pages the same
366 days. Four reads of 100 days on the local network stay far inside a second. The
embedded page keeps the `Page` type of `libs/rest/page` as it is. `RES-006` names the
identifier of the boundary row and no type, and a date identifies one day.
**Alternatives:** One list of the span, as `/events` and `/locations` answer: a row of
`RES-002` and an ADR, which a follow-up weighs for the map. A second route for
`first_date` and `sources`: one more read for two members. A date written as a UUID in
pulse: a second encoding inside an opaque cursor. A cursor that takes a UUID or a
date on every route: a route of rows would take a cursor of days.

## 7. Build plan

| #   | Step                                                                                        | Realizes                                          | Done |
| --- | ------------------------------------------------------------------------------------------- | ------------------------------------------------- | ---- |
| 1   | `ActivityDay`, `Activity.Days`, `FirstDay`, `GET /event-days` with its pages, and its tests | `PULSE-FR-177`, `PULSE-FR-180`, `PULSE-INV-022`   | [x]  |
| 2   | The pages and `choice_id` of `GET /questions/{id}/days`, the day chart on `readAll`, tests  | `PULSE-FR-186`                                    | [x]  |
| 3   | `lib/grid.ts` and `grid.test.ts`, `DayGrid`, `EventItem`, the API client                    | `PULSE-FR-179`, `PULSE-FR-181` to `PULSE-FR-190`  | [x]  |
| 4   | `Data.svelte`: the year bar, the two grids, the subjects, the dialog of a day               | `PULSE-FR-176`, `PULSE-FR-178`, `FR-191` to `194` | [x]  |
| 5   | The build of the remote and the `.so` with `GOWORK=off`, then the manual scenarios          | `PULSE-NFR-018`, `PULSE-FR-176` to `PULSE-FR-194` | [ ]  |

## Retired identifiers

This file has no retired identifier.
