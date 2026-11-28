---
id: PULSE
title: The check-ins of a person, the place and the weather of a location
type: requirements
status: approved
created: 2026-11-28
updated: 2026-11-28
approved_by: Temuri
approved_on: 2026-11-28
constrained_by: [EXT, CFG, OWN, JOB, DAT, UI]
---

# Requirements: The place and the weather of a location

[`requirements.md`](requirements.md) holds the definitions. A location value is a
value of a question of the type location (`PULSE-FR-034`).

## 1. Problem

A location value shows two numbers and a map link. A person who reads a month of
values cannot tell where they were on each day without opening each map. The person
also wants to know the weather of each day, to read their mood and their sleep next
to it later.

## 3. Out of scope

- A place or a weather for a value that is not a location.
- A refresh of a place or of a day weather that pulse recorded.
- A correction of a place or of a day weather by the person.
- A chart, a count, or a filter by place or by weather.
- The place or the weather on Telegram or on the widget of today.
- A forecast, or the weather of one hour.
- A lookup that one person shares with another person.

## 4. Definitions

| Term           | Meaning                                                                                          |
| -------------- | ------------------------------------------------------------------------------------------------ |
| place          | The city, the region, and the country around a location, as the place source names them.         |
| place source   | The external service that names the place of a coordinate.                                       |
| weather source | The external service that gives the weather of one day at one coordinate.                        |
| local day      | The calendar day of the occurrence of a location value, in the time zone of the location itself. |
| day weather    | The weather of the local day at a location: the values of `PULSE-FR-054`.                        |
| lookup         | One attempt to record the place, or the day weather, of one location value.                      |

## 5. Functional requirements

### The place

### `PULSE-FR-050`

Pulse must record the place of each location value.

**Examples:**

- Normal case: Nina shares a location in Vake. Pulse records Tbilisi, Tbilisi, Georgia.
- Limit case: Nina shares a location in a village. The village is the city of the place.

### `PULSE-FR-051`

A place must hold a city, a region, a country, and the two-letter code of the
country. A part that the place source does not name stays empty.

**Examples:**

- Limit case: a location on a mountain road outside any town. The place holds the
  region and the country, and no city.

### `PULSE-FR-052`

Pulse must record that a location has no place when the place source finds none.
Pulse must not look up the place of that value again.

**Examples:**

- Normal case: Nina shares a location on a ferry in the Black Sea. The value has no
  place, and its day weather still records.

### The day weather

### `PULSE-FR-053`

Pulse must record the day weather of each location value, for its local day.

**Why:** The weather of the day matters where the person was, not where their
profile is.

**Examples:**

- Normal case: Nina in Tbilisi answers "Evening" of 22:00 on 24 November. Pulse
  records the weather of 24 November in Tbilisi.
- Limit case: Nina's profile is in `Asia/Tbilisi`, and Nina is in New York. "Evening"
  of 22:00 Tbilisi time is 13:00 in New York. Pulse records the weather of that day in
  New York.
- Limit case: "Evening" of 23:30 gets its answer at 00:20. The local day is the day of
  the occurrence.

### `PULSE-FR-054`

A day weather must hold these values:

| Value             | Unit               |
| ----------------- | ------------------ |
| Temperature, max  | °C                 |
| Temperature, min  | °C                 |
| Temperature, mean | °C                 |
| Precipitation     | mm                 |
| Snowfall          | cm                 |
| Sunshine          | hours              |
| Wind speed, max   | km/h               |
| Condition         | one of the 8 below |

The condition is one of: clear, partly cloudy, overcast, fog, drizzle, rain, snow,
or thunderstorm.

### When pulse looks up

### `PULSE-FR-055`

Pulse must look up the place and the day weather of a location value only after its
local day ends.

**Why:** The weather of a day in progress is not complete. One lookup after the end
of the day records the whole day.

**Examples:**

- Normal case: Nina answers at 22:00 on 24 November in Tbilisi. The lookups run after
  00:00 on 25 November, Tbilisi time.
- Unwanted case: Nina opens the value at 23:00 on 24 November. The deck shows that the
  place and the weather are not known yet.

### `PULSE-FR-056`

Pulse must look up every location value that has no place, or no day weather,
whatever the age of the value. `PULSE-FR-057` limits the day weather.

**Why:** A hub that is down at midnight must lose no day. Values recorded before this
feature get a place and a day weather too.

**Examples:**

- Normal case: the worker is down from 25 to 27 November. Its first run after the
  restart looks up the values of 24, 25, and 26 November.

### `PULSE-FR-057`

Pulse must record the day weather as unknown, with no lookup, when the local day ended
more than 90 days before pulse first looks it up.

**Why:** The weather of an older day needs a second interface of the weather source.

**Examples:**

- Normal case: an answer of 24 November gets its first lookup on 25 November. Its day
  weather records.
- Unwanted case: a value of 1 May gets its first lookup on 29 November. Its place
  records, and its day weather is unknown.

### `PULSE-FR-058`

Pulse must retry a lookup that fails.

**Examples:**

- Normal case: the weather source answers with status 503 on 25 November, and answers
  on 26 November. The day weather records on 26 November.

### `PULSE-FR-059`

Pulse must stop a lookup that fails for 7 days, counted from its first failure. Pulse
then records the place, or the day weather, as unknown.

**Why:** A coordinate that a source always refuses must not retry forever.

**Examples:**

- Unwanted case: the place source fails from 25 November to 2 December. The place is
  unknown from 2 December. The day weather of the value is not affected.

### `PULSE-FR-060`

The place and the day weather of one value must not wait for each other. A failure of
one must not delay the other.

### `PULSE-FR-061`

Pulse must log each failed lookup with the value, the source, and the reason.

**Why:** The log is the only trace of an outage until the 7 days pass.

