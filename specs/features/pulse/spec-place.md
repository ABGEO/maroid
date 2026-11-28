---
id: PULSE
title: The check-ins of a person, the place and the weather of a location
type: spec
status: approved
created: 2026-11-28
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-28
constrained_by: [EXT, CFG, OWN, JOB, DAT, LOG, UI, RES]
requirements: features/pulse/requirements-place.md
---

# Specification: The place and the weather of a location

`spec.md` holds the design of pulse. This file holds the job `lookup`, its three
tables, the two clients, the change of the value on the wire, and the deck.
[`spec-place-scenarios.md`](spec-place-scenarios.md) holds the scenarios.

## 2. Coverage

| Requirement                      | Where this specification realizes it                                                      |
| -------------------------------- | ----------------------------------------------------------------------------------------- |
| `PULSE-FR-050`, `PULSE-FR-051`   | `places`, the place client, `PULSE-DD-031`, `PULSE-SC-055`                                |
| `PULSE-FR-052`                   | `places.found`, `PULSE-DD-031`, `PULSE-SC-056`                                            |
| `PULSE-FR-053`                   | Run step 2, `PULSE-DD-028`, `PULSE-SC-057`                                                |
| `PULSE-FR-054`                   | `day_weathers`, the weather client, `PULSE-DD-032`, `PULSE-SC-055`                        |
| `PULSE-FR-055`                   | Run step 2, `PULSE-DD-025`, `PULSE-SC-058`                                                |
| `PULSE-FR-056`                   | Run step 2, `PULSE-DD-025`, `PULSE-SC-059`                                                |
| `PULSE-FR-057`                   | Run step 2, `PULSE-SC-060`                                                                |
| `PULSE-FR-058`, `PULSE-FR-059`   | Run steps 3 and 4, `PULSE-DD-029`, `PULSE-SC-061`, `PULSE-SC-071`                         |
| `PULSE-FR-060`                   | Two states on one lookup, `PULSE-DD-029`, `PULSE-SC-061`                                  |
| `PULSE-FR-061`                   | Section 4.5, `PULSE-SC-061`                                                               |
| `PULSE-FR-062`                   | Run step 1, `PULSE-SC-062`                                                                |
| `PULSE-FR-063` to `PULSE-FR-065` | `Value.place`, `Value.weather`, the pages, `PULSE-DD-033`, `PULSE-SC-063`, `PULSE-SC-068` |
| `PULSE-FR-066`                   | `GET /sources`, `PULSE-DD-033`, `PULSE-SC-063`, `PULSE-SC-068`                            |
| `PULSE-FR-067`                   | Section 4.3 configuration, `PULSE-SC-064`                                                 |
| `PULSE-FR-068`                   | `placeUserAgent`, `PULSE-SC-065`                                                          |
| `PULSE-NFR-003`                  | `PULSE-DD-025`, `PULSE-SC-055`                                                            |
| `PULSE-NFR-004`                  | `PULSE-DD-030`, `PULSE-SC-066`, `PULSE-SC-070`                                            |
| `PULSE-NFR-005`                  | `PULSE-DD-027`, `PULSE-SC-067`                                                            |
| `PULSE-NFR-006`                  | `zone.Finder`, `PULSE-DD-028`, `PULSE-SC-057`                                             |
| `PULSE-NFR-007`                  | Run steps 1 and 2, `PULSE-SC-062`                                                         |
| `PULSE-INV-005`                  | `pulse_lookup_final`, `pulse_refuse_update`, `PULSE-SC-069`                               |
| `PULSE-INV-006`                  | `PULSE-DD-027`, `PULSE-SC-065`                                                            |
| `PULSE-INV-007`                  | Section 4.2 scope, `PULSE-SC-069`                                                         |

## 3. Guideline compliance

