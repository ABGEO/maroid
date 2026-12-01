---
id: PULSE
title: The Apple Health values of a person
type: spec
status: approved
created: 2026-12-01
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-12-01
constrained_by: [DAT, OWN, SEC, API, RES, ERR, LOG, UI]
requirements: features/pulse/requirements-health.md
---

# Specification: The Apple Health values of a person

This file holds the table, the metric, the push, and the deck.
[`spec-health-scenarios.md`](spec-health-scenarios.md) holds the scenarios.

## 2. Coverage

| Requirement                      | Where this specification realizes it                                                     |
| -------------------------------- | ---------------------------------------------------------------------------------------- |
| `PULSE-FR-148`                   | `POST /health/metrics`, `PULSE-DD-074`, `PULSE-DD-080`, `PULSE-SC-160`                   |
| `PULSE-FR-149`                   | Section 4.5, `PULSE-SC-160`                                                              |
| `PULSE-FR-150`                   | `PUT /health/metrics/{id}`, `PULSE-DD-073`, `PULSE-SC-161`                               |
| `PULSE-FR-151`                   | `DELETE /health/metrics/{id}`, `PULSE-SC-162`                                            |
| `PULSE-FR-152` to `PULSE-FR-154` | Section 4.5, `PULSE-DD-077`, `PULSE-SC-163` to `PULSE-SC-166`                            |
| `PULSE-FR-155`                   | `POST /health/values`, `PULSE-DD-075`, `PULSE-SC-167`                                    |
| `PULSE-FR-156`                   | Push step 1, `PULSE-SC-168`                                                              |
| `PULSE-FR-157`                   | Push steps 3 and 4, `PULSE-DD-075`, `PULSE-SC-169`                                       |
| `PULSE-FR-158`, `PULSE-FR-159`   | Push steps 1 to 3, section 4.5, `PULSE-SC-169`, `PULSE-SC-170`                           |
| `PULSE-FR-160`                   | Push step 1, `PULSE-SC-171`                                                              |
| `PULSE-FR-161`                   | Push step 4, `PULSE-DD-076`, `PULSE-SC-172`                                              |
| `PULSE-FR-162`                   | Push, no read of the settings, `PULSE-SC-173`                                            |
| `PULSE-FR-163`                   | `PULSE-DD-072`, the day of a value, `PULSE-SC-174`                                       |
| `PULSE-FR-164`, `PULSE-FR-165`   | `Value.date`, `GET /sources`, `Data.svelte`, `PULSE-SC-175`, `PULSE-SC-179`              |
| `PULSE-FR-166`                   | `GET /health`, `Health.svelte`, `PULSE-DD-081`, `PULSE-SC-176`, `PULSE-SC-184`           |
| `PULSE-FR-167`                   | `GET /health` `push_url`, `HealthSetup.svelte`, `PULSE-SC-176`, `PULSE-SC-177`           |
| `PULSE-FR-168`                   | `health.Stale`, `PULSE-DD-078`, `PULSE-SC-178`                                           |
| `PULSE-FR-169`                   | `Health.svelte`, `Data.svelte`, `PULSE-SC-179`                                           |
| `PULSE-FR-170` to `PULSE-FR-172` | `GET /events`, the calendar, `/data/:question`, `PULSE-DD-079`, `PULSE-SC-180`, `SC-181` |
| `PULSE-FR-173`                   | `health.ValidKey`, the check of `key`, `PULSE-SC-159`                                    |
| `PULSE-FR-174`                   | `QuestionForm.svelte`, `PULSE-DD-081`, `PULSE-SC-184`                                    |
| `PULSE-NFR-017`                  | `PULSE-DD-076`, `PULSE-SC-182`                                                           |
| `PULSE-INV-018`                  | `question_values_health_day_key`, `PULSE-DD-072`, `PULSE-SC-172`, `PULSE-SC-183`         |
| `PULSE-INV-019`                  | `health_metrics_key_key`, `PULSE-DD-073`, `PULSE-SC-160`, `PULSE-SC-185`                 |
| `PULSE-INV-020`                  | The scope of `health_metrics`, `PULSE-SC-167`                                            |
| `PULSE-INV-021`                  | `health_metrics_question_key`, `PULSE-DD-073`, `PULSE-SC-160`, `PULSE-SC-185`            |