### `PULSE-FR-062`

Pulse must look up nothing for a person who turned pulse off. A pause must not stop a
lookup.

**Why:** A person who turned pulse off expects no work from it (`PULSE-FR-002`). A
pause stops the questions, not the record of the earlier answers.

**Examples:**

- Normal case: Nina pauses pulse for a week. The values of the days before the pause
  get their place and day weather.
- Limit case: Nina turns pulse off for a month, then on. The values that waited get
  their lookups after the turn-on.

### The deck

### `PULSE-FR-063`

The deck must show the place next to each location value, as its city, region, and
country. It leaves out an empty part, and a region with the name of the city.

**Examples:**

- Normal case: "Tbilisi, Georgia" when the city and the region share a name.
- Limit case: "Kakheti, Georgia" for a place with no city.

### `PULSE-FR-064`

The deck must show the day weather next to each location value: the condition, the
max and the min temperature, and the precipitation.

### `PULSE-FR-065`

The deck must show the state of a place and of a day weather that pulse did not
record:

| State    | When                                                                                      |
| -------- | ----------------------------------------------------------------------------------------- |
| Not yet  | The local day has not ended, or a lookup still runs.                                      |
| Unknown  | The lookup stopped after 7 days (`PULSE-FR-059`), or the day is too old (`PULSE-FR-057`). |
| No place | The place source found no place (`PULSE-FR-052`).                                         |

### `PULSE-FR-066`

The deck must name the source of the place data, and the source of the weather data,
wherever it shows a place or a day weather.

**Why:** The licences of the default sources demand the attribution.

### The sources

### `PULSE-FR-067`

Pulse must read the address of the place source, and of the weather source, from its
configuration. With no address set, pulse uses the default source.

**Why:** The default place source limits heavy use. A second source with the same
interface replaces it with no change to the code.

### `PULSE-FR-068`

Pulse must name Maroid as the client in each request to the place source.

**Why:** The usage policy of the default place source refuses a request that names
no client.

## 6. Non-functional requirements

### `PULSE-NFR-003`

Pulse must record the place and the day weather of a location value less than 2
hours after its local day ends, while the worker runs and both sources answer.
Measure from midnight at the location to the record of the second of the two.

### `PULSE-NFR-004`

Pulse must send at most 4 requests per minute to the place source from one worker
process.

**Why:** The usage policy of the default place source limits a script that runs at
regular intervals to 4 requests per minute.

### `PULSE-NFR-005`

For one person, pulse must send at most one place request for each area of 0.01
degree of latitude by 0.01 degree of longitude, and at most one weather request for
each local day in that area.

**Why:** A person answers from home most days. The usage policy of the default place
source demands a local copy.

### `PULSE-NFR-006`

Pulse must find the time zone of a location with no request to an external service.

**Why:** Pulse needs the time zone to know when the local day ends, before any lookup
runs. `PULSE-NFR-005` leaves no request for it.

### `PULSE-NFR-007`

For a person with no location value to look up, a run must write no record and call
no external service.

**Why:** The run repeats every hour for every active user of the instance.

## 7. Invariants

### `PULSE-INV-005`

A place, a day weather, "no place", and "unknown" never change once pulse records them.

### `PULSE-INV-006`

No request to the place source or to the weather source carries a coordinate more
precise than 0.01 degree, or the identity of a person.

**Why:** 0.01 degree is about 1 km. It names the city and the weather, and it does not
name the house.

### `PULSE-INV-007`

The place and the day weather of a value are visible to the person of the value alone.

## 8. Constraints from the guidelines

| Rule      | Guideline         | Effect on this feature                                                        |
| --------- | ----------------- | ----------------------------------------------------------------------------- |
| `EXT-001` | External services | The clients of the two sources live in `service/`.                            |
| `EXT-005` | External services | A status that is not a success is a failed lookup, not an empty place.        |
| `CFG-005` | Configuration     | The addresses of the sources come from the configuration of the plugin.       |
| `CFG-007` | Configuration     | The addresses are values of the installation, not of a person.                |
| `OWN-004` | Ownership         | A place and a day weather are personal, so their tables are scoped to a user. |
| `OWN-009` | Ownership         | The run of the lookups acts for each active user. It reads no workspace.      |
| `JOB-006` | Jobs              | A slow run skips the next one. The next run after it catches up.              |
| `DAT-010` | Data              | The end of a local day is stored as a moment in UTC.                          |
| `UI-005`  | Web UI            | The place and the weather show on the existing routes of the pulse remote.    |

## 9. Open questions

| #   | Question                                                                                   | Owner  | Answer                                                               |
| --- | ------------------------------------------------------------------------------------------ | ------ | -------------------------------------------------------------------- |
| 1   | A new key, or a file of `PULSE`?                                                           | Temuri | A file of `PULSE`, as the widget.                                    |
| 2   | Which weather values?                                                                      | Temuri | The 8 values of `PULSE-FR-054`.                                      |
| 3   | How long does a failed lookup retry?                                                       | Temuri | 7 days from the first failure, then unknown.                         |
| 4   | Where does the person see the place and weather?                                           | Temuri | The deck, next to each location value. Not Telegram, not the widget. |
| 5   | When does a lookup run?                                                                    | Temuri | Once, after the local day of the location ends.                      |
| 6   | How does pulse know when the local day ends before it knows the time zone of the location? | Temuri | From data that pulse holds, with no request (`PULSE-NFR-006`).       |
| 7   | Does the day weather of any age record?                                                    | Temuri | The last 90 days only (`PULSE-FR-057`).                              |
| 8   | Does the limit of the place source hold for the instance, or for one worker process?       | Temuri | For one worker process (`PULSE-NFR-004`). One worker runs today.     |

## Retired identifiers

This file has no retired identifier.