| Rule      | Guideline         | How this specification obeys it                                                            |
| --------- | ----------------- | ------------------------------------------------------------------------------------------ |
| `DAT-001` | Data              | Three tables in the schema `pulse`.                                                        |
| `DAT-009` | Data              | Each table has `id UUID DEFAULT uuidv7()`. An insert names no `id`.                        |
| `OWN-004` | Ownership         | Each table is scoped to a user. A place of Nina is no cache of Beka.                       |
| `OWN-006` | Ownership         | Each table forces row level security on `user_id`.                                         |
| `OWN-008` | Ownership         | No repository filters by `user_id`.                                                        |
| `OWN-009` | Ownership         | `lookup` runs for each active user.                                                        |
| `JOB-005` | Jobs              | `job.Lookup` implements `pluginapi.CronJob`.                                               |
| `JOB-006` | Jobs              | A run that still waits on the place limiter skips the next hour. The next run catches up.  |
| `JOB-007` | Jobs              | A failed lookup is no error of the run. A failed read or write of the database is.         |
| `EXT-001` | External services | `service/place-client.go` and `service/weather-client.go`, as `tile-client.go` of parking. |
| `EXT-002` | External services | resty, with the base address from the configuration and `Accept` at construction.          |
| `EXT-003` | External services | `PlaceSource` and `WeatherSource`, each asserted on its client.                            |
| `EXT-005` | External services | A status that is not 200 is a failed lookup.                                               |
| `EXT-006` | External services | `dto/place.go` and `dto/weather.go` convert to `model.Place` and `model.DayWeather`.       |
| `EXT-007` | External services | `errs.ErrPlaceSource`, `errs.ErrWeatherSource`, wrapped with the status and the body.      |
| `CFG-006` | Configuration     | `config.Config` decodes with `pluginconfig.DecodeAndValidateConfig`.                       |
| `CFG-007` | Configuration     | The addresses and the attributions are values of the installation.                         |
| `RES-001` | REST              | `GET /sources` answers one resource, as `GET /settings` does.                              |

## 4. Design

### 4.1 Components

Every path is under `plugins/pulse/`.

| Path                                         | Change | Holds                                                                                                                              |
| -------------------------------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------- |
| `config/config.go`                           | create | `Config`, `PlaceConfig`, `WeatherConfig`, with the keys of section 4.3                                                             |
| `db/migrations/20261129100000_*`             | create | The three tables, the two triggers, `question_values_location_idx`, and `question_values_user_id_key`                              |
| `model/place.go`                             | create | `Place`, `DayWeather`, `Lookup`, `Cell`, the states, and the conditions                                                            |
| `model/value.go`                             | change | `Value` embeds `Located`, the joined columns of its lookup, place, and day weather                                                 |
| `repository/lookup.go`                       | create | `Lookup.ListUnadopted`, `Insert`, `ListDuePlaces`, `ListDueWeathers`, `SetPlace`, `SetWeather`, `FailPlace`, `FailWeather`         |
| `repository/place.go`                        | create | `Place.GetByCell`, `Place.Insert`                                                                                                  |
| `repository/day_weather.go`                  | create | `DayWeather.GetByCellDay`, `DayWeather.Insert`                                                                                     |
| `repository/value.go`                        | change | `valueColumns` and the `FROM` of `List`, `Latest`, `ListOfPrompts` join the lookup, the place, the weather                         |
| `zone/finder.go`                             | create | `Finder`, over `tzf.NewEmbeddedFinder()`, with `Zone(lat, lng float64) *time.Location`                                             |
| `service/place-client.go`                    | create | `PlaceSource`, `PlaceClient`                                                                                                       |
| `service/weather-client.go`                  | create | `WeatherSource`, `WeatherClient`                                                                                                   |
| `dto/place.go`, `dto/weather.go`             | create | The answers of the two sources, and their conversion                                                                               |
| `errs/errs.go`                               | change | `ErrPlaceSource`, `ErrWeatherSource`, `ErrNoPlace`                                                                                 |
| `service/doc.go`, `dto/doc.go`, `job/doc.go` | create | The package comments (`PKG-003`). `job/tick.go` loses its own                                                                      |
| `job/lookup.go`                              | create | `Lookup`, the `pluginapi.CronJob` of section 4.4, and `NewPlaceLimiter`                                                            |
| `handler/value.go`                           | change | `valueResponse` gains `place` and `weather`                                                                                        |
| `handler/source.go`                          | create | `GET /sources`                                                                                                                     |
| `main.go`                                    | change | `New` decodes the configuration, builds the finder, the clients, and the limiter, and adds the job. `Meta.Version` becomes `0.2.0` |
| `ui/src/api/`                                | change | `Place`, `DayWeather`, `Sources`, and `getSources`                                                                                 |
| `ui/src/lib/text.ts`                         | change | `placeText(value)`, `weatherText(value)`                                                                                           |
| `ui/src/lib/Sources.svelte`                  | create | The attribution line of `PULSE-FR-066`, or an error with a retry when `GET /sources` fails                                         |
| `ui/src/pages/data/Data.svelte`              | change | The place and the weather on each location row, and `Sources` under the list                                                       |
| `ui/src/pages/history/History.svelte`        | change | The same, on a location question of a round                                                                                        |
| `go.mod`                                     | change | `libs/pluginconfig`, `resty.dev/v3`, `github.com/ringsaturn/tzf/v2 v2.3.0`, `golang.org/x/time`                                    |

