---
id: PULSE
title: The flights of a person, the tables
type: spec
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [DAT, OWN]
requirements: features/pulse/requirements-jetlovers.md
---

# Specification: The tables of the flights

[`spec-jetlovers.md`](spec-jetlovers.md) holds the design that reads and writes these
tables.

## 4.2 Data model

| Table                   | Schema  | Scope  | Migration          | Realizes                                                        |
| ----------------------- | ------- | ------ | ------------------ | --------------------------------------------------------------- |
| `jetlovers_airlines`    | `pulse` | shared | `20261202100000_*` | `PULSE-FR-136`, `PULSE-INV-014`                                 |
| `jetlovers_aircraft`    | `pulse` | shared | `20261202100000_*` | `PULSE-FR-137`, `PULSE-INV-014`                                 |
| `jetlovers_connections` | `pulse` | scoped | `20261202100000_*` | `PULSE-FR-128`, `PULSE-FR-129`, `PULSE-FR-132`                  |
| `jetlovers_airports`    | `pulse` | scoped | `20261202100000_*` | `PULSE-FR-135`, `PULSE-INV-014`, `PULSE-INV-015`                |
| `jetlovers_flights`     | `pulse` | scoped | `20261202100000_*` | `PULSE-FR-130`, `PULSE-FR-134`, `PULSE-FR-138`, `PULSE-INV-013` |

```mermaid
erDiagram
    jetlovers_airports ||--o{ jetlovers_flights : "departure_airport_id"
    jetlovers_airports ||--o{ jetlovers_flights : "arrival_airport_id"
    jetlovers_airlines ||--o{ jetlovers_flights : "airline_id"
    jetlovers_aircraft ||--o{ jetlovers_flights : "aircraft_id"
```

Each scoped table follows the conventions of `spec-data.md`: `<scope>`, `created_at`,
`updated_at`, the policy `<table>_user_isolation`, and forced row level security.
`jetlovers_airlines` and `jetlovers_aircraft` are shared, as `swarm_categories` is:
no `user_id`, no policy, `created_at`, `updated_at`, and a `COMMENT ON TABLE` that gives
the reason (`OWN-004`). An airline and an aircraft type name no person (`PULSE-DD-065`).

