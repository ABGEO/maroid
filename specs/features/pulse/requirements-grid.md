---
id: PULSE
title: The year grid of the days of a person
type: requirements
status: approved
created: 2026-12-06
updated: 2026-12-06
approved_by: Temuri
approved_on: 2026-12-06
constrained_by: [UI, OWN, SEC, RES]
---

# Requirements: The year grid of the days of a person

[`requirements-catalog.md`](requirements-catalog.md) holds the data page and its chart
(`PULSE-FR-033`). [`requirements-calendar.md`](requirements-calendar.md) holds the
definition of an event.

## 1. Problem

The data page draws the values of one question over 7 to 365 days. A person who wants
to see a whole year, or to see the days with no record, reads a chart of 365 points and
cannot tell a quiet month from a busy one. The answers, the Swarm check-ins, the
flights, and the Health values each live on their own page, so the activity of a year
shows nowhere at once.

## 3. Out of scope

- The year in the address of the page. A reload opens the current year.
- A hide of one source in the activity grid.
- A streak, a comparison between days, or a correlation between two sources.
- A grid of a span that is not one calendar year.
- A grid of the weather, or a grid of a place.
- The day chart of `PULSE-FR-033` for Swarm or for flights.
- The grid on Telegram, on the widget of today, or as an image.

## 4. Definitions

| Term          | Meaning                                                                                                        |
| ------------- | -------------------------------------------------------------------------------------------------------------- |
| grid          | A drawing of one calendar year with one cell for each day, a column for each week, and a row for each weekday. |
| activity grid | The grid of the count of events of each day, from every source.                                                |
| source grid   | The grid of the one subject the person picks: a question, the Swarm check-ins, or the flights.                 |
| shade         | One of four strengths of a color, from light to dark, that a cell takes from its value.                        |

## 5. Functional requirements

### The grids

### `PULSE-FR-176`

The data page must show the activity grid of one calendar year above the source grid.

### `PULSE-FR-177`

A day of the activity grid must count each event of the person on that day once, from
every source.

**Why:** The person reads how much happened, and a round of six answers is one thing
that happened.

**Examples:**

- Normal case: Evening with five values, two Swarm check-ins, and one flight count 4.
- Limit case: the steps and the weight of the day from Apple Health count 2.
- Unwanted case: Midday expired with no value. It counts 0 (`PULSE-FR-091`).

### `PULSE-FR-178`

The person must pick the subject of the source grid: one question, the Swarm
check-ins, or the flights. The Swarm check-ins and the flights show as subjects only
when the person holds at least one of them.

**Examples:**

- Normal case: Nina picks Mood. The source grid shows the days of Mood.
- Limit case: Nina never connected JetLovers. The subjects hold no "Flights".

### `PULSE-FR-179`

A week column must start on Monday, and each month must carry its name above its
first week.

### `PULSE-FR-180`

The grids must open on the current year in the time zone of the person. The person
must move to the previous year and to the next year, and both grids move together.

**Examples:**

- Normal case: on 6 December 2026, the grids open on 2026. "Previous" shows 2025.
- Limit case: the first event of Nina is from 2024. "Previous" stops at 2024.
- Limit case: "Next" stops at the current year.

### `PULSE-FR-181`

A day after today must show as a day that has not come yet, distinct from a day with
no value.

### The cells

### `PULSE-FR-182`

A day with no value must show empty, distinct from a day with the lowest value.

**Why:** A day with no mood answer and a day with mood 0 tell the person different
things.

### `PULSE-FR-183`

A cell of a count or a number must take one of four shades. A higher value never takes
a lighter shade than a lower value. The shades divide the days with a value of the
shown year into four parts of near equal size.

**Why:** A quiet year and a busy year both use every shade.

**Examples:**

- Normal case: the busy days of 2026 hold 1 to 12 activities. A day with 12 takes the
  darkest shade, a day with 1 the lightest.
- Limit case: every day with a value holds 1. Every such day takes the same shade.

### `PULSE-FR-184`

A cell of a scale must take its shade from the place of the mean of the day between
the lowest and the highest value of the question.

**Why:** Mood 4 means the same in a good year and in a bad year.

**Examples:**

- Normal case: Mood runs from 0 to 5. A day with the mean 4.5 takes the darkest shade.
- Limit case: a day with the mean 0 takes the lightest shade, not the empty cell.