## 3. Guideline compliance

| Rule                   | Guideline | How this specification obeys it                                                                                                             |
| ---------------------- | --------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `DAT-001`, `DAT-009`   | Data      | One table `health_metrics` in `pulse`, with `id UUID DEFAULT uuidv7()`.                                                                     |
| `DAT-010`              | Data      | `occurred_at` stays `TIMESTAMPTZ`. A Health value holds 00:00 UTC of its date (`PULSE-DD-072`).                                             |
| `OWN-004` to `OWN-008` | Ownership | `health_metrics` is scoped to a user. No query filters by user, and no insert names `user_id`.                                              |
| `SEC-005`, `SEC-014`   | Security  | Every route takes the session cookie or an API key. The push acts as the user of the key.                                                   |
| `SEC-013`              | Security  | Every route needs `checkins.use`. `GET /events` keeps `events.read`.                                                                        |
| `API-007`              | HTTP API  | The push and the create of a metric read an optional `Idempotency-Key`. A metric answers an `ETag`, and `PUT` and `DELETE` take `If-Match`. |
| `RES-005`              | REST      | `GET /health` is one resource that holds the few metrics of a person, not a collection (`PULSE-DD-074`).                                    |
| `ERR-001`, `ERR-004`   | Errors    | A refused write answers 422 `validation-failed`, one item of `errors` per refused member.                                                   |
| `ERR-005`              | Errors    | Each `detail` is a sentence that the person reads on the phone. No value of the body enters it.                                             |
| `LOG-008`              | Logging   | No log line holds a body of a push or an `Authorization` header.                                                                            |
| `UI-005`               | Web UI    | `/health` is a navigation entry under Setup, after Questions. `/data/:question` is a page with no entry.                                    |

## 4. Design

### 4.1 Components

Every path is under `plugins/pulse/`.

| Path                                                  | Change | Holds                                                                                                      |
| ----------------------------------------------------- | ------ | ---------------------------------------------------------------------------------------------------------- |
| `db/migrations/20261203100000_tables_health_create.*` | create | `health_metrics`, and the index `question_values_health_day_key` of section 4.2                            |
| `model/value.go`                                      | change | `SourceAppleHealth = "apple_health"`                                                                       |
| `model/health.go`                                     | create | `HealthMetric`, `HealthLink` (a metric with its question), `HealthItem`, `HealthEvent`                     |
| `health/doc.go`, `health/metric.go`                   | create | `ValidKey(key string) bool`, `Stale(metric, now) bool`, `StaleAfter`                                       |
| `repository/health_metric.go`                         | create | `HealthMetric.List`, `GetByID`, `ListByKeys`, `IDOfKey`, `KeyOf`, `Insert`, `Update`, `Delete`, `Received` |
| `repository/value.go`                                 | change | `List` and `Days` read the day of `PULSE-DD-072`. `StoreHealth`, `ListHealthRange`, `HasHealth`            |
| `repository/checkin.go`                               | change | The check of the questions refuses a question of a metric: `errs.QuestionLinkedError`                      |
| `errs/errs.go`                                        | change | `ErrQuestionLinked`, `QuestionLinkedError`, `ErrMetricKeyTaken`, `ErrMetricQuestionFed`                    |
| `handler/http.go`                                     | change | `readBodyOf(w, r, target, limit)`. `readBody` calls it with `bodyMax`                                      |
| `handler/health.go`                                   | create | `HealthHandler`: the routes of section 4.3 for the state and the metric, `metricRequest`, `checkMetric`    |
| `handler/health_push.go`                              | create | `HealthHandler.Push`, `pushRequest`                                                                        |
| `handler/question.go`                                 | change | `Put` refuses a new type of a question of a metric: `errs.ErrQuestionLinked`                               |
| `handler/problem.go`                                  | change | The rows of section 4.5 for `QuestionLinkedError` and `ErrQuestionLinked`                                  |
| `handler/value.go`                                    | change | `valueResponse.Date`, set for a Health value                                                               |
| `handler/event.go`                                    | change | `addHealth`, the event `health_value` of `PULSE-DD-079`                                                    |
| `handler/source.go`, `config/config.go`               | change | `AppleHealthConfig`, the member `apple_health` of `GET /sources`                                           |
| `main.go`                                             | change | The routes of `HealthHandler`, the entry `/health`. `Meta.Version` becomes `0.6.0`                         |
| `ui/src/api/types.ts`, `api/index.ts`                 | change | `HealthState`, `HealthMetric`, `HealthValueEvent`, `Value.date`, `Sources.apple_health`, `health.*`        |
| `ui/src/entry.ts`                                     | change | `/health`, `/data/:question`                                                                               |
| `ui/src/lib/text.ts`                                  | change | `sourceLabel('apple_health')` reads "Apple Health". `healthTitle`, `healthNumber`, `staleText`             |
| `ui/src/pages/health/Health.svelte`                   | create | The Apple Health page: the list of metrics, the warning, and `HealthSetup`                                 |
| `ui/src/pages/health/MetricForm.svelte`               | create | The form of a metric: the key and a number question                                                        |
| `ui/src/lib/HealthSetup.svelte`                       | create | The address of a push, an example, and the steps of the shortcut and its automation                        |
| `ui/src/lib/Sources.svelte`                           | change | The attribution of Apple Health when the page shows a Health value                                         |
| `ui/src/pages/questions/QuestionForm.svelte`          | change | The note "Apple Health feeds this question through `steps`", and the type locked                           |
| `ui/src/pages/data/Data.svelte`                       | change | The selected question from `:question`, the date of a Health value, the warning                            |
| `ui/src/pages/calendar/Calendar.svelte`               | change | The source "Apple Health", the event and its details                                                       |

