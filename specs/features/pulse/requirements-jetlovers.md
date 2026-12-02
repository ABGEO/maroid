---
id: PULSE
title: The flights of a person
type: requirements
status: approved
created: 2026-11-30
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [EXT, CFG, OWN, JOB, LOG, UI]
---

# Requirements: The flights of a person

[`requirements-swarm.md`](requirements-swarm.md) defines the Swarm connection rules
that this file cites. [`requirements-map.md`](requirements-map.md) and
[`requirements-calendar.md`](requirements-calendar.md) define the map and the calendar.

## 1. Problem

A person keeps a log of their flights in JetLovers. The answers of pulse tell how a
day felt, and the flights tell when the person travelled and where to. The two live
apart, so the person cannot read a mood next to a trip, or see their flights on the
map and the calendar of pulse.

## 2. Users

- A person connects their JetLovers account on Preferences, and reads their flights
  in the deck.

## 3. Out of scope

- A write to JetLovers: a new flight, a change, or a delete.
- A change or a delete at JetLovers after pulse recorded the flight.
- A sign in to JetLovers through another service. The account needs a password.
- An import of the export file of JetLovers.
- A backfill command. The first JetLovers sync reads the whole history.
- The hour of departure or arrival, and a duration of a flight.
- The comments of a flight, and the statistics that JetLovers computes.
- A count or a chart: flights by year, routes, distance, or emissions.
- A flight derived from a Swarm check-in, or a link between the two.
- A place lookup or a day weather for a flight.
- A flight on Telegram or on the widget of today.
- A message to the person when the JetLovers connection needs a reconnect.
- A JetLovers account that a workspace shares between its members.

## 4. Definitions

| Term                 | Meaning                                                                                     |
| -------------------- | ------------------------------------------------------------------------------------------- |
| JetLovers            | The flight log service, and the external service behind it.                                 |
| flight               | One record of a JetLovers account: the person flew from one airport to another on one day.  |
| airport              | An airport of a flight: a three-letter code, a name, a city, a country, and a coordinate.   |
| airline              | The airline of a flight: a name, a two-letter code, a three-letter code, and a country.     |
| aircraft             | The type of the aircraft of a flight: a type code and a name.                               |
| JetLovers token      | The value that JetLovers issues when pulse signs in with the email and the password.        |
| JetLovers connection | The JetLovers token of one person, with its state: connected, or needs reconnect.           |
| JetLovers sync       | One read of every flight of the account of one person.                                      |
| line                 | The sign of one flight on the map, from its airport of departure to its airport of arrival. |

## 5. Functional requirements

### The JetLovers connection

### `PULSE-FR-128`

A person must connect their JetLovers account from the Preferences page of pulse, with
the email and the password of the account.

**Why:** JetLovers gives the flights of an account only after a sign in with its email
and its password. It offers no other way for an app.

**Examples:**

- Normal case: Nina types her email and password and presses "Connect JetLovers".
  Preferences shows "Connected".
- Unwanted case: the password is wrong. Preferences shows that JetLovers refused, and
  pulse records no JetLovers connection.
- Unwanted case: JetLovers answers with status 503. Preferences shows that JetLovers
  failed, and pulse records no JetLovers connection.

### `PULSE-FR-129`

A JetLovers connection must follow `PULSE-FR-107` to `PULSE-FR-110`, with JetLovers in
place of Swarm and a flight in place of a Swarm check-in.

**Why:** A JetLovers account belongs to one person, as a Swarm account does.

### The JetLovers sync

### `PULSE-FR-130`

Pulse must run a JetLovers sync for each connected person once a day. A JetLovers sync
must record every flight of the account that pulse has not recorded.

**Why:** A person enters a flight after the trip, and can enter a flight of any past
date. Only a read of every flight finds it.

**Examples:**

- Normal case: Nina connects on Monday. The JetLovers sync of Tuesday records every
  flight of her account.
- Normal case: Nina enters the flight of last Friday on Monday. The JetLovers sync of
  Tuesday records it.
- Limit case: Nina enters a flight of 2019 today. The next JetLovers sync records it.
- Limit case: the worker is down for three days. The first JetLovers sync after the
  restart records the flights of the three days.

### `PULSE-FR-132`

When JetLovers refuses the JetLovers token, the JetLovers connection must change to
needs reconnect. Pulse must not sync the person until the person connects again.

