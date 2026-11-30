---
id: PULSE
title: The check-ins of a person, the calendar of the events
type: spec
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [UI, TS, RES, OWN, SEC, ERR, BLD]
requirements: features/pulse/requirements-calendar.md
---

# Specification: The calendar of the events

`spec.md` holds the design of pulse. This file holds the page `/calendar` and the
route that reads the events of a span.
[`spec-calendar-scenarios.md`](spec-calendar-scenarios.md) holds the scenarios.

## 2. Coverage

| Requirement                    | Realized by                                                                    |
| ------------------------------ | ------------------------------------------------------------------------------ |
| `PULSE-FR-091`                 | `Round.ListEvents`, `GET /events`, `PULSE-DD-050`, `PULSE-SC-100`              |
| `PULSE-FR-092`                 | `starts_at` of an event, the option `timeZone`, `PULSE-DD-049`, `PULSE-SC-101` |
| `PULSE-FR-093`                 | `title` and `round`, `PULSE-DD-054`, `PULSE-SC-100`, `PULSE-SC-105`            |
| `PULSE-FR-094`, `PULSE-FR-099` | The bar of `/calendar`, `PULSE-DD-051`, `PULSE-SC-105`                         |
| `PULSE-FR-095`, `PULSE-FR-096` | The options of `lib/calendar.ts`, `PULSE-DD-053`, `PULSE-SC-105`               |
| `PULSE-FR-097`, `PULSE-FR-098` | `firstDay` and the address of `/calendar`, `PULSE-DD-051`, `PULSE-SC-105`      |
| `PULSE-FR-100`                 | `navLinks` and `moreLinkClick`, `PULSE-DD-053`, `PULSE-SC-105`                 |
| `PULSE-FR-101`                 | The route `/calendar/:view/:date`, `PULSE-DD-051`, `PULSE-SC-106`              |
| `PULSE-FR-102`, `PULSE-FR-103` | `sources` of `GET /events`, `PULSE-DD-052`, `PULSE-SC-103`, `PULSE-SC-107`     |
| `PULSE-FR-104`, `PULSE-FR-105` | The dialog of an event, `GET /rounds/{id}`, `PULSE-DD-055`, `PULSE-SC-108`     |
| `PULSE-NFR-009`                | One answer for a view, `PULSE-DD-050`, `PULSE-SC-110`                          |
| `PULSE-INV-009`                | One moment for the three pages, `PULSE-DD-049`, `PULSE-SC-102`                 |

`PULSE-SC-104` verifies the bound of a span. `PULSE-SC-111` verifies `PULSE-DD-055`. `PULSE-SC-109` verifies `PULSE-FR-092`
and `PULSE-FR-098` in a browser whose zone is not the zone of the person.

## 3. Guideline compliance

| Rule      | Guideline | How this specification obeys it                                                               |
| --------- | --------- | --------------------------------------------------------------------------------------------- |
| `UI-005`  | Web UI    | `/calendar` is a navigation entry after Map. `/calendar/:view/:date` is a page with no entry. |
| `UI-007`  | Web UI    | The page reads through `createPulseApi`, over `host.api`.                                     |
| `UI-008`  | Web UI    | Every link of the bar, and the link to a round, is a `host.href` address.                     |
| `TS-002`  | Frontend  | The page uses runes. FullCalendar lives behind `lib/calendar.ts`, which a `$effect` drives.   |
| `TS-005`  | Frontend  | The skeleton and the classic theme lay out the grid. Every color reads a daisyUI variable.    |
| `RES-005` | REST      | A span holds at most 42 days, so `GET /events` answers one list, as `GET /locations`.         |
| `RES-001` | REST      | `starts_at` travels in UTC. The page shows it in the zone of the person.                      |
| `Z-118`   | REST      | Every new member is snake_case: `starts_at`, `value_count`.                                   |
| `Z-235`   | REST      | `starts_at` names a moment with the suffix `_at`.                                             |
| `ERR-003` | Errors    | A span over 42 days answers 422 at `/to`.                                                     |
| `OWN-006` | Ownership | The read joins three tables that each force row level security on `user_id`.                  |
| `OWN-008` | Ownership | `ListEvents` filters on no `user_id`.                                                         |
| `SEC-013` | Security  | `GET /events` needs `events.read`, which pulse declares with the lowest role `viewer`.        |
| `BLD-003` | Build     | The remote builds before the `.so`, and its new packages pin an exact version.                |