`spec.md` section 4.2 no longer holds: pulse reads the configuration of section 4.3.

### 4.2 Data model

| Table              | Schema  | Scope  | Migration          | Realizes                                          |
| ------------------ | ------- | ------ | ------------------ | ------------------------------------------------- |
| `places`           | `pulse` | scoped | `20261129100000_*` | `PULSE-FR-050` to `PULSE-FR-052`, `PULSE-NFR-005` |
| `day_weathers`     | `pulse` | scoped | `20261129100000_*` | `PULSE-FR-053`, `PULSE-FR-054`, `PULSE-NFR-005`   |
| `location_lookups` | `pulse` | scoped | `20261129100000_*` | `PULSE-FR-055` to `PULSE-FR-060`, `PULSE-INV-005` |

```mermaid
erDiagram
    question_values ||--o| location_lookups : "a location value"
    location_lookups }o--o| places : "place_id"
    location_lookups }o--o| day_weathers : "weather_id"
```

A cell is the coordinate rounded to two decimals. Each table follows the conventions
of `spec-data.md`: `<scope>`, `created_at`, `updated_at`, the policy
`<table>_user_isolation`, and forced row level security. Only `location_lookups`
takes `set_updated_at`, because the other two refuse every update. The migration adds
`question_values_user_id_key UNIQUE (user_id, id)`, which the reference of a lookup
to its value needs.