### 4.2 Data model

| Table             | Schema  | Scope  | Migration          | Realizes                                                                           |
| ----------------- | ------- | ------ | ------------------ | ---------------------------------------------------------------------------------- |
| `health_metrics`  | `pulse` | scoped | `20261203100000_*` | `PULSE-FR-148` to `PULSE-FR-151`, `PULSE-FR-173`, `PULSE-INV-019`, `PULSE-INV-021` |
| `question_values` | `pulse` | scoped | `20261203100000_*` | change: `PULSE-INV-018`                                                            |

`health_metrics` holds one row for each metric that a person created. `<scope>` and the
policy follow `spec-data.md`.

```sql
CREATE TABLE health_metrics
(
    id          UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    key         TEXT        NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{0,31}$'),
    question_id UUID        NOT NULL,
    linked_at   TIMESTAMPTZ NOT NULL,
    received_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT health_metrics_key_key UNIQUE (user_id, key),
    CONSTRAINT health_metrics_question_key UNIQUE (user_id, question_id),
    CONSTRAINT health_metrics_question_fkey FOREIGN KEY (user_id, question_id)
        REFERENCES questions (user_id, id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX question_values_health_day_key
    ON question_values (user_id, question_id, occurred_at)
    WHERE source = 'apple_health';
```

`linked_at` is the moment the question of the metric was set. The delete of a question
deletes its metric. A question with a value refuses a delete, so the cascade removes
only a metric that never stored a value.

### 4.3 Declarations

**HTTP routes.** The prefix is that of `spec.md` section 4.3. `api.yaml` holds the
bodies.