## 4. Design

### 4.1 Components

| File                                    | Change | Holds                                                                                              |
| --------------------------------------- | ------ | -------------------------------------------------------------------------------------------------- |
| `model/round.go`                        | change | `RoundEvent{ID, CheckinName, OccurrenceAt, ValueCount}`                                            |
| `repository/round.go`                   | change | `RoundEventRepository`: `Round.ListEvents(ctx, from, to time.Time)`, `Round.HasEvent(ctx)`         |
| `handler/event.go`                      | create | `EventHandler`, `NewEventHandler(logger, db)`, `GET /events`, `eventDaysMax`, `eventTypeRound`     |
|                                         |        | `eventResponse{ID, Type, Source, StartsAt, Title, Round *roundEventResponse}`                      |
|                                         |        | `roundEventResponse{ID, ValueCount}`                                                               |
| `handler/value.go`                      | change | `readSpan(w, r, most int)`: the bound and its detail come from the caller. `Days` passes `daysMax` |
| `handler/location.go`                   | change | `readSpan(w, r, daysMax)`                                                                          |
| `permission/permission.go`              | change | `EventsRead = "events.read"`                                                                       |
| `main.go`                               | change | The entry `{Path: "/calendar", Label: "Calendar"}` after Map, and `NewEventHandler` in `Routes`    |
|                                         |        | `Permissions` declares `events.read` with `pluginapi.RoleViewer`                                   |
| `ui/package.json`                       | change | `fullcalendar` 7.1.5 and `temporal-polyfill` 1.0.8                                                 |
| `ui/src/api/types.ts`, `api/index.ts`   | change | `EventBase`, `RoundEvent`, the union `CalendarEvent`, `EventList`, `events.list(range)`            |
| `ui/src/entry.ts`                       | change | `/calendar` and `/calendar/:view/:date`                                                            |
| `ui/src/lib/days.ts`                    | change | `addMonths(date, count)`, `mondayOf(date)`                                                         |
| `ui/src/lib/calendar.ts`                | create | `createCalendar(element, setup)`, `readAddress(params, today)`, `periodLinks(period)`              |
| `ui/src/lib/calendar.svelte.ts`         | create | `hiddenSources`: a `SvelteSet` of the module, which a remount of the page keeps                    |
| `ui/src/lib/text.ts`                    | change | `isRoundEvent(event)`, `eventTitle(event)`: a round reads "Evening, 5 values", another its `title` |
| `ui/src/lib/PeriodBar.svelte`           | create | The title of the period, the load, and the sources, under the header of the calendar and the map   |
| `ui/src/pages/calendar/Calendar.svelte` | create | The bar, the sources, the grid, and the dialog of an event                                         |

### 4.2 Data model

No table and no migration. `ListEvents` reads the rounds of a span that hold a value:

```sql
SELECT r.id, r.checkin_name, r.occurrence_at, count(v.id) AS value_count
FROM rounds r
JOIN prompts p ON p.round_id = r.id
JOIN question_values v ON v.prompt_id = p.id
WHERE r.occurrence_at >= :from AND r.occurrence_at < :to
GROUP BY r.id
ORDER BY r.occurrence_at, r.checkin_name;
```

The inner joins drop a round with no value (`PULSE-FR-091`). `HasEvent` answers
`EXISTS` of the same joins with no span, for the member `sources`.

The read uses no index of `occurrence_at`: `rounds_open_idx` holds the open rounds
alone. Five check-ins a day for ten years are 18,250 rounds, which a scan of the rows
of one person reads in under 10 milliseconds. A later slow plan adds the index then.

