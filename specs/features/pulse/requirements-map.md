---
id: PULSE
title: The map of the location values of a person
type: requirements
status: approved
created: 2026-11-29
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [UI, OWN, CFG, SEC, RES]
---

# Requirements: The map of the location values of a person

[`requirements.md`](requirements.md) holds the definitions. A location value is a
value of a question of the type location (`PULSE-FR-034`). Its place and its day
weather come from [`requirements-place.md`](requirements-place.md).

## 1. Problem

The deck lists the location values of one question, one row for each value. A person
who wants to see where they were this month reads a list of cities and opens a map
for each row. The list cannot show a trip, a city visited twice, or the spread of a
year.

Pulse later records location values from more sources than a check-in. The person
then wants all of them on one map, and each source shown or hidden on its own.

## 3. Out of scope

- A line between two location values. Only a flight draws a line (`PULSE-FR-141`).
- A path that joins the values in the order of time.
- A heat map, a count by country, or a chart of the places.
- The import of a value from another service. `requirements.md` keeps it out.
- A filter by question, by place, by weather, or by check-in.
- A change or a delete of a value from the map.
- The map on Telegram or on the widget of today.
- A map background that the instance serves itself.
- An image or a file of the map.

## 4. Definitions

| Term           | Meaning                                                                                                                    |
| -------------- | -------------------------------------------------------------------------------------------------------------------------- |
| map            | The page of the deck that draws the location values of a person on a map background.                                       |
| map background | The picture of the world under the markers: land, water, roads, and names.                                                 |
| tile source    | The external service that gives the map background to the browser.                                                         |
| layer          | The location values of one source (`PULSE-FR-030`), the Swarm check-ins (`PULSE-FR-125`), or the flights (`PULSE-FR-141`). |
| marker         | The sign of one value, or of a group of values, at its point on the map.                                                   |
| group          | The values whose markers would overlap on the screen at the current zoom, drawn as one marker.                             |
| range          | The days from a first day to a last day, both included, in the time zone of the person, or every day.                      |

## 5. Functional requirements

### What the map shows

### `PULSE-FR-069`

The deck must show a map of the location values of the person, each value at its
latitude and longitude.

**Examples:**

- Normal case: Nina has 12 location values this month. The map draws 12 values.
- Limit case: Nina has no location value in the range. The map shows the world and
  says that no location falls in these days.

### `PULSE-FR-070`

The map must show the location values whose moment of occurrence falls in the range.
The map opens with the range of the last 30 days, today included.

**Examples:**

- Normal case: Nina sets the range from 1 to 7 November. The map draws the values of
  those 7 days.
- Limit case: "Evening" of 23:30 on 7 November in the time zone of Nina is in the range
  that ends on 7 November.
- Unwanted case: a first day after the last day is refused, and the map keeps the
  values of the range before it.

### `PULSE-FR-175`

The person must be able to choose every day as the range. The map then shows every
location value of the person. A range of any count of days is accepted.

**Why:** A person wants to see every place of every year at once.

**Examples:**

- Normal case: Nina holds values from March 2020 to today. She chooses every day, and
  the map draws the values of each year.
- Normal case: Nina sets the range from 1 January 2024 to 31 December 2025. The map
  draws the values of those 731 days.
- Unwanted case: every day holds more values than `PULSE-FR-072` allows. The range is
  refused, and the map keeps the values of the range before it.

### `PULSE-FR-072`

A range must hold at most 10,000 location values. A range that holds more is refused,
and the map asks for a shorter range.

**Why:** The map reads a range in one answer. The bound keeps that answer to a size
that the hub and the browser hold.

**Examples:**

- Normal case: a year of 4 values a day is 1,460 values and is accepted.
- Unwanted case: a year that holds 12,000 imported values is refused, and the map
  keeps the values of the range before it.

### `PULSE-FR-073`

The map must frame every value of the range when it opens and when the range changes.
A range with one value centers on it at the zoom of a city.

### The layers

### `PULSE-FR-074`

The map must hold one layer for each source of a location value of the person.
Every layer shows when the map opens.

**Why:** A later source of location values joins the map with no change of the page.

**Examples:**

- Normal case: Nina has only values of check-ins. The map holds one layer, "Check-ins".
- Limit case: a source holds values outside the range only. Its layer stays, with no
  marker.

### `PULSE-FR-075`

The person must be able to hide a layer and show it again. A hidden layer draws no
marker and counts in no group.

**Examples:**

- Normal case: Nina hides "Check-ins". The map draws no marker.
- Normal case: Nina changes the range while "Check-ins" is hidden. It stays hidden.

### The markers

### `PULSE-FR-076`