| Method   | Path                     | Access         | Change                                                  | Realizes                                                       |
| -------- | ------------------------ | -------------- | ------------------------------------------------------- | -------------------------------------------------------------- |
| `GET`    | `/health`                | `checkins.use` | create: the push address and each metric of the person  | `PULSE-FR-166` to `PULSE-FR-169`, `PULSE-FR-174`               |
| `POST`   | `/health/metrics`        | `checkins.use` | create: a metric                                        | `PULSE-FR-148`, `PULSE-FR-149`, `PULSE-FR-152`, `PULSE-FR-154` |
| `GET`    | `/health/metrics/{id}`   | `checkins.use` | create: one metric, with its `ETag`                     | `PULSE-FR-150`                                                 |
| `PUT`    | `/health/metrics/{id}`   | `checkins.use` | create: a new key or question of the metric, `If-Match` | `PULSE-FR-150`, `PULSE-FR-152`, `PULSE-FR-154`                 |
| `DELETE` | `/health/metrics/{id}`   | `checkins.use` | create: the delete of the metric, `If-Match`            | `PULSE-FR-151`                                                 |
| `POST`   | `/health/values`         | `checkins.use` | create: a push                                          | `PULSE-FR-155` to `PULSE-FR-163`, `PULSE-NFR-017`              |
| `GET`    | `/questions/{id}/values` | `checkins.use` | change: `date` on a Health value, the day of `DD-072`   | `PULSE-FR-163`, `PULSE-FR-164`                                 |
| `GET`    | `/questions/{id}/days`   | `checkins.use` | change: the day of `PULSE-DD-072`                       | `PULSE-FR-163`                                                 |
| `PUT`    | `/questions/{id}`        | `checkins.use` | change: 409 `question-linked` on a new type             | `PULSE-FR-149`                                                 |
| `POST`   | `/checkins`              | `checkins.use` | change: 422 on a question of a metric                   | `PULSE-FR-153`                                                 |
| `PUT`    | `/checkins/{id}`         | `checkins.use` | change: 422 on a question of a metric                   | `PULSE-FR-153`                                                 |
| `GET`    | `/events`                | `events.read`  | change: an event `health_value` for each Health value   | `PULSE-FR-170`, `PULSE-FR-171`                                 |
| `GET`    | `/sources`               | `checkins.use` | change: the member `apple_health`                       | `PULSE-FR-165`                                                 |

**Pages.**

| Path              | Entry                      | Shows                                           | Realizes                                         |
| ----------------- | -------------------------- | ----------------------------------------------- | ------------------------------------------------ |
| `/health`         | Setup, "Apple Health", 3rd | The metrics, their form, and the shortcut setup | `PULSE-FR-148` to `PULSE-FR-151`, `PULSE-FR-166` |
| `/data/:question` | none                       | The page Data with the question chosen          | `PULSE-FR-172`                                   |

**Configuration scheme.** Under the entry of `pulse.so` in `config.yaml`.

| Key                            | Type   | Default                         | Secret | Realizes       |
| ------------------------------ | ------ | ------------------------------- | ------ | -------------- |
| `apple_health.attribution`     | string | `Data from Apple Health`        | no     | `PULSE-FR-165` |
| `apple_health.attribution_url` | URL    | `https://www.apple.com/health/` | no     | `PULSE-FR-165` |

### 4.4 Flow

**The push.** `POST /health/values` with `{"items": [{"metric", "date", "value"}]}`.
`metric` holds the key of a metric.

1. `readBodyOf` reads at most 256 KiB, decodes with no unknown member, and validates
   the shape. `items` holds 1 to 1000 items. For each item `i`: `metric` is present,
   `date` parses as `time.DateOnly`, `date` is not after today in
   `pluginapi.ActingTimeZone`, `value` is present, and no earlier item holds the same
   `metric` and `date`.
2. One transaction. `HealthMetric.ListByKeys` reads the metrics of the keys of the push,
   with the type, the limits, and `archived_at` of each question.
3. For each item `i` that passed step 1: a metric holds the key, its question is not
   archived, and the value is inside the limits of the question. Steps 1 and 3 add
   every failure to one list, and any failure answers 422 with the list. The
   transaction writes nothing.
4. `Value.StoreHealth` writes every item in one statement, and `HealthMetric.Received`
   sets `received_at` to now on each metric of the push.
5. The answer is 200 `{"stored": n}`.

```mermaid
sequenceDiagram
    participant S as Shortcut
    participant H as Hub
    participant P as pulse
    participant D as Database
    S->>H: POST /health/values, Bearer maroid_...
    H->>H: SEC-014: acting user, workspace, role
    H->>P: HealthHandler.Push
    P->>P: step 1, the shape of every item
    P->>D: step 2, the metrics of the keys
    P->>P: step 3, metric, archive, limits
    P->>D: step 4, StoreHealth, Received
    P-->>S: 200 {"stored": n}, or 422 errors
```

**The day of a value.** `repository/value.go` reads the day of a value with one SQL
expression, `valueDay`:

```sql
CASE WHEN v.source = 'apple_health'
     THEN CAST(v.occurred_at AT TIME ZONE 'UTC' AS date)
     ELSE CAST(v.occurred_at AT TIME ZONE :zone AS date) END
```

