---
id: PULSE
title: The Swarm check-ins of a person
type: requirements
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [EXT, CFG, OWN, JOB, CLI, SEC, LOG, UI]
---

# Requirements: The Swarm check-ins of a person

[`requirements.md`](requirements.md) defines a check-in and a value.
[`requirements-place.md`](requirements-place.md) defines the place, the day weather,
and the lookup.

## 1. Problem

A person checks in at the places they visit with Swarm. The answers of pulse tell how
a day felt, and Swarm tells where the person was. The two live apart, so the person
cannot read a mood next to a trip, or the weather of the cafe of each morning. Swarm
also holds years of history that the person wants next to the answers.

## 2. Users

- A person connects their Swarm account on Preferences, and reads their Swarm
  check-ins in the deck.
- An administrator collects the older Swarm check-ins of one person from the command
  line.

## 3. Out of scope

- A write to Swarm: a Swarm check-in, a like, or a comment.
- A change or a delete in Swarm after pulse recorded the Swarm check-in.
- A photo, a companion, a like, a comment, or a sticker of a Swarm check-in.
- A flight derived from a Swarm check-in at an airport.
- An import of the data export file of Swarm.
- A backfill started from the deck or from Telegram.
- A chart or a count of Swarm check-ins, for example by city, by category, or by country.
- A Swarm account that a workspace shares between its members.
- A Swarm check-in on Telegram or on the widget of today.
- A message to the person when the connection needs a reconnect.

## 4. Definitions

| Term           | Meaning                                                                                                             |
| -------------- | ------------------------------------------------------------------------------------------------------------------- |
| Swarm          | The check-in app of Foursquare, and the external service behind it.                                                 |
| Swarm check-in | One record of a Swarm account: the person was at a venue at a moment. A Swarm check-in is not a check-in of pulse.  |
| venue          | The place of a Swarm check-in as Swarm names it: a name, a category, a coordinate, a city, a region, and a country. |
| Swarm token    | The value that Swarm issues when a person allows Maroid to read their Swarm account.                                |
| connection     | The Swarm token of one person, with its state: connected, or needs reconnect.                                       |
| sync           | One read of the new Swarm check-ins of one person.                                                                  |
| backfill       | One read of the Swarm check-ins of one person in a period of days that an administrator names.                      |

## 5. Functional requirements

### The connection

### `PULSE-FR-106`

A person must connect their Swarm account from the Preferences page of pulse.

**Why:** Swarm gives the data of an account only to an app that the person allows.

**Examples:**

- Normal case: Nina presses "Connect Swarm", allows Maroid at Swarm, and returns to
  Preferences. Preferences shows "Connected".
- Unwanted case: Nina refuses at Swarm. Preferences shows that Swarm refused, and pulse
  records no connection.
- Unwanted case: a return from Swarm that no connect of Nina started is refused.

### `PULSE-FR-107`

A connection must belong to the person in every workspace.

**Why:** A Swarm account belongs to one person.

### `PULSE-FR-108`

A person must hold at most one connection. A reconnect with a different Swarm account
must be refused.

**Why:** The Swarm check-ins of two accounts in one history cannot be told apart.

**Examples:**

- Normal case: Nina's connection needs a reconnect. Nina connects the same account,
  and the connection is connected again.
- Unwanted case: Nina disconnected, then connects another account. Preferences says
  that the account differs from the one recorded.

### `PULSE-FR-109`

Preferences must show the state of the connection: not connected, connected, or needs
reconnect. A connection must show the moment of its last sync, and the reason of its
last failed sync.

### `PULSE-FR-110`

A person must disconnect Swarm from Preferences. Pulse then deletes the Swarm token and
syncs nothing. The recorded Swarm check-ins stay.

**Examples:**

- Normal case: Nina disconnects. Her 3,000 Swarm check-ins still show on the map.
- Limit case: Nina connects the same account a week later. The next sync records the
  Swarm check-ins of that week (`PULSE-FR-112`).

### `PULSE-FR-111`

Preferences must show that Swarm is not available, and offer no connect, when the
installation holds no credentials of Maroid at Swarm.

### The sync

### `PULSE-FR-112`

Pulse must sync each connected person every hour. A sync must record every Swarm
check-in made after the later of two moments: the first connection of the person, and
the latest Swarm check-in that pulse recorded for the person.

**Why:** The sync records what is new. The backfill records the older history.