The map must draw a group as one marker with the count of its values. A closer zoom
must divide a group into the groups and the values it holds.

**Why:** A person answers from home most evenings, so most values share a point.

**Examples:**

- Normal case: 25 evenings at home and 3 in the office draw one marker "28" at the
  zoom of the country, and two markers "25" and "3" at the zoom of the street.
- Limit case: 25 values at the same latitude and longitude stay one group at the
  closest zoom.

### `PULSE-FR-077`

A press on the marker of one value must show the details of the value: the moment of
its occurrence in the time zone of the person, the name of its check-in, its place,
its day weather, and its latitude and longitude.

**Examples:**

- Normal case: "Evening, 24 November 22:00. Tbilisi, Georgia. Rain, 12° / 4°, 3.2 mm."
- Limit case: a value of today shows "Place not yet known" and "Weather not yet known".

### `PULSE-FR-078`

A press on a group at the closest zoom must list its values, newest first, each with
its details.

**Examples:**

- Normal case: Nina presses the group "25" at home at the closest zoom. The list holds
  25 values, the latest first.

### `PULSE-FR-079`

The details of a value of a round must link to that round in the history.

**Examples:**

- Normal case: Nina presses the link of "Evening, 24 November". The history opens on
  the questions of that round.
- Limit case: a value of a later source with no round shows no link.

### The map background

### `PULSE-FR-080`

The map must show the attribution that the tile source demands.

### `PULSE-FR-081`

The address of the tile source must come from the configuration of the installation.

**Why:** An operator who wants no request to leave the instance replaces the default
tile source with one that the operator runs.

## 6. Non-functional requirements

### `PULSE-NFR-008`

For a range with 5,000 location values, the map must draw its markers less than 2
seconds after the person changes the range. Measure on the local network of the hub,
from the change of the range to the last marker on the screen, with the map background
loaded.

## 7. Invariants

### `PULSE-INV-008`

A request to the tile source carries no value, no place, no day weather, and no
identity of the person. It names only the area that the screen shows.

**Why:** The tile source learns the area that the person looks at, which the owner
accepts. It must not learn which points are values.

## 8. Constraints from the guidelines

| Rule      | Guideline     | Effect on this feature                                                              |
| --------- | ------------- | ----------------------------------------------------------------------------------- |
| `UI-005`  | Web UI        | The map is a new route of the pulse remote and a navigation entry, not at the root. |
| `UI-007`  | Web UI        | The values of the map reach the deck through the API client of the host.            |
| `UI-008`  | Web UI        | The link of `PULSE-FR-079` is a deck address that `href` builds.                    |
| `OWN-004` | Ownership     | A location value is personal. The map reads the values of the acting user alone.    |
| `CFG-005` | Configuration | The address and the attribution of the tile source are keys of the plugin.          |
| `CFG-007` | Configuration | The tile source is a value of the installation, not of a person.                    |
| `SEC-013` | Security      | The map needs the permission that reads the values of pulse.                        |
| `RES-005` | REST          | `PULSE-FR-072` bounds a range, so it answers in one list.                           |

## 9. Open questions

| #   | Question                                    | Owner  | Answer                                                                  |
| --- | ------------------------------------------- | ------ | ----------------------------------------------------------------------- |
| 1   | A page of pulse, or a page of the hub?      | Temuri | A page of pulse. Later sources record their location values into pulse. |
| 2   | A new key, or a file of `PULSE`?            | Temuri | A file of `PULSE`.                                                      |
| 3   | Whose values does the map show?             | Temuri | The values of the person alone.                                         |
| 4   | What is one layer?                          | Temuri | The values of one source (`PULSE-FR-074`).                              |
| 5   | Which range does the map open with?         | Temuri | The last 30 days (`PULSE-FR-070`).                                      |
| 6   | How do the values of one point draw?        | Temuri | As a group with a count (`PULSE-FR-076`).                               |
| 7   | Does the browser call a public tile source? | Temuri | Yes, with the address in the configuration (`PULSE-FR-081`).            |
| 8   | Does a layer draw a line, for a flight?     | Temuri | Yes, the layer "Flights" (`PULSE-FR-141`).                              |
| 9   | How many values may one range hold?         | Temuri | 10,000, read in one answer (`PULSE-FR-072`).                            |
| 10  | May a range span more than 366 days?        | Temuri | Yes, and every day is a choice (`PULSE-FR-175`).                        |

## Retired identifiers

| ID             | Retired    | Reason                                                                                      |
| -------------- | ---------- | ------------------------------------------------------------------------------------------- |
| `PULSE-FR-071` | 2026-12-02 | `PULSE-FR-072` alone bounds an answer, so a range spans any count of days (`PULSE-FR-175`). |
