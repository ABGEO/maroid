---
id: PULSE
title: The Apple Health values of a person
type: requirements
status: approved
created: 2026-12-01
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-12-01
constrained_by: [SEC, OWN, ERR, DAT, UI]
---

# Requirements: The Apple Health values of a person

[`requirements-catalog.md`](requirements-catalog.md) defines a question and a value.
[`requirements-calendar.md`](requirements-calendar.md) defines the calendar.
[`APIKEY`](../apikey/requirements.md) defines an API key.

## 1. Problem

The iPhone of a person counts their steps, their sleep, and their heart rate every day
in Apple Health. The answers of pulse tell how a day felt, and these numbers tell how
the body did. Apple Health offers no service that another app reads from the outside.
Only the phone itself reads the data, so the phone must send it.

## 2. Users

- A person creates a metric in the deck for each kind of Apple Health data they want,
  and names the number question that it feeds.
- The same person builds a shortcut on their iPhone that reads Apple Health each
  morning and sends the values of the day before to pulse with an API key.
- The person reads the values on the pages of the question.

## 3. Out of scope

- A rule for a value beyond the limits of its question, such as whole numbers only.
- A read of Apple Health by the hub. The phone always sends.
- A shortcut that pulse ships or signs. The deck gives the steps to build one.
- A value of a metric for a part of a day, or a single sample of Apple Health.
- A question that a check-in asks and Apple Health also feeds.
- A check-in that skips a question because Apple Health filled it.
- A move of the values of a question to another question.
- A message on Telegram when the values stop.
- A Health value on the widget of today.

## 4. Definitions

| Term         | Meaning                                                                                      |
| ------------ | -------------------------------------------------------------------------------------------- |
| Apple Health | The health app of the iPhone, and the store of its data on the phone.                        |
| metric       | One kind of Apple Health data that a person defines: a key and the number question it feeds. |
| key          | The name of a metric that a push carries, such as `steps`. The person chooses it.            |
| push         | One request that sends a list of Health values to pulse.                                     |
| item         | One entry of a push: the key of a metric, a date, and a value.                               |
| Health value | A value of a question that a push recorded. It has a day, and no round.                      |
| last receipt | The latest moment at which pulse stored a Health value of a metric for the person.           |

## 5. Functional requirements

### The metric

### `PULSE-FR-148`

A person must create a metric with a key and a question.

**Examples:**

- Normal case: Nina creates the metric `steps` for the question "Steps".
- Normal case: Nina creates the metric `resting_heart_rate` for the question "Resting
  heart rate". The shortcut sends it the next morning, with no change to pulse.
- Unwanted case: Nina types the key `Steps today`. The deck refuses, and says which
  characters a key takes.

### `PULSE-FR-149`

The question of a metric must be of the type number.

**Examples:**

- Normal case: Nina creates the question "Steps", a number from 0 to 100000, and
  creates the metric `steps` for it.
- Unwanted case: Nina chooses the scale "How is your energy?" for `steps`. The deck
  refuses, and says that only a number takes a metric.

### `PULSE-FR-150`

A person must change the key and the question of a metric. The values stay on the
question that held them.

**Examples:**

- Normal case: Nina moves `steps` to "Steps 2027". "Steps" keeps every value up to
  that moment, and the next push goes to "Steps 2027".

### `PULSE-FR-151`

A person must delete a metric. The values stay on the question.

### `PULSE-FR-152`

Pulse must refuse a metric for a question that a check-in asks.

**Why:** A series has one source. Two sources on one day give two values that
disagree.

**Examples:**

- Unwanted case: Nina chooses a question that Evening asks. The deck refuses, and
  names Evening.

### `PULSE-FR-153`

Pulse must refuse to add a question that a metric feeds to a check-in.

### `PULSE-FR-154`

Pulse must refuse a metric for an archived question.

### `PULSE-FR-173`

The key of a metric must hold 1 to 32 characters: lowercase letters, digits, and `_`,
with a letter first.

**Why:** The person types the key into the shortcut. A plain key survives a copy into
JSON with no escape.

### The push

### `PULSE-FR-155`

Pulse must accept a push from a request that carries an API key of the person. The
Health values belong to the user of the key.