```sql
CREATE TABLE places (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    cell_lat     NUMERIC(5, 2) NOT NULL,
    cell_lng     NUMERIC(6, 2) NOT NULL,
    found        BOOLEAN NOT NULL,
    city         TEXT,
    region       TEXT,
    country      TEXT,
    country_code CHAR(2) CHECK (country_code ~ '^[A-Z]{2}$'),
    CONSTRAINT places_user_id_key UNIQUE (user_id, id),
    CONSTRAINT places_cell_key UNIQUE (user_id, cell_lat, cell_lng),
    CONSTRAINT places_found_check CHECK (found OR num_nulls(city, region, country, country_code) = 4)
);

CREATE TABLE day_weathers (
    id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    cell_lat           NUMERIC(5, 2) NOT NULL,
    cell_lng           NUMERIC(6, 2) NOT NULL,
    local_date         DATE NOT NULL,
    temperature_max    NUMERIC(4, 1) NOT NULL,
    temperature_min    NUMERIC(4, 1) NOT NULL,
    temperature_mean   NUMERIC(4, 1) NOT NULL,
    precipitation_mm   NUMERIC(6, 1) NOT NULL CHECK (precipitation_mm >= 0),
    snowfall_cm        NUMERIC(6, 1) NOT NULL CHECK (snowfall_cm >= 0),
    sunshine_hours     NUMERIC(3, 1) NOT NULL CHECK (sunshine_hours BETWEEN 0 AND 24),
    wind_speed_max_kmh NUMERIC(5, 1) NOT NULL CHECK (wind_speed_max_kmh >= 0),
    condition          TEXT NOT NULL CHECK (condition IN ('clear', 'partly_cloudy',
        'overcast', 'fog', 'drizzle', 'rain', 'snow', 'thunderstorm')),
    CONSTRAINT day_weathers_user_id_key UNIQUE (user_id, id),
    CONSTRAINT day_weathers_cell_day_key UNIQUE (user_id, cell_lat, cell_lng, local_date)
);

CREATE TABLE location_lookups (
    id                   UUID PRIMARY KEY DEFAULT uuidv7(),
    <scope>,
    value_id             UUID NOT NULL,
    cell_lat             NUMERIC(5, 2) NOT NULL,
    cell_lng             NUMERIC(6, 2) NOT NULL,
    zone                 TEXT NOT NULL,
    local_date           DATE NOT NULL,
    place_state          TEXT NOT NULL CHECK (place_state IN ('pending', 'done', 'unknown')),
    place_id             UUID,
    place_failures       INTEGER NOT NULL DEFAULT 0,
    place_failed_since   TIMESTAMPTZ,
    place_next_at        TIMESTAMPTZ NOT NULL,
    weather_state        TEXT NOT NULL CHECK (weather_state IN ('pending', 'done', 'unknown')),
    weather_id           UUID,
    weather_failures     INTEGER NOT NULL DEFAULT 0,
    weather_failed_since TIMESTAMPTZ,
    weather_next_at      TIMESTAMPTZ NOT NULL,
    CONSTRAINT location_lookups_value_key UNIQUE (user_id, value_id),
    CONSTRAINT location_lookups_value_fkey FOREIGN KEY (user_id, value_id)
        REFERENCES question_values (user_id, id) ON DELETE CASCADE,
    CONSTRAINT location_lookups_place_fkey FOREIGN KEY (user_id, place_id)
        REFERENCES places (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT location_lookups_weather_fkey FOREIGN KEY (user_id, weather_id)
        REFERENCES day_weathers (user_id, id) ON DELETE RESTRICT,
    CONSTRAINT location_lookups_place_check CHECK ((place_state = 'done') = (place_id IS NOT NULL)),
    CONSTRAINT location_lookups_weather_check CHECK ((weather_state = 'done') = (weather_id IS NOT NULL))
);

CREATE INDEX location_lookups_place_due_idx ON location_lookups (user_id, place_next_at)
    WHERE place_state = 'pending';
CREATE INDEX location_lookups_weather_due_idx ON location_lookups (user_id, weather_next_at)
    WHERE weather_state = 'pending';
CREATE INDEX question_values_location_idx ON question_values (user_id, occurred_at)
    WHERE type = 'location';
```

`places` and `day_weathers` refuse every `UPDATE` through the trigger function
`pulse_refuse_update()`. `pulse_lookup_final()` refuses an `UPDATE` of
`location_lookups` that changes `place_state` or `weather_state` away from `done` or
`unknown` (`PULSE-INV-005`).

### 4.3 Declarations

**Cron jobs.**

| Identifier | Schedule    | Acts for  | Behavior                                                   | Realizes                                          |
| ---------- | ----------- | --------- | ---------------------------------------------------------- | ------------------------------------------------- |
| `lookup`   | `5 * * * *` | Each user | Adopts the values whose local day ended, and looks them up | `PULSE-FR-050` to `PULSE-FR-062`, `PULSE-NFR-003` |

**HTTP routes.** The prefix and the permission are those of `spec.md` section 4.3.

| Method | Path                     | Access         | Change                                                 | Realizes                         |
| ------ | ------------------------ | -------------- | ------------------------------------------------------ | -------------------------------- |
| `GET`  | `/sources`               | `checkins.use` | create: the attribution of the two sources             | `PULSE-FR-066`                   |
| `GET`  | `/questions/{id}/values` | `checkins.use` | change: a location value carries `place` and `weather` | `PULSE-FR-063` to `PULSE-FR-065` |
| `GET`  | `/rounds`                | `checkins.use` | change: the same, on the value of a location question  | `PULSE-FR-063` to `PULSE-FR-065` |

