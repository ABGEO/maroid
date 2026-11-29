---
id: PULSE
title: The calendar of the events of a person
type: requirements
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [UI, OWN, SEC, RES]
---

# Requirements: The calendar of the events of a person

[`requirements.md`](requirements.md) holds the definitions of a round, a value, and
an occurrence. [`requirements-catalog.md`](requirements-catalog.md) holds the source
of a value (`PULSE-FR-030`) and the page of one round (`PULSE-FR-036`).

## 1. Problem

The deck lists the rounds of the person, one row for each round. A person who wants
to see what this week looked like reads a long list, and cannot see which hours of
which days held an answer. A day with three check-ins and a day with none look the
same in the list.

Pulse later records more than the answers of a check-in: a Swarm check-in, a flight.
The person then wants all of them on one calendar, and each source shown or hidden on
its own.

## 3. Out of scope

- An event of another source. Swarm check-ins and flights come with their own import.
- An event with a duration, for example a flight. It waits for the first such source.
- A round with no value, declined or expired. The list of rounds shows it (`PULSE-FR-035`).
- A new event, a change, or a delete from the calendar.
- An update of an open page when a round records a value. The next view reads it.
- A filter by check-in, by question, or by value.
- An export of the calendar, or a sync with another calendar service.
- The calendar on Telegram or on the widget of today.

## 4. Definitions

| Term     | Meaning                                                                                      |
| -------- | -------------------------------------------------------------------------------------------- |
| calendar | The page of the deck that places the events of a person on the days and the hours of a view. |
| event    | One thing that happened to the person at one moment. Today an event is a round with a value. |
| view     | The period that the calendar shows: one month, one week, or one day.                         |

## 5. Functional requirements

### What the calendar shows

### `PULSE-FR-091`

The calendar must show one event for each round of the person that holds at least one
value.

**Why:** An event marks a thing that happened. A round with no value recorded nothing.

**Examples:**

- Normal case: Morning is done with six values. The calendar shows one event.
- Limit case: Evening expired after three values. The calendar shows one event.
- Limit case: Midday is still started, with two values of five. The calendar shows one
  event with two values.
- Unwanted case: every question of Weekly was skipped. The calendar shows no event.

### `PULSE-FR-092`

An event of a round must sit at the moment of the occurrence of the round, in the time
zone of the person.

**Why:** A mood answered at 22:40 belongs to the Evening of 22:00 (`PULSE-FR-030`).

**Examples:**

- Normal case: Evening of 22:00 on 24 November, answered at 22:40, sits at 22:00 on
  24 November.
- Limit case: Nina changes the time zone of the profile from `Asia/Tbilisi` to
  `Europe/Berlin`. The Evening of 22:00 Tbilisi time now sits at 19:00.

### `PULSE-FR-093`

An event of a round must show the name of its check-in, the hour of its occurrence,
and the count of its values.

**Examples:**

- Normal case: "Evening, 22:00, 5 values".
- Limit case: a check-in renamed after the round shows the name it had when the round
  fired.

### The views

### `PULSE-FR-094`

The person must choose the view of the calendar: a month, a week, or a day.

### `PULSE-FR-095`

The week and the day must place each event at its hour. Two events at the same hour
must both show, and neither hides the other.

**Examples:**

- Normal case: Morning of 09:00 and Midday of 13:00 sit four hours apart.
- Limit case: two check-ins at 18:00 on Sunday show side by side.

### `PULSE-FR-096`

The month must show the events of each day in the order of time. A day with more
events than its cell shows must show the count of the rest.

**Examples:**

- Normal case: 24 November shows Morning, Midday, and Evening, in that order.
- Limit case: a day with eight events shows three and "5 more". A press on "5 more"
  opens the day.

### `PULSE-FR-097`

A week must start on Monday. The month must show its weeks from Monday to Sunday.

**Why:** ISO 8601 starts a week on Monday.

### `PULSE-FR-098`

The calendar must open on the week of today, in the time zone of the person, with
today marked.

### `PULSE-FR-099`

The person must move to the previous period and to the next period of the view, and
back to the period that holds today.

**Examples:**