### 4.3 Declarations

**HTTP routes.** The prefix is that of `spec.md` section 4.3.

| Method | Path      | Access        | Change                                                  | Realizes                                         |
| ------ | --------- | ------------- | ------------------------------------------------------- | ------------------------------------------------ |
| `GET`  | `/events` | `events.read` | create: the events of a span, oldest first, and sources | `PULSE-FR-091` to `PULSE-FR-093`, `PULSE-FR-102` |

The page reads `GET /rounds/{id}` of `spec-map.md` on a press, and `GET /questions`
as the page of one round reads it. Both need `checkins.use` (`PULSE-DD-055`).

**Permissions.** Pulse declares one more permission.

| Name          | Lowest role | Description                          | Realizes                        |
| ------------- | ----------- | ------------------------------------ | ------------------------------- |
| `events.read` | `viewer`    | Read your own events on the calendar | `PULSE-FR-091`, `PULSE-INV-001` |

**Pages.**

| Path                    | Entry    | Shows                                               | Realizes                         |
| ----------------------- | -------- | --------------------------------------------------- | -------------------------------- |
| `/calendar`             | Calendar | The week of today                                   | `PULSE-FR-098`                   |
| `/calendar/:view/:date` | none     | The month, the week, or the day that holds the date | `PULSE-FR-091` to `PULSE-FR-105` |

### 4.4 Flow

```mermaid
sequenceDiagram
    participant P as /calendar/week/2026-11-23
    participant F as FullCalendar
    participant H as pulse
    P->>F: createCalendar(view, date, zone)
    F-->>P: datesSet: 2026-11-23 to 2026-11-30
    P->>H: GET /events?from=2026-11-23&to=2026-11-29
    H-->>P: items, sources
    P->>F: the events of the shown sources
    Note over P: a press on an event
    P->>H: GET /rounds/{id}
    H-->>P: the round with its questions
```

1. `readAddress` reads `view` and `date` of the route. `/calendar`, a view that is
   not `month`, `week`, or `day`, or a date that does not exist, reads the week of
   today in the zone of the person.
2. `createCalendar` renders the view that holds the date. Its `datesSet` gives the
   first day and the day after the last day of the grid. The page reads
   `GET /events` for those days, once.
3. The page passes the items whose `source` is not in `hiddenSources` to the grid.
   A toggle of a source changes the set and passes the items again, with no read.
4. A link of the bar is an `<a>` with a `host.href` address. A press on it, on a day,
   or on "+5 more" changes the address, and the deck mounts the page again.
5. A press on an event of the type `round` opens a `dialog` that reads
   `GET /rounds/{id}` with `round.id`, and
   draws the round with `RoundItem`, and a link to `/history/rounds/:round`.

An item of `GET /events` holds the common members `id`, `type`, `source`, `starts_at`,
and `title`, and one member named after its `type` with the members of that type
alone (`PULSE-DD-054`). The answer also holds `sources`: each source with at least one event of
the person, at any time.

### 4.5 Errors

| Condition                                       | Result                                                             |
| ----------------------------------------------- | ------------------------------------------------------------------ |
| `from` or `to` is no date, or `to` is before it | 400, the shared `request-invalid`                                  |
| The span holds more than 42 days                | 422 at `/to`: "must lie at most 42 days after from"                |
| `GET /events` fails in the deck                 | An alert with a retry. The grid stays, with no event               |
| `GET /rounds/{id}` fails in the dialog          | An alert in the dialog with a retry. The calendar stays            |
| `GET /rounds/{id}` answers 404 in the dialog    | "This check-in no longer exists." It cannot occur today: no delete |

## 5. Design decisions

### `PULSE-DD-049`