**Configuration scheme.** Under the entry of `pulse.so` in `config.yaml`.

| Key                       | Type     | Default                                   | Secret | Realizes       |
| ------------------------- | -------- | ----------------------------------------- | ------ | -------------- |
| `place.base_url`          | URL      | `https://nominatim.openstreetmap.org`     | no     | `PULSE-FR-067` |
| `place.attribution`       | string   | `© OpenStreetMap contributors`            | no     | `PULSE-FR-066` |
| `place.attribution_url`   | URL      | `https://www.openstreetmap.org/copyright` | no     | `PULSE-FR-066` |
| `place.timeout`           | duration | `10s`, at most `30s`                      | no     | `PULSE-FR-058` |
| `weather.base_url`        | URL      | `https://api.open-meteo.com`              | no     | `PULSE-FR-067` |
| `weather.attribution`     | string   | `Weather data by Open-Meteo.com`          | no     | `PULSE-FR-066` |
| `weather.attribution_url` | URL      | `https://open-meteo.com/`                 | no     | `PULSE-FR-066` |
| `weather.timeout`         | duration | `10s`, at most `30s`                      | no     | `PULSE-FR-058` |

### 4.4 Flow

`job.Lookup.Run(ctx)` with `now = now()`. Every database step is its own
`PluginDB.WithTx`. No request to a source runs inside a transaction.

1. Read `settings`. No row, or `enabled` false: return. No other read and no write
   (`PULSE-FR-062`, `PULSE-NFR-007`). `paused_until` is not read.
2. **Adopt.** `Lookup.ListUnadopted(ctx, 500)` answers the location values with no
   row in `location_lookups`, oldest first. For each value:
   - `zone = finder.Zone(lat, lng)`, `local_date` is the date of `occurred_at` in
     `zone`, and `day_end` is the midnight that follows `local_date` in `zone`.
   - `day_end > now`: skip, and write nothing (`PULSE-FR-055`).
   - Otherwise insert a row with the cell, the zone, and the local date, both states
     `pending`, and both `next_at = now`. When `now - day_end > 90 days`, the weather
     state is `unknown` at the insert (`PULSE-FR-057`). `ON CONFLICT DO NOTHING` on
     `location_lookups_value_key`.
3. **Places.** `Lookup.ListDuePlaces(ctx, now, 20)` answers the rows with
   `place_state = 'pending' AND place_next_at <= now`, oldest first. For each row:
   - `Place.GetByCell(cell)` holds a place: `SetPlace(row, place)`. No request.
   - Otherwise `limiter.Wait(ctx)`, then `PlaceSource.Reverse(ctx, cell)`. A place:
     `Place.Insert` with `found` true, then `SetPlace`. `errs.ErrNoPlace`: insert with
     `found` false, then `SetPlace` (`PULSE-FR-052`). An error: `FailPlace(row, now)`.
4. **Day weathers.** `Lookup.ListDueWeathers(ctx, now, 100)`, as step 3, with
   `DayWeather.GetByCellDay(cell, local_date)` and
   `WeatherSource.Day(ctx, cell, zone, local_date)`, and no limiter.
5. Return nil. Only a failure of the database returns an error (`JOB-007`).

`Insert` on `places` and `day_weathers` uses `ON CONFLICT ... DO NOTHING` on the key
of the cell, then reads the row, so two runs that race keep one row.

`FailPlace(row, now)` sets `place_failures + 1`, `place_failed_since` to itself or
`now`, and `place_next_at = now + min(2^(failures - 1) hours, 24 hours)`. When
`now - place_failed_since >= 7 days`, it sets `place_state = 'unknown'` instead
(`PULSE-FR-058`, `PULSE-FR-059`). `FailWeather` does the same on the weather columns.

