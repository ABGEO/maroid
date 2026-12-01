---
id: PULSE
title: The Apple Health values of a person, the scenarios
type: spec
status: approved
created: 2026-12-01
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-12-01
constrained_by: [TST]
requirements: features/pulse/requirements-health.md
---

# Specification: The scenarios of the Apple Health values

[`spec-health.md`](spec-health.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves, and the clock is fixed at
2026-12-01 09:30 in `Asia/Tbilisi`. Nina holds the question "Steps", a number from 0
to 100000, in no check-in. Evening asks the question "Energy". Beka is a second user.
"`steps` feeds Steps" means Nina created the metric with the key `steps` for "Steps".
A push of `steps` for a date `D` and a value `N` reads `{"metric": "steps", "date": D,
"value": N}`.

### `PULSE-SC-159`

**Verifies:** `PULSE-FR-173`
**Layer:** unit

**When** `health.ValidKey` reads `steps`, `resting_heart_rate`, `a`, a key of 32
characters, `Steps`, `1steps`, `steps-day`, `steps today`, an empty key, and a key of
33 characters.
**Then** the first four pass, and the rest fail.

### `PULSE-SC-160`

**Verifies:** `PULSE-FR-148`, `PULSE-FR-149`, `PULSE-INV-019`, `PULSE-INV-021`
**Layer:** integration

**When** Nina calls `POST /health/metrics` with `steps` and "Steps". Then with `steps`
and the new number "Steps 2027". Then with `walk` and "Steps". Then with `mood` and the
scale "Mood". Then with `Steps!` and "Steps 2027".
**Then** the first answers 201 with a `Location`, an `ETag`, `linked_at` now, no
`received_at`, and `stale` false. The second answers 422 `#/key` "is the key of another
metric". The third answers 422 `#/question_id` "is fed by the metric steps". The fourth
answers 422 "names a question that is not a number". The fifth answers 422 `#/key`
"must be 1 to 32 lowercase letters, digits, or \_, with a letter first".
`health_metrics` holds one row.

### `PULSE-SC-161`

**Verifies:** `PULSE-FR-150`, `PULSE-INV-019`
**Layer:** integration

**Given** `steps` feeds Steps, which holds the values of 2026-11-28 and 2026-11-29, and
a push of the 29th set `received_at`.
**When** Nina calls `PUT /health/metrics/{steps}` with `steps` and the number "Steps
2027", with the `ETag` of her read. Then the same `PUT` with the old `ETag`. Then she
pushes `steps` of 2026-11-30.
**Then** the first answers 200 with "Steps 2027" and `linked_at` now, and `received_at`
stays. The second answers 412 `precondition-failed`. "Steps" keeps its two values.
"Steps 2027" holds the value of 2026-11-30.

### `PULSE-SC-162`

**Verifies:** `PULSE-FR-151`
**Layer:** integration

**Given** `steps` feeds Steps, which holds one value.
**When** Nina calls `DELETE /health/metrics/{steps}`, then pushes `steps`.
**Then** the delete answers 204, and "Steps" keeps its value. The push answers 422 with
`#/items/0/metric` "names no metric of yours". `GET /health` answers no metric.

### `PULSE-SC-163`

**Verifies:** `PULSE-FR-152`
**Layer:** integration

**When** Nina creates `energy` for the number "Energy" that Evening asks.
**Then** the answer is 422 with `#/question_id` "is asked by the check-in Evening", and
no row changes.

### `PULSE-SC-164`

**Verifies:** `PULSE-FR-153`
**Layer:** integration

**Given** `steps` feeds Steps.
**When** Nina calls `PUT /checkins/{Evening}` with "Steps" as its third question, then
`POST /checkins` with "Steps" alone.
**Then** both answer 422, with `#/question_ids/2` and `#/question_ids/0` "names a
question that Apple Health feeds". Evening keeps its questions.

### `PULSE-SC-165`

**Verifies:** `PULSE-FR-154`, `PULSE-FR-158`
**Layer:** integration

**Given** the archived number "Old steps", and `steps` feeds Steps.
**When** Nina creates `old` for "Old steps". Then Nina archives "Steps" and pushes.
**Then** the create answers 422 "names an archived question". The archive answers 200.
The push answers 422 with `#/items/0/metric` "names a metric whose question is
archived".

### `PULSE-SC-166`

**Verifies:** `PULSE-FR-149`, `PULSE-DD-077`
**Layer:** integration

**Given** `steps` feeds Steps, which holds no value.
**When** Nina changes the type of "Steps" to a scale. Then Nina deletes "Steps".
**Then** the change answers 409 `question-linked`, and the type stays. The delete
answers 204, and `health_metrics` holds no row.

### `PULSE-SC-167`

**Verifies:** `PULSE-FR-155`, `PULSE-INV-020`
**Layer:** integration

**Given** `steps` feeds Steps for Nina. Beka holds no metric.
**When** a request that acts as Nina, as an API key gives, pushes `steps` of 2026-11-30
and 8421.
**Then** the answer is 200 `{"stored": 1}`. "Steps" holds 8421 with the source
`apple_health`, no prompt, `occurred_at` 2026-11-30T00:00Z, and `answered_at` now.
Beka reads no row of `health_metrics` and no value of Nina with a direct `SELECT`.

### `PULSE-SC-168`

**Verifies:** `PULSE-FR-156`
**Layer:** integration

**When** Nina pushes 0 items, then 1001 items, then 1000 items of the 1000 days to
2026-11-30.
**Then** the first two answer 422 with `#/items` "must hold 1 to 1000 items" and store
nothing. The third answers 200 `{"stored": 1000}`.

### `PULSE-SC-169`

**Verifies:** `PULSE-FR-157`, `PULSE-FR-159`
**Layer:** integration

**When** Nina pushes three items: `steps` of 2026-11-29, `steps` of 2026-12-02, and
`steps` of 2026-11-30 with 120000.
**Then** the answer is 422 `validation-failed` with two items of `errors`, in order:
`#/items/1/date` "must be today or earlier in Asia/Tbilisi", and `#/items/2/value`
"must be from 0 to 100000, the limits of the question". "Steps" holds no value, and
`received_at` stays empty.

### `PULSE-SC-170`

**Verifies:** `PULSE-FR-158`, `PULSE-FR-159`
**Layer:** integration

**When** Nina pushes each kind of the table of `PULSE-FR-158` at the position 3, after
three valid items. Then she pushes the value `"8421"`.
**Then** each answer is 422 with one item of `errors`, whose pointer and detail are the
row of the second table of `spec-health.md` section 4.5. The repeat names item 1. The
value `"8421"` answers 400 `body-invalid`.

### `PULSE-SC-171`

**Verifies:** `PULSE-FR-160`
**Layer:** integration

**Given** the clock reads 2026-11-30 22:30 UTC, which is 2026-12-01 02:30 in
`Asia/Tbilisi`.
**When** Nina pushes `steps` of 2026-12-01, then of 2024-01-01, then of 2026-12-02.
**Then** the first two answer 200. The third answers 422 on `#/items/0/date`. With no
time zone on the profile, the first answers 422, because UTC still reads 30 November.

### `PULSE-SC-172`

**Verifies:** `PULSE-FR-161`, `PULSE-INV-018`
**Layer:** integration

**When** Nina pushes `steps` of 2026-12-01 and 3000 at 14:00, then the same push again,
then `steps` of 2026-12-01 and 11250 the next morning.
**Then** "Steps" holds one value for 2026-12-01 after each push, with the same `id`. Its
number is 3000, then 3000, then 11250, and its `answered_at` is the moment of the
latest push.

### `PULSE-SC-173`

**Verifies:** `PULSE-FR-162`
**Layer:** integration

**Given** Nina turned pulse off. Beka paused pulse until 2026-12-05, and created
`steps` for a number of his own.
**When** both push `steps` of 2026-11-30.
**Then** both answer 200, and each value belongs to its person.

### `PULSE-SC-174`

**Verifies:** `PULSE-FR-163`
**Layer:** integration

**Given** "Steps" holds 8421 for 2026-11-30.
**When** Nina reads `GET /questions/{Steps}/days` for 2026-11-30, in `Asia/Tbilisi`,
then in `America/Chicago`, then in `Pacific/Kiritimati`.
**Then** each answer holds one day, 2026-11-30, with the mean 8421. A Telegram answer of
"Energy" at 2026-11-30 21:00 UTC reads 2026-12-01 in `Asia/Tbilisi`, as before.

### `PULSE-SC-175`

**Verifies:** `PULSE-FR-164`, `PULSE-FR-165`
**Layer:** integration

**When** Nina reads `GET /questions/{Steps}/values` for 2026-11-30, and `GET /sources`.
**Then** the value carries `date` 2026-11-30 and `source` `apple_health`. A Telegram
value carries no `date`. `GET /sources` holds `apple_health` with
"Data from Apple Health".

### `PULSE-SC-176`

**Verifies:** `PULSE-FR-166`, `PULSE-FR-167`
**Layer:** integration

**Given** `steps` feeds Steps since 2026-11-29 10:00, with no push yet.
**When** Nina reads `GET /health`, pushes, then reads it again.
**Then** `push_url` reads the base address of the request, then
`/workspaces/<id>/plugins/dev.maroid.pulse/api/health/values`.
The first read holds `steps` with its `id`, "Steps", `linked_at`, no `received_at`,
and `stale` false. The second holds `received_at` now. Beka reads no metric.

### `PULSE-SC-177`

**Verifies:** `PULSE-FR-167`
**Layer:** manual

**Given** an API key of Nina for her workspace, and an iPhone with steps of yesterday.
**When** the owner creates `steps` on the Apple Health page, builds the shortcut and
its automation from the steps on that page, then stops the alarm.
**Then** the shortcut shows `{"stored": 1}`, and the page Data shows the steps of
yesterday. The count equals the count of the Health app for that day. A second run
shows the same count.

### `PULSE-SC-178`

**Verifies:** `PULSE-FR-168`
**Layer:** unit

**When** `health.Stale` reads these metrics at 2026-12-03 09:31.
**Then** the answers are:

| `linked_at`      | `received_at`    | Stale |
| ---------------- | ---------------- | ----- |
| 2026-11-01 10:00 | 2026-12-01 09:31 | true  |
| 2026-11-01 10:00 | 2026-12-01 09:32 | false |
| 2026-12-01 09:31 | none             | true  |
| 2026-12-02 10:00 | none             | false |
| 2026-12-02 10:00 | 2026-11-01 10:00 | false |

### `PULSE-SC-179`

**Verifies:** `PULSE-FR-164`, `PULSE-FR-165`, `PULSE-FR-169`
**Layer:** manual

**Given** "Steps" with a last receipt three days ago.
**When** the owner opens the Apple Health page, then the page Data with "Steps".
**Then** both show the warning that Apple Health stopped. Data lists each value with
its date, no hour, and "Data from Apple Health".

### `PULSE-SC-180`

**Verifies:** `PULSE-FR-170`, `PULSE-FR-171`
**Layer:** integration

**Given** "Steps" holds 8421 for 2026-11-30, and Morning of that day is done.
**When** Nina reads `GET /events` for the week of 2026-11-30.
**Then** the answer holds the round and one event `health_value` with `source`
`apple_health`, `all_day` true, `date` 2026-11-30, the title "Steps", and the number 8421. `sources` holds `telegram` and `apple_health`.

### `PULSE-SC-181`

**Verifies:** `PULSE-FR-170` to `PULSE-FR-172`
**Layer:** manual

**When** the owner opens the calendar of the week of 2026-11-30, presses
"Steps: 8,421", then the link of its details.
**Then** the event sits in the all-day row of 30 November. The details show "Steps",
8,421, 30 November, and "Data from Apple Health". The link opens `/data/<Steps>` with
"Steps" chosen.

### `PULSE-SC-182`

**Verifies:** `PULSE-NFR-017`
**Layer:** integration

**Given** "Steps" holds the 1000 values of the 1000 days to 2026-11-30.
**When** the test pushes the same 1000 days with new values, and measures the handler
from the first byte of the request to the last byte of the answer.
**Then** the answer is 200 in less than 2 seconds, and the database received one
`INSERT` for the values.

### `PULSE-SC-183`

**Verifies:** `PULSE-INV-018`
**Layer:** integration

**When** a direct `INSERT` writes a second `apple_health` value of "Steps" at
2026-11-30T00:00Z, then a `telegram` value at the same moment.
**Then** the first fails on `question_values_health_day_key`. The second lands.

### `PULSE-SC-184`

**Verifies:** `PULSE-FR-148` to `PULSE-FR-151`, `PULSE-FR-166`, `PULSE-FR-174`
**Layer:** manual

**Given** Nina holds no metric.
**When** the owner opens Setup, then Apple Health. The owner adds `steps` for "Steps",
edits it to "Steps 2027", then opens "Steps 2027" on the Questions page, then deletes
the metric.
**Then** the empty page shows "Add metric". The list then shows `steps`, "Steps", and
"No value yet", then "Steps 2027". The question form of "Steps 2027" shows "Apple
Health feeds this question through steps", with the type locked and no field to change
it. After the delete the list is empty, and the question form shows no note.

### `PULSE-SC-185`

**Verifies:** `PULSE-INV-019`, `PULSE-INV-021`
**Layer:** integration

**Given** `steps` feeds Steps, and Nina holds the number "Walk" with no metric.
**When** `HealthMetric.Insert` writes `steps` for "Walk", then `walk` for "Steps". Then
`Insert` writes `walk` for "Walk", and `Update` gives it the key `steps`.
**Then** the first and the last answer `errs.ErrMetricKeyTaken`, and the second answers
`errs.ErrMetricQuestionFed`. `health_metrics` holds `steps` and `walk`.

## Retired identifiers

This file has no retired identifier.