**Examples:**

- Normal case: Nina changes her JetLovers password. The next JetLovers sync changes
  the connection, and Preferences shows "Reconnect JetLovers".
- Unwanted case: JetLovers answers with status 503. The connection stays connected,
  the failure shows as the last failed sync, and the next day tries again.

### `PULSE-FR-133`

A JetLovers sync must follow `PULSE-FR-114` and `PULSE-FR-115`.

### What pulse records

### `PULSE-FR-134`

A flight must hold its date, its airport of departure, its airport of arrival, its
airline, its flight number, its aircraft, the registration of the aircraft, its
distance, its class, its reason, its seat type, and its seat. A part that JetLovers
does not name stays empty.

**Examples:**

- Limit case: a flight with no aircraft and no seat records with both empty.

### `PULSE-FR-135`

An airport must hold its three-letter code, its name, its city, its country, the
two-letter code of its country, and its latitude and longitude.

### `PULSE-FR-136`

An airline must hold its name, its two-letter code, its three-letter code, and its
country.

### `PULSE-FR-137`

An aircraft must hold its type code and its name.

### `PULSE-FR-138`

The day of a flight must be the date that JetLovers gives, in every time zone of the
person.

**Why:** JetLovers holds no hour for a flight, so pulse cannot move it to another day.

**Examples:**

- Normal case: a flight of 12 November shows on 12 November on the list, on the map,
  and on the calendar.
- Limit case: Nina changes the time zone of the profile. The flight stays on
  12 November.

### The deck

### `PULSE-FR-139`

The deck must list the flights of the person, the latest date first, 50 on a page.

### `PULSE-FR-140`

A flight in the deck must show its date, the code and the city of each airport, its
airline, its flight number, its aircraft, its distance in kilometres, and its reason.

**Examples:**

- Normal case: "4 March 2026, TBS Tbilisi → WAW Warsaw, LOT LO722, Embraer 195,
  2,092 km, Leisure".
- Limit case: JetLovers gives 1,300 miles. The deck shows 2,092 km, to the nearest
  kilometre.

### `PULSE-FR-141`

The map must hold a layer "Flights" that draws one line for each flight whose date is
in the range. The layer follows `PULSE-FR-072` to `PULSE-FR-075` and `PULSE-FR-175`,
and one flight counts as one value in the bound of `PULSE-FR-072`.

**Examples:**

- Normal case: Nina flew TBS → WAW and WAW → TBS in March. The range of March draws
  two lines.
- Normal case: Nina hides "Flights". The map draws no line and no airport.

### `PULSE-FR-142`

The layer "Flights" must draw one marker for each airport of the flights in the range.

**Examples:**

- Normal case: three flights TBS → WAW, WAW → AMS, AMS → TBS draw three airports.

### `PULSE-FR-143`

A press on a line must show the flight as `PULSE-FR-140` gives.

### `PULSE-FR-144`

A press on the marker of an airport must list the flights of the range that depart
from it or arrive at it, the latest date first, each as `PULSE-FR-140` gives.

**Examples:**

- Normal case: Nina presses TBS after the three flights of `PULSE-FR-142`. The list
  holds AMS → TBS, then TBS → WAW.

### `PULSE-FR-145`

The calendar must show one event for each flight of the person, under the source
"Flights", with the codes of its airports and its flight number. A press on the event
shows the flight as `PULSE-FR-140` gives.

**Examples:**

- Normal case: a day with Morning and one flight shows two events, one "TBS → WAW LO722".

### `PULSE-FR-146`

An event of a flight must have a day and no hour. The week and the day must show it
for its whole day, apart from the events at an hour. The month must show it before the
events at an hour of the same day.

**Why:** JetLovers holds no hour for a flight (`PULSE-FR-138`).

**Examples:**

- Normal case: the week shows the flight of Tuesday across Tuesday, and Morning of
  09:00 at 09:00.
- Limit case: two flights on one day both show, and neither hides the other.

### `PULSE-FR-147`

The deck must show "Data from JetLovers" wherever it shows a flight.

## 6. Non-functional requirements

### `PULSE-NFR-013`

A flight must show on the list page less than 25 hours after the person enters it at
JetLovers, while the worker runs and JetLovers answers. Measure from the entry at
JetLovers to the row on the list page.

### `PULSE-NFR-015`