```mermaid
sequenceDiagram
    participant S as Scheduler
    participant L as job.Lookup
    participant D as Schema pulse
    participant P as Place source
    participant W as Weather source
    S->>L: Run, for Nina, at 00:05 Tbilisi on 25 Nov
    L->>D: settings, then the values with no lookup
    L->>L: zone, local day, the day ended
    L->>D: insert the lookup, both pending
    L->>D: a place for the cell?
    L->>P: reverse, the cell, after the limiter
    L->>D: insert the place, set the lookup done
    L->>D: a day weather for the cell and the day?
    L->>W: forecast, the cell, the zone, one day
    L->>D: insert the day weather, set the lookup done
```

**The place client.** `GET {base_url}/reverse` with `lat` and `lon` at two decimals,
`format=jsonv2`, `zoom=10`, `layer=address`, `addressdetails=1`, and the headers
`Accept: application/json`, `Accept-Language: en`, and
`User-Agent: Maroid/<Meta.Version> (pulse place lookup)` (`placeUserAgent`, `PULSE-FR-068`).
A 200 with the member `error` and no `address`, or with an `address` that names no
part of `PULSE-DD-031`, answers `errs.ErrNoPlace`. `PULSE-DD-031`
gives the fields.

**The weather client.** `GET {base_url}/v1/forecast` with `latitude` and
`longitude` at two decimals, `timezone=<zone>`, `start_date` and `end_date` both the
local date, and `daily=temperature_2m_max,temperature_2m_min,temperature_2m_mean,precipitation_sum,snowfall_sum,sunshine_duration,wind_speed_10m_max,weather_code`.
The units are the defaults: °C, mm, cm, seconds, km/h. Sunshine divides by 3600. A
`null` in any daily array, or a weather code outside `PULSE-DD-032`, is a failed
lookup.

**The wire.** A location value carries two objects. A value with no row in
`location_lookups` reads `not_yet` for both.

| Object    | `state`                                   | Members when `known`                                                                                                                     |
| --------- | ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `place`   | `not_yet`, `known`, `no_place`, `unknown` | `city`, `region`, `country`, `country_code`, each optional                                                                               |
| `weather` | `not_yet`, `known`, `unknown`             | `date`, `condition`, `temperature_max`, `temperature_min`, `temperature_mean`, `precipitation`, `snowfall`, `sunshine`, `wind_speed_max` |

`pending` reads `not_yet`. `done` with `found` false reads `no_place`.

**The deck.** Data and History show, on each location value, beside the coordinates
and the map link:

| `state`    | Place                                                                                          | Weather                                 |
| ---------- | ---------------------------------------------------------------------------------------------- | --------------------------------------- |
| `known`    | `placeText`: city, region, country, with an empty part and a region equal to the city left out | `weatherText`: `Rain, 12° / 4°, 3.2 mm` |
| `not_yet`  | `Place not yet known`                                                                          | `Weather not yet known`                 |
| `no_place` | `No place`                                                                                     | as its own state                        |
| `unknown`  | `Place unknown`                                                                                | `Weather unknown`                       |

A page that shows one or more location values shows `Sources` under the list:
the two attributions of `GET /sources`, each a link to its URL (`PULSE-FR-066`).

### 4.5 Errors

| Condition                                                 | Behavior                                            |
| --------------------------------------------------------- | --------------------------------------------------- |
| A source answers a status that is not 200                 | `FailPlace` or `FailWeather`, and a warning         |
| A request times out, or the network fails                 | The same                                            |
| A body that does not decode, a `null`, or an unknown code | The same                                            |
| The place source answers `error` with no `address`        | `found` false. No failure                           |
| A lookup turns `unknown`                                  | A warning that names the 7 days                     |
| A read or a write of the database fails                   | The run answers the error (`JOB-007`)               |
| `finder.Zone` finds no zone                               | The `Etc/GMT` zone of the longitude, `PULSE-DD-028` |

A warning names the user, the value, the source, and the count of failures, and
carries the reason as the attribute `error` (`LOG-005`). The logger carries
`component` `worker` and `worker` `lookup`, as the cron worker of the hub does
(`LOG-003`). A warning never carries a coordinate or a place (`PULSE-FR-061`).