**Realizes:** `PULSE-FR-092`, `PULSE-FR-098`, `PULSE-INV-009`
**Decision:** The grid is FullCalendar 7.1.5 with the option `timeZone` set to
`scheduleZone(host)`, the zone that the map and the history use. FullCalendar reads a
named zone through `temporal-polyfill` 1.0.8, and marks today in that zone. An event
starts at `starts_at`, which is `occurrence_at` of its round.
**Rationale:** FullCalendar is the calendar library with the most use, and the owner
asked for a popular library. Version 7 does the time math with Temporal, so a named
zone needs no plugin of Luxon or of Moment. The three pages read one UTC moment and
format it in one zone, so they agree (`PULSE-INV-009`). FullCalendar draws an event
with an end across midnight, which the flights of a later source need.
**Alternatives:** FullCalendar 6.1.22: a named zone needs `@fullcalendar/luxon3` and
Luxon, about 70 KB more. `@event-calendar/core`: less use, and it reads the zone of
the browser, so the page shifts each moment by hand. A grid built in the page: the
flights need a span across days, built by hand.

### `PULSE-DD-050`

**Realizes:** `PULSE-FR-091`, `PULSE-FR-104`, `PULSE-NFR-009`
**Decision:** `GET /events?from&to` answers `EventList`: every event of the span in
one list, oldest first, each item thin. The dialog reads its round with
`GET /rounds/{id}` on a press.
**Rationale:** 300 thin items are about 60 KB of JSON, one read on the local network.
The item names no question and no value, so a Swarm check-in and a flight join with
the common members of `PULSE-DD-054`. A press reads one round of about 1 KB.
**Alternatives:** Each item with its round embedded: about 300 KB a month, and a shape
of a round alone. `GET /rounds` with a span filter: it pages, and lists the rounds
with no value.

### `PULSE-DD-051`

**Realizes:** `PULSE-FR-094`, `PULSE-FR-097` to `PULSE-FR-099`, `PULSE-FR-101`
**Decision:** The address holds the view and the date: `/calendar/week/2026-11-23`.
The bar is the page's own. The links previous, today, and next, and the three views
as tabs, sit in the actions of the page header. Under the header, `PeriodBar`, which
the map shares, shows the title of the period, the load, and the sources. `periodLinks` gives a link of a month its first
day and a link of a week its Monday. The option `headerToolbar` is false, and
`firstDay` is 1.
**Rationale:** `host.navigate` changes the path, and the deck mounts the page again on
each path. A path that holds the period makes a reload, the back button, and a copied
link open the same period. FullCalendar renders a view of 300 events in tens of
milliseconds, inside the second of `PULSE-NFR-009`. A link of the first day keeps
31 January plus one month away from 31 February.
**Alternatives:** The toolbar of FullCalendar and an address that does not change: a
reload loses the period. A query string: `host.href` takes a path.

### `PULSE-DD-052`

**Realizes:** `PULSE-FR-102`, `PULSE-FR-103`
**Decision:** `sources` of `GET /events` lists each source with at least one event of
the person at any time: today `telegram` when `HasEvent` answers true. The page lists
them with `sourceLabel` and a toggle each. `hiddenSources` lives in a module of the
remote, so a remount keeps it and a reload clears it.
**Rationale:** A source with no event in the span stays in the list, which the items
of the span cannot tell. A later source adds its own `EXISTS` to the handler, and the
page needs no change. The map clears its hidden layers on a reload too.
**Alternatives:** A list of sources in the page: a later source changes the page. The
set in the address: one toggle today, and every link of the bar carries it.

### `PULSE-DD-053`

**Realizes:** `PULSE-FR-093`, `PULSE-FR-095`, `PULSE-FR-096`, `PULSE-FR-100`
**Decision:** `lib/calendar.ts` sets these options: `dayMaxEvents` 3, `moreLinkClick`
and `navLinkDayClick` that open the day, `navLinks` true, `slotEventOverlap` false,
`defaultTimedEventDuration` 30 minutes, `eventTimeFormat` and `slotHeaderFormat` of
24 hours, `allDaySlot` only when the view holds an all-day event (`PULSE-DD-071`),
`height` `auto`, and the event title of `eventTitle`.
The theme is `fullcalendar/themes/classic` with its `theme.css`. The page sets each
`--fc-classic-*` color to a daisyUI variable in place of `palette.css`. The page has
no width limit, and names the period with `host.setTitle`.
**Rationale:** Three events and "+5 more" fit a cell of a month on a phone. Events of
one hour stand side by side with no overlap. A point event needs a height in the
hour grid, and 30 minutes keeps two check-ins an hour apart from touching. The daisyUI
variables follow both themes of the deck, where `palette.css` brings fixed colors. An
event always has an hour, so the row of the whole day stays empty. A grid of `auto`
height shows the 24 hours with the scroll of the page, and no second scroll inside
it. The owner asked for the full width and the one scroll on 2026-11-29.
**Alternatives:** `dayMaxEvents` true: the count follows the height of the cell, so a
phone and a desktop differ. `palette.css`: a color of its own in each theme.