`Days` groups by `valueDay`. `List` keeps its order and its cursor on
`(occurred_at, id)`, and its range becomes `valueDay BETWEEN :from AND :to`.

**A write of a metric.** `POST /health/metrics` and `PUT /health/metrics/{id}` take
`{"key", "question_id"}`. The body check refuses a key outside `PULSE-FR-173`. One
transaction reads the question and the metric that holds the key, refuses as section
4.5 gives, then writes the row. A create sets `linked_at` to now. A `PUT` sets
`linked_at` to now when the question changes, and keeps `linked_at` and `received_at`
otherwise. `PUT` and `DELETE` match `If-Match` against `updated_at`, as a check-in does.
A write that passes the checks but loses to a concurrent write fails on
`health_metrics_key_key` or `health_metrics_question_key`. The repository answers
`errs.ErrMetricKeyTaken` or `errs.ErrMetricQuestionFed`, and the handler answers the
422 of section 4.5. The failed statement ends the transaction, so the detail names no
key.

### 4.5 Errors

| Condition                                            | Behavior                                                                                                      |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| A push over 256 KiB                                  | 413 `content-too-large`                                                                                       |
| A body that is no object, or names an unknown member | 400 `body-invalid` or `member-unknown`                                                                        |
| A push with 0 or more than 1000 items                | 422, `#/items`: "must hold 1 to 1000 items"                                                                   |
| An item of a kind of `PULSE-FR-158`                  | 422, one failure for each: the pointer and the detail of the second table                                     |
| A metric with a key outside `PULSE-FR-173`           | 422, `#/key`: "must be 1 to 32 lowercase letters, digits, or _, with a letter first"                          |
| A metric with the key of another metric              | 422, `#/key`: "is the key of another metric"                                                                  |
| A metric with an unknown question                    | 422, `#/question_id`: "names no question"                                                                     |
| A metric with a question that is no number           | 422, `#/question_id`: "names a question that is not a number"                                                 |
| A metric with an archived question                   | 422, `#/question_id`: "names an archived question"                                                            |
| A metric with a question of a check-in               | 422, `#/question_id`: "is asked by the check-in Evening", the first check-in by name                          |
| A metric with the question of another metric         | 422, `#/question_id`: "is fed by the metric resting_heart_rate"                                               |
| A concurrent write that takes the key first          | 422, `#/key`: "is the key of another metric"                                                                  |
| A concurrent write that takes the question first     | 422, `#/question_id`: "is fed by another metric"                                                              |
| An unknown metric                                    | 404 `not-found`                                                                                               |
| A `PUT` or a `DELETE` with a stale `If-Match`        | 412 `precondition-failed`                                                                                     |
| A check-in that names a question of a metric         | 422, `#/question_ids/2`: "names a question that Apple Health feeds"                                           |
| A new type of a question of a metric                 | 409 `/problems/dev.maroid.pulse/question-linked`: "Apple Health feeds the question. Delete the metric first." |
| A read or a write of the database fails              | 500, and an error log line with the route                                                                     |

| Kind of `PULSE-FR-158`              | Pointer            | Detail                                                 |
| ----------------------------------- | ------------------ | ------------------------------------------------------ |
| A key that names no metric          | `#/items/3/metric` | "names no metric of yours"                             |
| A metric whose question is archived | `#/items/3/metric` | "names a metric whose question is archived"            |
| An item with no value               | `#/items/3/value`  | "must be a number"                                     |
| A value outside the limits          | `#/items/3/value`  | "must be from 0 to 100000, the limits of the question" |
| A date that is no calendar date     | `#/items/3/date`   | "must be a date, 2026-11-30"                           |
| A future date                       | `#/items/3/date`   | "must be today or earlier in Asia/Tbilisi"             |
| A repeat of a key and a date        | `#/items/3/date`   | "repeats the metric and the date of item 1"            |

An item with a failure in step 1 skips step 3. `errors` keeps the order of the items.

## 5. Design decisions

### `PULSE-DD-072`