**Examples:**

- Normal case: Nina connects at 10:20 and checks in at 10:50. The sync of 11:00
  records it.
- Limit case: a private Swarm check-in records as a public one does.
- Limit case: the worker is down for three days. The first sync after the restart
  records the Swarm check-ins of the three days.
- Unwanted case: Nina checked in at 09:00 and connected at 10:20. No sync records the
  Swarm check-in of 09:00. A backfill does.

### `PULSE-FR-113`

When Swarm refuses the Swarm token, the connection must change to needs reconnect.
Pulse must not sync the person until the person connects again.

**Why:** A refused Swarm token never recovers alone.

**Examples:**

- Normal case: Nina removes Maroid in the settings of her Swarm account. The next sync
  changes the connection, and Preferences shows "Reconnect Swarm".
- Unwanted case: Swarm answers with status 503. The connection stays connected, the
  failure shows as the last failed sync, and the next hour tries again.

### `PULSE-FR-114`

Pulse must sync nothing for a person who turned pulse off. A pause must not stop a
sync.

**Examples:**

- Limit case: Nina turns pulse off for a month, then on. The first sync after the
  turn-on records the Swarm check-ins of the month.

### `PULSE-FR-115`

Pulse must log each failed sync and each failed backfill with the person and the
reason.

### What pulse records

### `PULSE-FR-116`

A Swarm check-in must hold its venue, its moment, the offset of its local time from
UTC, and its shout.

### `PULSE-FR-117`

A venue must hold its name, its primary category, its latitude and longitude, its city,
its region, its country, and the two-letter code of its country. A part that Swarm
does not name stays empty.

**Examples:**

- Limit case: a venue on a mountain road holds a region and a country, and no city.

### `PULSE-FR-118`

The place of a Swarm check-in must come from its venue, with no request to the place
source.

**Why:** Swarm already names the city. At the 4 requests a minute of `PULSE-NFR-004`,
a backfill of 5,000 Swarm check-ins waits 21 hours for the place source.

### `PULSE-FR-119`

Pulse must record the day weather of each Swarm check-in for its local day, under the
rules of `PULSE-FR-055` to `PULSE-FR-062`. The local day of a Swarm check-in is the day
of its moment at its own offset.

**Examples:**

- Normal case: Nina checks in at 13:00 in New York. Pulse records the weather of that
  day in New York.
- Limit case: a Swarm check-in of 2023 that a backfill records has the day weather
  unknown (`PULSE-FR-057`).
- Limit case: a Swarm check-in and a location value in one area on one day share one
  weather request (`PULSE-NFR-005`).

### The backfill

### `PULSE-FR-120`

An administrator must backfill the Swarm check-ins of one person from the command
line, with the first and the last day of the period, in UTC.

**Why:** A command acts for a user record, and reads no time zone of the person. A
backfill records each Swarm check-in once (`PULSE-INV-010`), so two periods that meet
at a day lose nothing.

**Examples:**

- Normal case: a backfill of Nina from 2024-01-01 to 2024-12-31 records her Swarm
  check-ins of 2024.
- Limit case: a period that holds recorded Swarm check-ins records only the missing
  ones.
- Unwanted case: the first day is after the last day. The command fails, and calls no
  service.
- Unwanted case: Nina has no connection, or one that needs reconnect. The command
  fails, and calls no service.

### `PULSE-FR-121`

A backfill must stop at the first failure, keep what it recorded, and report the
failure. A refused Swarm token changes the connection as `PULSE-FR-113` gives.

**Why:** A second run of the same period completes the first (`PULSE-INV-010`).

### The deck

### `PULSE-FR-122`

The deck must list the Swarm check-ins of the person, newest first, 50 on a page.

### `PULSE-FR-123`

A Swarm check-in in the deck must show the name and the category of its venue, its
moment, its place, its day weather, and its shout.

### `PULSE-FR-124`

The deck must show the moment of a Swarm check-in in the time zone of the person. When
the offset of the Swarm check-in differs from it, the deck must also show the local
time at the venue.

**Why:** The calendar places every event in the time zone of the person
(`PULSE-FR-092`). The local time tells that a lunch in New York was at 13:00.

**Examples:**

- Normal case: Nina in Tbilisi checks in at 09:00. The deck shows 09:00.
- Limit case: Nina checks in at 13:00 in New York. The deck shows 22:00, and "13:00
  local".