```sql
CREATE TABLE jetlovers_airlines (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    jetlovers_id INTEGER NOT NULL CHECK (jetlovers_id > 0),
    name         TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    iata         TEXT CHECK (iata ~ '^[A-Z0-9]{2}$'),
    icao         TEXT CHECK (icao ~ '^[A-Z]{3}$'),
    country      TEXT,
    CONSTRAINT jetlovers_airlines_jetlovers_key UNIQUE (jetlovers_id)
);

CREATE TABLE jetlovers_aircraft (
    id   UUID PRIMARY KEY DEFAULT uuidv7(),
    code TEXT NOT NULL CHECK (code ~ '^[A-Z0-9]{2,4}$'),
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    CONSTRAINT jetlovers_aircraft_code_key UNIQUE (code)
);

CREATE TABLE jetlovers_connections (
    id                UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    jetlovers_user_id BIGINT NOT NULL CHECK (jetlovers_user_id > 0),
    state             TEXT NOT NULL CHECK (state IN ('connected', 'needs_reconnect', 'disconnected')),
    connected_at      TIMESTAMPTZ NOT NULL,
    synced_at         TIMESTAMPTZ,
    failed_at         TIMESTAMPTZ,
    failure           TEXT CHECK (char_length(failure) <= 200),
    CONSTRAINT jetlovers_connections_user_key UNIQUE (user_id),
    CONSTRAINT jetlovers_connections_failed_check CHECK ((failed_at IS NULL) = (failure IS NULL))
);

CREATE TABLE jetlovers_airports (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    code         CHAR(3) NOT NULL CHECK (code ~ '^[A-Z0-9]{3}$'),
    name         TEXT NOT NULL,
    city         TEXT,
    country      TEXT,
    country_code CHAR(2) CHECK (country_code ~ '^[A-Z]{2}$'),
    latitude     DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude    DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    CONSTRAINT jetlovers_airports_user_id_key UNIQUE (user_id, id),
    CONSTRAINT jetlovers_airports_code_key UNIQUE (user_id, code)
);

CREATE TABLE jetlovers_flights (
    id                   UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    jetlovers_id         BIGINT NOT NULL CHECK (jetlovers_id > 0),
    flown_on             DATE NOT NULL,
    departure_airport_id UUID NOT NULL,
    arrival_airport_id   UUID NOT NULL,
    airline_id           UUID REFERENCES jetlovers_airlines (id) ON DELETE RESTRICT,
    aircraft_id          UUID REFERENCES jetlovers_aircraft (id) ON DELETE RESTRICT,
    flight_number        INTEGER CHECK (flight_number BETWEEN 1 AND 99999),
    registration         TEXT CHECK (char_length(registration) BETWEEN 1 AND 16),
    distance_miles       INTEGER NOT NULL CHECK (distance_miles >= 0),
    class                TEXT CHECK (class IN ('economy', 'premium_economy', 'business',
                                               'first', 'private_jet', 'pilot', 'crew')),
    reason               TEXT CHECK (reason IN ('leisure', 'business', 'crew', 'pilot')),
    seat_type            TEXT CHECK (seat_type IN ('window', 'middle', 'aisle', 'pilot', 'jumpseat')),
    seat                 TEXT CHECK (char_length(seat) BETWEEN 1 AND 16),
    entered_at           TIMESTAMPTZ,
    CONSTRAINT jetlovers_flights_user_id_key UNIQUE (user_id, id),
    CONSTRAINT jetlovers_flights_jetlovers_key UNIQUE (user_id, jetlovers_id),
    CONSTRAINT jetlovers_flights_departure_fkey FOREIGN KEY (user_id, departure_airport_id)
        REFERENCES jetlovers_airports (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT jetlovers_flights_arrival_fkey FOREIGN KEY (user_id, arrival_airport_id)
        REFERENCES jetlovers_airports (user_id, id) ON DELETE RESTRICT
);

CREATE INDEX jetlovers_flights_flown_idx ON jetlovers_flights (user_id, flown_on, id);
CREATE INDEX jetlovers_flights_departure_idx ON jetlovers_flights (user_id, departure_airport_id);
CREATE INDEX jetlovers_flights_arrival_idx ON jetlovers_flights (user_id, arrival_airport_id);
CREATE INDEX jetlovers_flights_airline_idx ON jetlovers_flights (airline_id);
CREATE INDEX jetlovers_flights_aircraft_idx ON jetlovers_flights (aircraft_id);
```

The composite keys of the two airports keep each flight on the airports of its own
person (`PULSE-INV-014`). `flown_on` is a date with no zone (`PULSE-FR-138`).
`distance_miles` keeps the value of JetLovers. The wire converts it (`PULSE-DD-069`).

**The writes.** `JetLoversFlight.Store` writes one page in one transaction, in this
order. Every insert ends with `DO NOTHING`, so a row is written once and never
refreshed (`PULSE-DD-065`):

1. Each airline of the page: `ON CONFLICT ON CONSTRAINT jetlovers_airlines_jetlovers_key`.
2. Each aircraft: `ON CONFLICT ON CONSTRAINT jetlovers_aircraft_code_key`.
3. Each airport: `ON CONFLICT ON CONSTRAINT jetlovers_airports_code_key`.
4. Each flight, with the identifiers that steps 1 to 3 resolve by key:
   `ON CONFLICT ON CONSTRAINT jetlovers_flights_jetlovers_key`.

**The reads.** No route reads `jetlovers_airlines` or `jetlovers_aircraft` alone. A
person reads them only through a flight of their own, so the policy of
`jetlovers_flights` limits what each person reads (`PULSE-INV-015`).

**The triggers.** `connected_at` is the first connection and never changes, as in
`swarm_connections`. `jetlovers_flights`, `jetlovers_airports`, `jetlovers_airlines`,
and `jetlovers_aircraft` refuse every `UPDATE` through `pulse_refuse_update()`
(`PULSE-INV-013`).

## Retired identifiers

This file has no retired identifier.