**Realizes:** `PULSE-FR-163`, `PULSE-FR-164`, `PULSE-INV-018`
**Decision:** A Health value stores `occurred_at` at 00:00 UTC of its date, and
`answered_at` at the moment of the push. A read takes the UTC date of a value whose
source is `apple_health`, and the local date of every other value.
**Rationale:** The date stays exact in every zone, from UTC-12 to UTC+14. The partial
unique index on `occurred_at` gives one value for one date with no new column.
**Alternatives:** A column `day DATE`: a second column that says what `occurred_at`
already says. Noon in the zone of the person: a change of zone of 12 hours or more
moves the day, and no index gives one value for one date. 23:59 in the zone of the
person: any move to the east moves the day.

### `PULSE-DD-073`

**Realizes:** `PULSE-FR-150`, `PULSE-FR-151`, `PULSE-INV-019`, `PULSE-INV-021`
**Decision:** One table `health_metrics` holds a row for each metric that a person
created: the key, the question, the moment the question was set, and the last receipt.
The question is required. `UNIQUE (user_id, key)` and `UNIQUE (user_id, question_id)`
hold the two invariants.
**Rationale:** A metric with no question takes no push, so a nullable question adds a
state with no use. A new question of a metric keeps the last receipt on the same row.
**Alternatives:** A column `metric` on `questions`: the last receipt then needs a
second home. A nullable question, as a link that ends: the deck needs a third state.

### `PULSE-DD-074`

**Realizes:** `PULSE-FR-148`, `PULSE-FR-150`, `PULSE-FR-151`, `PULSE-FR-166`,
`PULSE-FR-167`
**Decision:** A metric is a resource of the collection `/health/metrics`, with `POST`,
`GET`, `PUT`, and `DELETE`, an `ETag`, and `If-Match`, as a check-in is. `GET /health`
answers `push_url` and every metric of the person in one body. The hub builds
`push_url` from `address.BaseFromContext`.
**Rationale:** The page lists every metric with its last receipt in one read, and a
person holds few metrics. The deck knows no absolute address of the hub, so the hub
writes it.
**Alternatives:** A paged `GET /health/metrics`: a second read for `push_url`, for a
list of a few rows. A metric named by its key in the path: a change of the key moves
the resource.

### `PULSE-DD-075`

**Realizes:** `PULSE-FR-155` to `PULSE-FR-159`
**Decision:** `POST /health/values` answers 200 `{"stored": n}`, or one 422
`validation-failed` that names every failed member of every item. The body takes at
most 256 KiB.
**Rationale:** 1000 items of about 55 bytes fill 55 KB, near the 64 KiB of `bodyMax`.
256 KiB leaves room for a longer key. One 422 lets the shortcut show one answer.
**Alternatives:** `PUT /health/values`: the route does not replace the collection. 207
for each item: the push is all or nothing (`PULSE-FR-157`), so no item succeeds alone.

### `PULSE-DD-076`

**Realizes:** `PULSE-FR-161`, `PULSE-NFR-017`, `PULSE-INV-018`
**Decision:** `StoreHealth` sends one `INSERT ... SELECT FROM unnest(...)` with the
arrays of the question, the date, and the value, and
`ON CONFLICT (user_id, question_id, occurred_at) WHERE source = 'apple_health' DO
UPDATE SET number_value, answered_at`.
**Rationale:** One statement writes 1000 rows in one round trip, far under 2 seconds.
The conflict target makes a repeat and a late count replace the value.
**Alternatives:** One insert for each item: 1000 round trips. A delete then an insert:
a new `id` for each repeat, and a gap between the two statements.

### `PULSE-DD-077`

**Realizes:** `PULSE-FR-152` to `PULSE-FR-154`
**Decision:** A metric refuses a question that is no number, an archived question, a
question of a check-in, or the question of another metric. A check-in refuses a
question of a metric. A new type of a question of a metric answers 409
`question-linked`. An archive of a question of a metric lands, and the push refuses its
key.
**Rationale:** One series has one source. The owner chose a refusal over a silent end
of the metric.
**Alternatives:** The delete of the metric on a new type or on an archive: the shortcut
then fails with "names no metric of yours", and the person does not know why.

### `PULSE-DD-078`

**Realizes:** `PULSE-FR-168`, `PULSE-FR-169`
**Decision:** `health.Stale` is true for a metric when the read happens 48 hours or
more after the later of `linked_at` and `received_at`. `GET /health` answers it as
`stale`.
**Rationale:** One rule in Go serves the Apple Health page and the page Data, and a
unit test fixes the bound.
**Alternatives:** The rule in the deck: two copies, and the clock of the browser.