- Normal case: in the week of 23 November, "next" shows the week of 30 November.
- Limit case: in the month of December 2026, "next" shows January 2027.

### `PULSE-FR-100`

A press on a day in the month or in the week must open the view of that day.

### `PULSE-FR-101`

The address of the calendar must hold the view and the date. A reload, the back
button, or a copied link must open the same view of the same period.

**Why:** The person opens a round from the calendar and comes back to the same week.

**Examples:**

- Normal case: Nina opens a round from the week of 23 November, then presses back.
  The calendar shows the week of 23 November.
- Unwanted case: an address with a date that does not exist opens the week of today.

### The sources

### `PULSE-FR-102`

The calendar must show the events of each source of the person, under the name of the
source. Every source shows when the calendar opens.

**Why:** A later source joins the calendar with no change of the page.

**Examples:**

- Normal case: Nina has only events of rounds. The calendar lists one source,
  "Check-ins".
- Limit case: a source has no event in the period. It stays in the list.

### `PULSE-FR-103`

The person must hide the events of one source and show them again. A hidden source
stays hidden when the person changes the view or the period.

**Examples:**

- Normal case: Nina hides "Check-ins". The week shows no event.
- Limit case: Nina moves to the next month while "Check-ins" is hidden. It stays
  hidden.

### The details of an event

### `PULSE-FR-104`

A press on an event of a round must show the questions of the round in the order of
the round. Each question shows its value, or shows that it was skipped, that it
expired, or that it was never asked.

**Why:** The person reads the answers without a move away from the calendar.

**Examples:**

- Normal case: Evening shows five values and one skipped question.
- Limit case: Midday expired after two values. It shows two values, one expired
  question, and two questions never asked.

### `PULSE-FR-105`

The details of an event of a round must link to the page of that round.

## 6. Non-functional requirements

### `PULSE-NFR-009`

For a month that holds 300 events, the calendar must draw every event less than
1 second after the person moves to that month. Measure on the local network of the
hub, from the press of the move to the last event on the screen.

**Why:** Ten events a day covers the check-ins and a later source of Swarm check-ins.

## 7. Invariants

### `PULSE-INV-009`

An event of a round shows the same moment as the round in the list of rounds, and as
its location value on the map.

**Why:** Three pages that disagree on the hour of one answer leave the person unsure
which page is wrong.

## 8. Constraints from the guidelines

| Rule      | Guideline | Effect on this feature                                                              |
| --------- | --------- | ----------------------------------------------------------------------------------- |
| `UI-005`  | Web UI    | The calendar is a new route of the pulse remote and a navigation entry.             |
| `UI-007`  | Web UI    | The events reach the deck through the API client of the host.                       |
| `UI-008`  | Web UI    | The link of `PULSE-FR-105` and the address of `PULSE-FR-101` are built with `href`. |
| `OWN-004` | Ownership | An event is personal. The calendar reads the events of the acting user alone.       |
| `SEC-013` | Security  | The calendar needs a permission of its own, which reads the events of pulse.        |
| `RES-005` | REST      | A view spans at most six weeks, so the events of one view answer in one list.       |

## 9. Open questions

| #   | Question                                     | Owner  | Answer                                                                     |
| --- | -------------------------------------------- | ------ | -------------------------------------------------------------------------- |
| 1   | A new key, or a file of `PULSE`?             | Temuri | A file of `PULSE`, as the map.                                             |
| 2   | Which views?                                 | Temuri | A month, a week, and a day (`PULSE-FR-094`).                               |
| 3   | What is one event of the check-ins?          | Temuri | One round with at least one value (`PULSE-FR-091`).                        |
| 4   | What does a press on an event do?            | Temuri | It shows the answers, with a link to the round (`PULSE-FR-104`, `FR-105`). |
| 5   | Does an event have a duration now?           | Temuri | No. A duration waits for the first source of flights.                      |
| 6   | The moment of the occurrence, or the answer? | Temuri | The occurrence (`PULSE-FR-092`).                                           |
| 7   | Which view does the calendar open with?      | Temuri | The week of today (`PULSE-FR-098`).                                        |

## Retired identifiers

This file has no retired identifier.