### `PULSE-FR-156`

A push must hold from 1 to 1000 items. Pulse must refuse a push outside these bounds.

**Why:** 1000 items hold almost three years of one metric, so one push backfills a
long history.

### `PULSE-FR-157`

Pulse must store every item of a push, or none of them.

**Why:** A shortcut shows one answer. A part stored and a part refused leaves the
person unsure what to send again.

### `PULSE-FR-158`

Pulse must refuse a push that holds an item of one of these kinds:

| Kind of item                                             | Example                                     |
| -------------------------------------------------------- | ------------------------------------------- |
| A key that names no metric of the person                 | `heart_rate`, which Nina never created      |
| A metric whose question is archived                      | Nina archived "Steps" after she created it  |
| An item with no value                                    | `{"metric": "steps", "date": "2026-11-30"}` |
| A value outside the limits of the question of the metric | `120000` for a number from 0 to 100000      |
| A date that is not a calendar date                       | `2026-02-30`                                |
| A date after today in the time zone of the person        | Tomorrow                                    |
| A key and a date that an earlier item of the push holds  | Two items of `steps` for 2026-11-30         |

### `PULSE-FR-159`

The answer to a refused push must name the position of each refused item in the list,
and the kind of item from `PULSE-FR-158`.

**Why:** The shortcut shows the answer, and the person fixes the item that it names.

### `PULSE-FR-160`

Pulse must accept an item for today and for any past date.

**Examples:**

- Normal case: at 09:30 on 1 December, the shortcut sends `steps` of 30 November.
- Limit case: at 14:00 on 1 December, Nina sends `steps` of 1 December by hand. Pulse
  stores the count so far.
- Limit case: a second shortcut sends the steps of every day of 2024. Pulse stores
  each one.
- Unwanted case: Nina sends `steps` of 2 December on 1 December. Pulse refuses the push.

### `PULSE-FR-161`

An item for a metric and a date that already hold a Health value must replace that
value.

**Why:** The watch sends its steps to the phone late, and a shortcut retries a request
that timed out. The latest count of a day is the best one.

**Examples:**

- Normal case: Nina sends `steps` of 1 December at 14:00, then the shortcut sends it
  again at 09:30 on 2 December. The question holds the second count alone.
- Limit case: the shortcut sends the same push twice. The question holds one value
  for each date.

### `PULSE-FR-162`

Pulse must accept a push while pulse is off, and while pulse is paused.

**Why:** Off and pause stop the check-ins on Telegram. The steps still happen.

### `PULSE-FR-163`

The day of a Health value must be the date of its item, in every time zone of the
person.

**Why:** The phone sums the steps of a day in the time zone of the phone. Pulse cannot
divide that sum again.

**Examples:**

- Limit case: Nina sends `steps` of 30 November from Tbilisi, then changes the time
  zone of the profile to `America/Chicago`. The value stays on 30 November.

### The deck

### `PULSE-FR-164`

The deck must show a Health value with its date and no hour, wherever it shows the
values of a question.

### `PULSE-FR-165`

The deck must show "Data from Apple Health" on a Health value, wherever it shows one.

### `PULSE-FR-166`

The deck must have an Apple Health page under Setup that lists each metric of the
person with its question and its last receipt, as the Check-ins page lists each
check-in. The page must add, change, and delete a metric.

**Examples:**

- Normal case: "steps, Steps, last value 2 December 09:31", with Edit and Delete.
- Limit case: a new metric with no push yet shows "No value yet".
- Limit case: a person with no metric sees an empty list and the button to add one.

### `PULSE-FR-167`

The Apple Health page must show the address of a push, one example of a push in full,
and the steps to build the shortcut and its automation.

**Why:** The person builds the shortcut by hand, and needs every value it sends.

### `PULSE-FR-168`

The deck must warn that a metric stopped when 48 hours pass after the later of its
last receipt and the moment its question was set.

**Why:** The shortcut fails in silence on the phone. One missed morning is normal, two
are not.

**Examples:**

- Normal case: the last receipt is 1 December 09:31. On 3 December at 09:32 the
  warning shows.
- Limit case: Nina creates `steps` at 10:00 and sends nothing. The warning shows two
  days later at 10:00.
