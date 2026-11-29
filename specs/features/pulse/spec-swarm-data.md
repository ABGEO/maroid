---
id: PULSE
title: The Swarm check-ins of a person, the tables
type: spec
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [DAT, OWN]
requirements: features/pulse/requirements-swarm.md
---

# Specification: The tables of the Swarm check-ins

[`spec-swarm.md`](spec-swarm.md) holds the design that reads and writes these tables.

## 4.2 Data model

| Table               | Schema  | Scope  | Migration          | Realizes                                         |
| ------------------- | ------- | ------ | ------------------ | ------------------------------------------------ |
| `swarm_categories`  | `pulse` | shared | `20261201100000_*` | `PULSE-FR-117`                                   |
| `swarm_connections` | `pulse` | scoped | `20261201100000_*` | `PULSE-FR-106` to `PULSE-FR-110`, `PULSE-FR-113` |
| `swarm_venues`      | `pulse` | scoped | `20261201100000_*` | `PULSE-FR-117`, `PULSE-FR-118`                   |
| `swarm_checkins`    | `pulse` | scoped | `20261201100000_*` | `PULSE-FR-112`, `PULSE-FR-116`, `PULSE-INV-010`  |
| `swarm_lookups`     | `pulse` | scoped | `20261201100000_*` | `PULSE-FR-119`                                   |

```mermaid
erDiagram
    swarm_categories ||--o{ swarm_venues : "category_id"
    swarm_venues ||--o{ swarm_checkins : "venue_id"
    swarm_checkins ||--o| swarm_lookups : "checkin_id"
    swarm_lookups }o--o| day_weathers : "weather_id"
```

Each scoped table follows the conventions of `spec-data.md`: `<scope>`, `created_at`,
`updated_at`, the policy `<table>_user_isolation`, and forced row level security.
`swarm_categories` is shared, as `employers` of the pension plugin is: no `user_id`, no
policy, `created_at`, `updated_at`, and a `COMMENT ON TABLE` that gives the reason
(`OWN-004`). A category names no person, and two people who visit a cafe read the
same row.

```sql
CREATE TABLE swarm_categories (
    id          UUID PRIMARY KEY DEFAULT uuidv7(),
    swarm_id    TEXT NOT NULL CHECK (char_length(swarm_id) BETWEEN 1 AND 64),
    code        INTEGER,
    name        TEXT NOT NULL,
    plural_name TEXT,
    short_name  TEXT,
    icon_prefix TEXT,
    icon_suffix TEXT,
    CONSTRAINT swarm_categories_swarm_key UNIQUE (swarm_id)
);

CREATE TABLE swarm_connections (
    id            UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    swarm_user_id TEXT NOT NULL,
    state         TEXT NOT NULL CHECK (state IN ('connected', 'needs_reconnect', 'disconnected')),
    connected_at  TIMESTAMPTZ NOT NULL,
    synced_at     TIMESTAMPTZ,
    failed_at     TIMESTAMPTZ,
    failure       TEXT CHECK (char_length(failure) <= 200),
    CONSTRAINT swarm_connections_user_key UNIQUE (user_id),
    CONSTRAINT swarm_connections_failed_check CHECK ((failed_at IS NULL) = (failure IS NULL))
);

CREATE TABLE swarm_venues (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    swarm_id     TEXT NOT NULL,
    name         TEXT NOT NULL,
    category_id  TEXT REFERENCES swarm_categories (swarm_id) ON DELETE RESTRICT,
    latitude     DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude    DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    city         TEXT,
    region       TEXT,
    country      TEXT,
    country_code CHAR(2) CHECK (country_code ~ '^[A-Z]{2}$'),
    CONSTRAINT swarm_venues_user_id_key UNIQUE (user_id, id),
    CONSTRAINT swarm_venues_swarm_key UNIQUE (user_id, swarm_id)
);

CREATE TABLE swarm_checkins (
    id             UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    swarm_id       TEXT NOT NULL,
    venue_id       UUID NOT NULL,
    occurred_at    TIMESTAMPTZ NOT NULL,
    offset_minutes SMALLINT NOT NULL CHECK (offset_minutes BETWEEN -720 AND 840),
    shout          TEXT,
    CONSTRAINT swarm_checkins_user_id_key UNIQUE (user_id, id),
    CONSTRAINT swarm_checkins_swarm_key UNIQUE (user_id, swarm_id),
    CONSTRAINT swarm_checkins_venue_fkey FOREIGN KEY (user_id, venue_id)
        REFERENCES swarm_venues (user_id, id) ON DELETE RESTRICT
);

CREATE TABLE swarm_lookups (
    id                   UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    checkin_id           UUID NOT NULL,
    cell_lat             NUMERIC(5, 2) NOT NULL,
    cell_lng             NUMERIC(6, 2) NOT NULL,
    zone                 TEXT NOT NULL,
    local_date           DATE NOT NULL,
    weather_state        TEXT NOT NULL CHECK (weather_state IN ('pending', 'done', 'unknown')),
    weather_id           UUID,
    weather_failures     INTEGER NOT NULL DEFAULT 0,
    weather_failed_since TIMESTAMPTZ,
    weather_next_at      TIMESTAMPTZ NOT NULL,
    CONSTRAINT swarm_lookups_checkin_key UNIQUE (user_id, checkin_id),
    CONSTRAINT swarm_lookups_checkin_fkey FOREIGN KEY (user_id, checkin_id)
        REFERENCES swarm_checkins (user_id, id) ON DELETE CASCADE,
    CONSTRAINT swarm_lookups_weather_fkey FOREIGN KEY (user_id, weather_id)
        REFERENCES day_weathers (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT swarm_lookups_weather_check CHECK ((weather_state = 'done') = (weather_id IS NOT NULL))
);

CREATE INDEX swarm_venues_category_idx ON swarm_venues (category_id);
CREATE INDEX swarm_checkins_occurred_idx ON swarm_checkins (user_id, occurred_at, id);
CREATE INDEX swarm_lookups_weather_due_idx ON swarm_lookups (user_id, weather_next_at)
    WHERE weather_state = 'pending';
```

**The writes.** `SwarmCheckin.Store` writes one page in one transaction, in this order:

1. Each primary category of the page:
   `INSERT ... ON CONFLICT ON CONSTRAINT swarm_categories_swarm_key DO UPDATE` of the
   columns that Swarm gives, only where one of them differs. A category that Swarm
   renames takes the new name for every person.
2. Each venue: an upsert on `swarm_venues_swarm_key`. The latest read wins
   (`PULSE-DD-056`).
3. Each Swarm check-in: `ON CONFLICT ON CONSTRAINT swarm_checkins_swarm_key DO NOTHING`.

**The reads.** No route reads `swarm_categories` alone. A person reads a category only
through a venue of their own, so the policy of `swarm_venues` limits what each person
reads (`PULSE-INV-011`). The wire carries the `name` of the category. The other
columns serve a later view.

**The triggers.** `connected_at` is the first connection and never changes.
`swarm_checkins` refuses every `UPDATE` through `pulse_refuse_update()`.
`pulse_swarm_lookup_final()` refuses an `UPDATE` of `swarm_lookups` that changes
`weather_state` away from `done` or `unknown` (`PULSE-INV-005`).

## Retired identifiers

This file has no retired identifier.