### `PULSE-FR-185`

A cell of a yes or no must show yes, no, or both, each in its own color.

**Examples:**

- Normal case: Gym answered yes once shows yes.
- Limit case: Alcohol answered yes at Midday and no at Evening shows both.

### `PULSE-FR-186`

A cell of a choice must show the choice that the day holds most often, in the color of
that choice. A tie goes to the choice that comes first in the question.

**Examples:**

- Normal case: Weather of the mood holds "Sunny" twice and "Rain" once. The cell shows
  "Sunny".
- Limit case: "Sunny" once and "Rain" once. The cell shows the one that comes first.

### `PULSE-FR-187`

A cell of a text, a location, the Swarm check-ins, or the flights must take its shade
from the count of the day, as `PULSE-FR-183` gives.

### `PULSE-FR-188`

Each grid must show a legend of its shades or of its colors. A legend of a choice
names each choice.

### `PULSE-FR-189`

Each cell must name its date and its value in text that a screen reader reads.

**Examples:**

- Normal case: "12 Mar 2026: 4 activities".
- Limit case: "13 Mar 2026: no value".

### `PULSE-FR-190`

Each grid must show the total of the shown year: the count of its values and the count
of its days with a value.

**Examples:**

- Normal case: "312 activities on 140 days".
- Limit case: a year with no value shows "No activity in 2023".

### The details of a day

### `PULSE-FR-191`

A press on a day of the activity grid must show the events of that day, oldest first.
An event of a round links to the page of that round.

### `PULSE-FR-192`

A press on a day of the source grid of a question must show the values of that day,
oldest first. A value of a round links to the page of that round.

### `PULSE-FR-193`

A press on a day of the source grid of the Swarm check-ins or of the flights must show
the Swarm check-ins or the flights of that day.

### `PULSE-FR-194`

A press on a day with no value, or on a day after today, must show nothing.

## 6. Non-functional requirements

### `PULSE-NFR-018`

For a year that holds 5,000 events, both grids must draw less than 1 second after the
person moves to that year. Measure on the local network of the hub, from the press of
the move to the last cell on the screen.

**Why:** Ten check-ins and Swarm check-ins a day, with a few Health values, for one year.

## 7. Invariants

### `PULSE-INV-022`

The count of a day in the activity grid equals the count of events that the calendar
shows on that day with every source shown.

**Why:** Two pages that disagree on one day leave the person unsure which page is wrong.

## 8. Constraints from the guidelines

| Rule      | Guideline | Effect on this feature                                                                     |
| --------- | --------- | ------------------------------------------------------------------------------------------ |
| `UI-005`  | Web UI    | The Swarm check-ins and the flights take a path of the data page, with no entry.           |
| `UI-007`  | Web UI    | The counts reach the deck through the API client of the host.                              |
| `UI-008`  | Web UI    | The links of `PULSE-FR-191` and `PULSE-FR-192` are built with `href`.                      |
| `OWN-004` | Ownership | An event is personal. The grids read the events of the acting user alone.                  |
| `SEC-013` | Security  | The activity grid reads every source, as the calendar does.                                |
| `RES-005` | REST      | A year holds up to 366 days, so its counts answer in pages that the deck reads to the end. |

## 9. Open questions

| #   | Question                                        | Owner  | Answer                                                          |
| --- | ----------------------------------------------- | ------ | --------------------------------------------------------------- |
| 1   | Where does the grid live?                       | Temuri | The data page, above the day chart (`PULSE-FR-176`).            |
| 2   | Which period?                                   | Temuri | One calendar year, with previous and next (`PULSE-FR-180`).     |
| 3   | Which data?                                     | Temuri | An activity grid of every source, and a source grid (`FR-178`). |
| 4   | What is one activity?                           | Temuri | One event, as the calendar counts it (`PULSE-FR-177`).          |
| 5   | How dark is a cell?                             | Temuri | Four shades from the spread of the year (`PULSE-FR-183`).       |
| 6   | Which weekday starts a week?                    | Temuri | Monday (`PULSE-FR-179`).                                        |
| 7   | What does a press on a day do?                  | Temuri | It shows the details of the day (`PULSE-FR-191` to `FR-194`).   |
| 8   | Does a scale shade from the year or its limits? | Temuri | From the limits of the question (`PULSE-FR-184`).               |

## Retired identifiers

This file has no retired identifier.