- Limit case: on 3 December Nina backfills the steps of 2024. The warning goes, because
  the backfill is a receipt.

### `PULSE-FR-169`

The warning of `PULSE-FR-168` must show on the Apple Health page and on the page Data
of the question of the metric.

### `PULSE-FR-174`

The question form must show which metric feeds a question, and must not change it.

**Why:** The Apple Health page is the one place that changes a metric, as the
Check-ins page is the one place that puts a question in a round.

### The calendar

### `PULSE-FR-170`

The calendar must show one event for each Health value of the person, under the
source "Apple Health", with the prompt of the question and the value.

**Examples:**

- Normal case: 30 November shows Morning, Evening, and "Steps: 8,421".

### `PULSE-FR-171`

An event of a Health value must have a day and no hour, and follow `PULSE-FR-146`.

### `PULSE-FR-172`

A press on an event of a Health value must show the prompt of the question, the value,
the date, and "Data from Apple Health", with a link to the page of the question.

## 6. Non-functional requirements

### `PULSE-NFR-017`

A push of 1000 items must receive its answer less than 2 seconds after the hub reads
the request. Measure at the hub, from the first byte of the request to the last byte
of the answer.

**Why:** A shortcut waits for the answer, and a backfill of three years is the largest
push.

## 7. Invariants

### `PULSE-INV-018`

A question holds at most one Health value for one date.

### `PULSE-INV-019`

A key names at most one metric of a person.

### `PULSE-INV-020`

A push writes Health values for the user of its API key alone. The Health values and
the metrics of a person are visible to that person alone.

### `PULSE-INV-021`

A question is fed by at most one metric.

## 8. Constraints from the guidelines

| Rule      | Guideline | Effect on this feature                                                                     |
| --------- | --------- | ------------------------------------------------------------------------------------------ |
| `SEC-014` | Security  | The push acts as the user of the key, in the workspace of the key, with their role.        |
| `SEC-005` | Security  | The route of a push takes the session cookie or an API key, as every route of a workspace. |
| `OWN-004` | Ownership | A metric and a Health value are personal, so their records are scoped to a user.           |
| `ERR-001` | Errors    | A refused push answers a problem body. `PULSE-FR-159` adds the refused items to it.        |
| `ERR-005` | Errors    | The `detail` of a refused push is a sentence that the person reads on the phone.           |
| `DAT-010` | Data      | The date of an item is a calendar date with no time zone (`PULSE-FR-163`).                 |
| `UI-005`  | Web UI    | The Apple Health page is a new route of the pulse remote and a navigation entry.           |

## 9. Open questions

| #   | Question                                         | Owner  | Answer                                                                |
| --- | ------------------------------------------------ | ------ | --------------------------------------------------------------------- |
| 1   | Which metrics does pulse take?                   | Temuri | Each metric that the person creates (`PULSE-FR-148`). Steps is first. |
| 2   | Where does a Health value land?                  | Temuri | In the question of its metric (`PULSE-FR-149`).                       |
| 3   | One value per day or raw samples?                | Temuri | One value per day. The shortcut sums the day.                         |
| 4   | What does a second push for the same day do?     | Temuri | It replaces the value (`PULSE-FR-161`).                               |
| 5   | Which dates does pulse refuse?                   | Temuri | A future date alone (`PULSE-FR-160`).                                 |
| 6   | Does a check-in ask the question of a metric?    | Temuri | No (`PULSE-FR-152`, `PULSE-FR-153`).                                  |
| 7   | Where do the values go after a new question?     | Temuri | They stay on the old question (`PULSE-FR-150`).                       |
| 8   | Does a Health value show on the calendar?        | Temuri | Yes, as an event with a day and no hour (`PULSE-FR-170`).             |
| 9   | Does pulse off or paused refuse a push?          | Temuri | No (`PULSE-FR-162`).                                                  |
| 10  | When does the deck warn that the values stopped? | Temuri | 48 hours after the last receipt, in the deck alone (`PULSE-FR-168`).  |
| 11  | Where does a person manage a metric?             | Temuri | On a Setup page like Check-ins (`PULSE-FR-166`, `PULSE-FR-174`).      |

## Retired identifiers

This file has no retired identifier.