Pulse must send at most 1 request per second to JetLovers for one person.

**Why:** JetLovers publishes no limit, and its own site uses the same service.

### `PULSE-NFR-016`

For a person with no JetLovers connection, a JetLovers sync must write no record and
call no external service.

**Why:** The JetLovers sync repeats every day for every active user of the instance.

## 7. Invariants

### `PULSE-INV-013`

Pulse records one flight at most once for a person, whatever the count of the
JetLovers syncs that read it.

### `PULSE-INV-014`

A person holds one airport for one airport code. The instance holds one airline for
one airline of JetLovers, and one aircraft for one type code. Every flight refers to
its airports, its airline, and its aircraft.

**Why:** A list of the airports or the aircraft of a person shows each one once. An
airline and an aircraft name no person, so people share them. An airport stays
personal, because a shared airport tells where another person flew.

### `PULSE-INV-015`

The flights and the airports of a person are visible to that person alone. A person
reads an airline or an aircraft only through a flight of their own.

### `PULSE-INV-016`

Pulse never stores a JetLovers password, and never shows one in a log.

**Why:** The password opens the JetLovers account. Pulse needs it for one sign in.

### `PULSE-INV-017`

A JetLovers token never reaches the browser, and never shows in a log.

## 8. Constraints from the guidelines

| Rule      | Guideline         | Effect on this feature                                                                  |
| --------- | ----------------- | --------------------------------------------------------------------------------------- |
| `EXT-001` | External services | The client of JetLovers lives in `service/`.                                            |
| `EXT-005` | External services | A status that is not a success is a failed JetLovers sync, not an empty page.           |
| `CFG-005` | Configuration     | The address of JetLovers comes from the configuration of the plugin.                    |
| `OWN-004` | Ownership         | A JetLovers connection, a flight, an airport, an airline, and an aircraft are personal. |
| `OWN-009` | Ownership         | The JetLovers sync acts for each active user. It reads no workspace.                    |
| `JOB-006` | Jobs              | A slow JetLovers sync skips the next one. `PULSE-FR-130` lets the next one catch up.    |
| `LOG-008` | Logging           | No log line holds a JetLovers password or token (`PULSE-INV-016`, `PULSE-INV-017`).     |
| `UI-005`  | Web UI            | The list page is a new route of the pulse remote and a navigation entry.                |

## 9. Open questions

| #   | Question                                                                     | Owner  | Answer                                                                              |
| --- | ---------------------------------------------------------------------------- | ------ | ----------------------------------------------------------------------------------- |
| 1   | How does pulse read the flights?                                             | Temuri | Pulse signs in once with the email and the password (`PULSE-FR-128`).               |
| 2   | Does a change or a delete at JetLovers reach pulse?                          | Temuri | No. Pulse records a flight once, as for Swarm.                                      |
| 3   | How often does pulse sync?                                                   | Temuri | Once a day. The first run after a connect reads the whole history (`PULSE-FR-130`). |
| 4   | How does a flight draw on the map?                                           | Temuri | A line, and a marker at each airport (`PULSE-FR-141`, `FR-142`).                    |
| 5   | Does a flight show on the calendar?                                          | Temuri | Yes, as an event with a day and no hour (`PULSE-FR-146`).                           |
| 6   | Which views of flights does the deck show first?                             | Temuri | The list page, the map, and the calendar. No count or chart.                        |
| 7   | Which unit does the deck use for a distance?                                 | Temuri | Kilometres (`PULSE-FR-140`).                                                        |
| 8   | Does a second sign in keep the session of the person at JetLovers signed in? | Temuri | Not verified. A manual scenario checks it on the first live connect.                |
| 9   | Does a sign out at JetLovers revoke the JetLovers token of pulse?            | Temuri | Not verified. A refusal leads to a reconnect (`PULSE-FR-132`).                      |
| 10  | How long does a JetLovers token live?                                        | Temuri | Not verified. A refusal leads to a reconnect (`PULSE-FR-132`).                      |

## Retired identifiers

| ID              | Retired    | Reason                                                                                   |
| --------------- | ---------- | ---------------------------------------------------------------------------------------- |
| `PULSE-FR-131`  | 2026-11-30 | The owner dropped the sync right after a connect. The first daily run reads the history. |
| `PULSE-NFR-014` | 2026-11-30 | Its measure needed `PULSE-FR-131`.                                                       |