### `PULSE-FR-125`

The map must hold a layer "Swarm" of the Swarm check-ins of the person, each at the
coordinate of its venue. The layer follows `PULSE-FR-070` to `PULSE-FR-075`, and a
press on its marker shows the Swarm check-in as `PULSE-FR-123` gives.

**Examples:**

- Normal case: Nina hides "Check-ins". The map draws her Swarm check-ins alone.
- Unwanted case: a range of 8,000 location values and 3,000 Swarm check-ins passes the
  bound of `PULSE-FR-072`, and is refused.

### `PULSE-FR-126`

The calendar must show one event for each Swarm check-in of the person, under the
source "Swarm", with the name of the venue and the hour. A press on the event shows
the Swarm check-in as `PULSE-FR-123` gives.

**Examples:**

- Normal case: a day with Morning and two Swarm check-ins shows three events.

### `PULSE-FR-127`

The deck must show the attribution that the terms of Swarm demand, wherever it shows
the data of a Swarm check-in.

## 6. Non-functional requirements

### `PULSE-NFR-010`

A Swarm check-in must show on the list page less than 75 minutes after the person
makes it, while the worker runs and Swarm answers. Measure from the moment of the
Swarm check-in to its row on the list page.

### `PULSE-NFR-011`

Pulse must send at most 1 request per second to Swarm for one person.

**Why:** Swarm allows 500 requests an hour for one Swarm token. One request reads up
to 250 Swarm check-ins, so a year of 1,500 takes 6 seconds.

### `PULSE-NFR-012`

For a person with no connection, a sync must write no record and call no external
service.

**Why:** The sync repeats every hour for every active user of the instance.

## 7. Invariants

### `PULSE-INV-010`

Pulse records one Swarm check-in at most once for a person, whatever the count of the
syncs and the backfills that read it.

### `PULSE-INV-011`

The Swarm check-ins and the venues of a person are visible to that person alone.

### `PULSE-INV-012`

A Swarm token never reaches the browser, and never shows in a log.

**Why:** The Swarm token reads the whole history of the person at Swarm.

## 8. Constraints from the guidelines

| Rule      | Guideline         | Effect on this feature                                                          |
| --------- | ----------------- | ------------------------------------------------------------------------------- |
| `EXT-001` | External services | The client of Swarm lives in `service/`.                                        |
| `EXT-005` | External services | A status that is not a success is a failed sync, not an empty page.             |
| `CFG-005` | Configuration     | The address and the credentials of Maroid at Swarm come from the plugin.        |
| `CFG-007` | Configuration     | The credentials of Maroid at Swarm belong to the installation, not to a person. |
| `OWN-004` | Ownership         | A connection, a Swarm check-in, and a venue are personal, so scoped to a user.  |
| `OWN-009` | Ownership         | The sync acts for each active user. It reads no workspace.                      |
| `JOB-006` | Jobs              | A slow sync skips the next one. `PULSE-FR-112` lets the next one catch up.      |
| `CLI-005` | Command line      | Pulse adds the backfill through the command registry.                           |
| `SEC-008` | Security          | The session cookie is `Lax`, so the return from Swarm arrives signed in.        |
| `LOG-008` | Logging           | No log line holds a Swarm token (`PULSE-INV-012`).                              |
| `UI-005`  | Web UI            | The list page is a new route of the pulse remote and a navigation entry.        |

## 9. Open questions

| #   | Question                                                                                | Owner  | Answer                                                                                                        |
| --- | --------------------------------------------------------------------------------------- | ------ | ------------------------------------------------------------------------------------------------------------- |
| 1   | Does the v2 list of Swarm check-ins still answer, and does it carry the venue location? | Temuri | Yes, on 2026-11-29: 126 Swarm check-ins, each with the venue coordinate, city, country, and primary category. |
| 2   | Does Swarm accept a return address that holds the workspace, or only one fixed address? | Temuri | Swarm accepts any path under the registered host. A workspace in the path works.                              |
| 3   | Which attribution do the terms of Swarm demand (`PULSE-FR-127`)?                        | Temuri | "Powered by Foursquare" on each page with the data. The licence of the API, section 3.2.                      |
| 4   | Do the usage guidelines of Swarm limit how long pulse keeps a Swarm check-in?           | Temuri | Not verified. The owner accepts the risk: the data of the person, on their own installation.                  |

## Retired identifiers

This file has no retired identifier.