A failure that finds its lookup no longer pending, because another run settled it,
changes nothing and logs nothing.

## 5. Design decisions

### `PULSE-DD-025`

**Realizes:** `PULSE-FR-055`, `PULSE-FR-056`, `PULSE-NFR-003`, `PULSE-NFR-007`
**Decision:** A job `lookup` runs at minute 5 of every hour for each user. A run
adopts each location value whose local day ended, and looks it up in the same run.
Nothing is written before the day ends.
**Rationale:** The scheduler of the hub runs in one zone for every person, so one run
at midnight is midnight for one zone only. A run each hour reaches each zone within 65
minutes of its midnight, inside the 2 hours of `PULSE-NFR-003`. A value of any age
with no lookup is adopted by the same query, so an outage loses no day.
**Alternatives:** A task of the outbox: the outbox serves the hub alone (`JOB-009`),
so an ADR and a change of the host. A row at the answer: old values need a second
path, and a row exists before the day ends.

### `PULSE-DD-026`

**Realizes:** `PULSE-FR-050`, `PULSE-FR-053`, `PULSE-INV-005`
**Decision:** One row of `location_lookups` for each location value holds the zone,
the local day, and a state for the place and one for the weather. The place and the
day weather live in their own tables.
**Rationale:** Pulse never updates a value (`PULSE-DD-012`). One row keeps the two
retries apart (`PULSE-FR-060`) and gives the deck one join.
**Alternatives:** Two rows for each value, one for each kind: the same columns twice
with a kind column, and two joins.

### `PULSE-DD-027`

**Realizes:** `PULSE-NFR-005`, `PULSE-INV-006`
**Decision:** The cell is the coordinate rounded to 0.01 degree. A request sends the
cell, not the coordinate. A place is stored once for each cell of a person, and a day
weather once for each cell and day.
**Rationale:** 0.01 degree is at most 1.1 km, which names the city and the weather. A
person at home most days costs one place request in total, and one weather request a
day.
**Alternatives:** 0.001 degree: ten times the cells, and it names the street. A
cache that persons share: a shared table that reveals where another person was.

### `PULSE-DD-028`

**Realizes:** `PULSE-NFR-006`, `PULSE-FR-053`
**Decision:** `zone.Finder` wraps `tzf.NewEmbeddedFinder()` of
`github.com/ringsaturn/tzf/v2` v2.3.0, built once in `New`.
`GetTimezoneName(lng, lat)` takes the longitude first. An empty name, or a name that
`time.LoadLocation` refuses, answers the zone `Etc/GMT` of `round(lng / 15)` hours,
whose name inverts the sign: 3 hours east of UTC is `Etc/GMT-3`. The name stays an
IANA name, as `DAT-010` asks for the column `zone`.
**Rationale:** The embedded finder adds about 4 MB of read-only data and about 30 KB
of heap. A run calls it a few times an hour, so its speed does not matter. The code
is MIT, the data ODbL.
**Alternatives:** `NewDefaultFinder`: about 13 MiB of heap for a faster lookup that
the job does not need. `timezone=auto` of the weather source: a second request that
`PULSE-NFR-005` forbids. The zone of the profile: the wrong day after a flight west.

### `PULSE-DD-029`

**Realizes:** `PULSE-FR-058` to `PULSE-FR-060`
**Decision:** A failure doubles the wait from 1 hour to at most 24 hours. The lookup
turns `unknown` at the first failure that comes 7 days or more after the first
failure.
**Rationale:** An outage of one hour costs one hour. A week of failures costs at most
12 requests for one value.
**Alternatives:** A retry every hour: 168 requests to a source that refuses the cell.

### `PULSE-DD-030`

**Realizes:** `PULSE-NFR-004`
**Decision:** One `rate.Limiter` of `golang.org/x/time/rate` with
`rate.Every(15 * time.Second)` and a burst of 1 serves every place request of the
process. `job.NewPlaceLimiter` builds it, and `New` builds one. A run sends at most 20 place requests.
**Rationale:** The policy allows 4 requests a minute to a periodic script. 20
requests wait at most 5 minutes, so a run ends before the next hour. A cell already
known costs no wait.
**Alternatives:** A lock in the database for the instance: the owner chose one limit
for each worker process.