### `PULSE-DD-054`

**Realizes:** `PULSE-FR-091`, `PULSE-FR-093`, `PULSE-FR-102`
**Decision:** An event holds five common members and one member of its type.

| Member      | Holds                                                                         |
| ----------- | ----------------------------------------------------------------------------- |
| `id`        | The identifier of the record that the event stands for. A UUID version 7.     |
| `type`      | The kind of the event, and the name of its member of the type. Today `round`. |
| `source`    | The source of the record (`PULSE-FR-030`), which a toggle hides. `telegram`.  |
| `starts_at` | The moment of the event, in UTC.                                              |
| `title`     | The name that the grid draws. For a round, the name of the check-in.          |
| `round`     | Present when `type` is `round`: `id` of the round, and its `value_count`.     |

The page draws an event of a type it does not know with `title` alone, and opens no
dialog for it.
**Rationale:** The grid, the toggles, and the order read the common members, which
hold for a Swarm check-in and a flight too. A later type adds its own member, for
example `flight` with its number, and adds `ends_at` to the common members for a
duration, with no change to `round`. `type` and `source` differ: a source names the
importer that a toggle hides, a type names the shape of the record. The member that
`type` names narrows a union of TypeScript, `event.type === 'round'` to
`event.round`.
**Alternatives:** Every member at the top, absent for the other types: `round_id` and
`value_count` beside `flight_number` and `venue`, with no rule of which go together.
A `oneOf` of flat schemas: the same narrowing, and a client reads the members of a
type in among the common ones. A free map `details`: no schema for a client.

### `PULSE-DD-055`

**Realizes:** `PULSE-FR-091`, `PULSE-FR-104`
**Decision:** `GET /events` needs the new permission `events.read`, with the lowest
role `viewer`. The dialog of a round reads with `checkins.use`, and the page opens it
only when `host.can('checkins.use')`. With no such permission, an event of a round
draws its title and opens nothing.
**Rationale:** `checkins.use` names the check-ins, and reads and writes them. The
calendar reads the events of every source: a Swarm check-in or a flight is no
check-in. A permission of reading follows `plants.read` and `history.read` of the
other plugins. `viewer` matches `checkins.use`, since every event is personal
(`PULSE-INV-001`), so a member who keeps check-ins also reads them on the calendar.
**Alternatives:** `checkins.use`: a member reads a flight through a permission of the
check-ins. One permission for each source: a role gains a permission with each
importer, for records of the person alone.

## 7. Build plan

| #   | Step                                                                               | Realizes                                         | Done |
| --- | ---------------------------------------------------------------------------------- | ------------------------------------------------ | ---- |
| 1   | `events.read`, `RoundEvent`, `ListEvents`, `HasEvent`, `readSpan`, `GET /events`   | `PULSE-FR-091` to `PULSE-FR-093`, `PULSE-FR-102` | [x]  |
| 2   | The packages, `lib/calendar.ts`, `hiddenSources`, the page, the routes, the entry  | `PULSE-FR-092` to `PULSE-FR-105`                 | [x]  |
| 3   | The build of the remote and the `.so` with `GOWORK=off`, then the manual scenarios | `PULSE-NFR-009`, `PULSE-FR-092`                  | [x]  |

## Retired identifiers

This file has no retired identifier.