### `PULSE-DD-079`

**Realizes:** `PULSE-FR-170` to `PULSE-FR-172`
**Decision:** `GET /events` answers an all-day event `health_value` for each Health
value in the range, with the source `apple_health`, `date`, the title of the prompt,
and `health_value` with the question, the number, and the unit. The deck draws
"Steps: 8,421" with `healthTitle`, and the details link to `/data/<question>`.
**Rationale:** The all-day event of a flight (`PULSE-DD-071`) already places a day with
no hour. The deck formats the number in the locale of the person.
**Alternatives:** The number in the title from the hub: the hub knows no locale.

### `PULSE-DD-080`

**Realizes:** `PULSE-FR-148`, `PULSE-FR-158`, `PULSE-FR-173`
**Decision:** A metric is a row that a person creates, not an entry of a catalog in
code. Its key follows `PULSE-FR-173`, which `health.ValidKey` and the check of the
column both hold. The limits of the question are the only rule for a value.
**Rationale:** A new kind of Apple Health data needs no release of pulse: a metric in
the deck and a block in the shortcut. The question already holds the limits that a
person chose for the number.
**Alternatives:** A catalog in code with a rule for each metric: a release for each new
metric, and a rule that the question repeats.

### `PULSE-DD-081`

**Realizes:** `PULSE-FR-166`, `PULSE-FR-169`, `PULSE-FR-174`
**Decision:** The page `/health` under Setup follows the Check-ins page: a header with
"Add metric", the form above the list, and a row for each metric with its key, its
question, its last receipt, the warning, Edit, and Delete. The setup of the shortcut
sits under the list. The question form shows the metric of a question as a note.
**Rationale:** The owner manages check-ins this way already. A field on the question
form hid the metric on a long page, and a panel on Preferences split the setup from
the list.
**Alternatives:** A field "Apple Health" on the question form: hard to find. A panel on
Preferences: a second place to look.

## 7. Build plan

| #   | Step                                                                                                                                             | Realizes                                                                           | Done |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------- | ---- |
| 1   | The migration, `model/health.go`, `health.ValidKey`, `health.Stale`, with `PULSE-SC-159`, `PULSE-SC-178`, `PULSE-SC-183` first                   | `PULSE-FR-173`, `PULSE-FR-168`, `PULSE-INV-018`                                    | [x]  |
| 2   | `repository/health_metric.go`, the metric routes, the refusals of the check-in and the question, with `PULSE-SC-160` to `SC-166`, `SC-185` first | `PULSE-FR-148` to `PULSE-FR-154`, `PULSE-INV-019`, `PULSE-INV-021`                 | [x]  |
| 3   | `readBodyOf`, `StoreHealth`, `POST /health/values`, with `PULSE-SC-167` to `PULSE-SC-173` and `PULSE-SC-182` first                               | `PULSE-FR-155` to `PULSE-FR-162`, `PULSE-NFR-017`, `PULSE-INV-020`                 | [x]  |
| 4   | `valueDay` in `List` and `Days`, `Value.date`, `GET /health`, `/events`, `/sources`, `api.yaml`, with `PULSE-SC-174` to `SC-176`, `SC-180` first | `PULSE-FR-163` to `PULSE-FR-167`, `PULSE-FR-170` to `PULSE-FR-172`                 | [x]  |
| 5   | The deck: `text.ts`, the page `/health`, `MetricForm`, `HealthSetup`, the note of the question form, Data, `/data/:question`, the calendar       | `PULSE-FR-148` to `PULSE-FR-151`, `PULSE-FR-164` to `PULSE-FR-172`, `PULSE-FR-174` | [x]  |
| 6   | The build of the remote and the `.so` with `GOWORK=off`, then `PULSE-SC-177`, `PULSE-SC-179`, `PULSE-SC-181`, `PULSE-SC-184`                     | `PULSE-FR-166`, `PULSE-FR-167`, `PULSE-FR-169`, `PULSE-FR-172`, `PULSE-FR-174`     | [x]  |

## Retired identifiers

This file has no retired identifier.