### `PULSE-DD-031`

**Realizes:** `PULSE-FR-050` to `PULSE-FR-052`
**Decision:** The city is the first of `address.city`, `town`, `village`,
`hamlet`, and `municipality`. The region is the first of `state`, `region`,
`province`, and `county`. The country is `country`, the code `country_code` in upper
case. `zoom=10` asks for the city and nothing finer.
**Rationale:** OpenStreetMap tags a settlement by its size. Tbilisi is a `city`, a
village of Kakheti a `village`, and Kakheti a `state`.
**Alternatives:** `format=geocodejson` with admin levels: each country gives a level
another meaning.

### `PULSE-DD-032`

**Realizes:** `PULSE-FR-054`, `PULSE-FR-057`
**Decision:** The weather comes from the forecast endpoint for one past day in the
zone of `PULSE-DD-028`. The WMO code maps to a condition:

| Codes                          | Condition       |
| ------------------------------ | --------------- |
| 0, 1                           | `clear`         |
| 2                              | `partly_cloudy` |
| 3                              | `overcast`      |
| 45, 48                         | `fog`           |
| 51, 53, 55, 56, 57             | `drizzle`       |
| 61, 63, 65, 66, 67, 80, 81, 82 | `rain`          |
| 71, 73, 75, 77, 85, 86         | `snow`          |
| 95, 96, 97, 99                 | `thunderstorm`  |

**Rationale:** The forecast endpoint covers the last 92 days, which holds the 90 of
`PULSE-FR-057`, and answers a day as soon as it ends.
**Alternatives:** The archive endpoint: about 5 days late, and a second client.

### `PULSE-DD-033`

**Realizes:** `PULSE-FR-063` to `PULSE-FR-066`
**Decision:** A location value carries `place` and `weather` on the routes that
answer values. `GET /sources` answers the attribution and the URL of each source
from the configuration.
**Rationale:** A page reads its values in one request, as today. The owner chose the
attribution of the configuration over a copy on each row.
**Alternatives:** A route for the place of one value: one request for each row. An
attribution on each row: right after a change of source, at a column on every row.

## 7. Build plan

| #   | Step                                                                                                      | Realizes                                                             | Done |
| --- | --------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- | ---- |
| 1   | `config`, `New` decodes it, with `PULSE-SC-064` first                                                     | `PULSE-FR-067`                                                       | [x]  |
| 2   | The migration, the models, the repositories, with `PULSE-SC-069` first                                    | `PULSE-INV-005`, `PULSE-INV-007`                                     | [x]  |
| 3   | `zone.Finder`, with `PULSE-SC-057` first                                                                  | `PULSE-NFR-006`                                                      | [x]  |
| 4   | The two clients and their DTOs, with `PULSE-SC-065` first                                                 | `PULSE-FR-051`, `PULSE-FR-054`, `PULSE-FR-068`                       | [x]  |
| 5   | `job.Lookup` and the limiter, with `PULSE-SC-055` to `PULSE-SC-062`, `PULSE-SC-066`, `PULSE-SC-067` first | `PULSE-FR-050` to `PULSE-FR-062`, `PULSE-NFR-003` to `PULSE-NFR-005` | [x]  |
| 6   | `valueResponse`, `GET /sources`, `api.yaml`, with `PULSE-SC-063` first                                    | `PULSE-FR-063` to `PULSE-FR-066`                                     | [x]  |
| 7   | The pages Data and History, and `Sources`                                                                 | `PULSE-FR-063` to `PULSE-FR-066`                                     | [x]  |
| 8   | The build of the remote and the `.so` with `GOWORK=off`, then `PULSE-SC-068`                              | `PULSE-FR-063` to `PULSE-FR-066`                                     | [ ]  |

## Retired identifiers

This file has no retired identifier.
