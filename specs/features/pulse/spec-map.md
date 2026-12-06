---
id: PULSE
title: The check-ins of a person, the map of the location values
type: spec
status: approved
created: 2026-11-29
updated: 2026-12-02
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [UI, TS, RES, CFG, OWN, SEC, ERR]
requirements: features/pulse/requirements-map.md
---

# Specification: The map of the location values

`spec.md` holds the design of pulse. This file holds the page `/map`, the route that
reads the location values of a range, the page of one round, and the tile source.
[`spec-map-scenarios.md`](spec-map-scenarios.md) holds the scenarios.

## 2. Coverage

| Requirement                    | Realized by                                                                  |
| ------------------------------ | ---------------------------------------------------------------------------- |
| `PULSE-FR-069`                 | `GET /locations`, the page `/map`, `PULSE-DD-034`, `PULSE-SC-072`            |
| `PULSE-FR-070`                 | The range of `/map`, `PULSE-DD-040`, `PULSE-SC-072`, `PULSE-SC-073`          |
| `PULSE-FR-072`                 | The bound of `GET /locations`, `PULSE-DD-036`, `PULSE-SC-074`                |
| `PULSE-FR-073`                 | `frame` of `lib/map.ts`, `PULSE-DD-039`, `PULSE-SC-078`                      |
| `PULSE-FR-074`, `PULSE-FR-075` | The layers of `/map`, `PULSE-DD-037`, `PULSE-SC-078`                         |
| `PULSE-FR-076`                 | The groups of `lib/map.ts`, `PULSE-DD-034`, `PULSE-SC-078`                   |
| `PULSE-FR-077`, `PULSE-FR-078` | The details of `/map`, `PULSE-SC-072`, `PULSE-SC-078`                        |
| `PULSE-FR-079`                 | `GET /rounds/{id}`, the page `/history/rounds/:round`, `PULSE-DD-038`        |
| `PULSE-FR-080`, `PULSE-FR-081` | `map.*` of the configuration, `GET /sources`, `PULSE-DD-035`, `PULSE-SC-076` |
| `PULSE-FR-175`                 | `GET /locations` with no range, All of `/map`, `PULSE-DD-082`                |
| `PULSE-NFR-008`                | One answer for a range, `PULSE-DD-036`, `PULSE-SC-079`                       |
| `PULSE-INV-008`                | The tile layer, `PULSE-DD-035`, `PULSE-SC-080`                               |

`PULSE-SC-075` verifies `PULSE-FR-079` and `PULSE-SC-077` verifies `PULSE-FR-081`.
`PULSE-SC-073`, `PULSE-SC-186`, and `PULSE-SC-187` verify `PULSE-FR-175`.

## 3. Guideline compliance

| Rule      | Guideline     | How this specification obeys it                                                                |
| --------- | ------------- | ---------------------------------------------------------------------------------------------- |
| `UI-005`  | Web UI        | `/map` is a navigation entry after History. `/history/rounds/:round` is a page with no entry.  |
| `UI-007`  | Web UI        | Both pages read through `createPulseApi`, over `host.api`.                                     |
| `UI-008`  | Web UI        | The link to a round is `host.href('/history/rounds/' + id)`.                                   |
| `TS-002`  | Frontend      | Both pages use runes. Leaflet lives behind `lib/map.ts`, which a `$effect` drives.             |
| `TS-005`  | Frontend      | `leaflet.css` lays out the map, and no rule of it colors a marker. A group is a daisyUI badge. |
| `RES-005` | REST          | A range holds at most 10,000 values, so `GET /locations` answers one list.                     |
| `RES-001` | REST          | `occurred_at` travels in UTC. The page shows it in `host.timeZone`.                            |
| `Z-118`   | REST          | Every new member is snake_case: `round_id`, `checkin_name`, `tile_url`, `max_zoom`.            |
| `ERR-003` | Errors        | A range over 10,000 values answers 422 at `/to`.                                               |
| `OWN-006` | Ownership     | The read joins tables that each force row level security on `user_id`.                         |
| `OWN-008` | Ownership     | `ListLocations` filters on no `user_id`.                                                       |
| `SEC-013` | Security      | Both new routes need `checkins.use`.                                                           |
| `CFG-005` | Configuration | The four keys of `map` decode with `DecodeAndValidateConfig`, with defaults.                   |
| `BLD-003` | Build         | The remote builds before the `.so`, and its new packages pin an exact version.                 |

## 4. Design

### 4.1 Components

| File                                  | Change | Holds                                                                                        |
| ------------------------------------- | ------ | -------------------------------------------------------------------------------------------- |
| `config/config.go`                    | change | `MapConfig{TileURL, Attribution, AttributionURL, MaxZoom}`, and `Config.Map`                 |
| `model/value.go`                      | change | `Mapped`: a `Value` with `RoundID *string` and `CheckinName *string`                         |
| `repository/value.go`                 | change | `Value.ListLocations(ctx, from, to time.Time, limit int) ([]model.Mapped, error)`            |
| `handler/location.go`                 | create | `LocationHandler`, `GET /locations`, `locationResponse`, `readLocationRange`                 |
| `handler/value.go`                    | change | `readSpan`: `readRange` and the bound of 366 days, which `Days` uses                         |
| `handler/round.go`                    | change | `RoundHandler.Get`, `GET /rounds/{id}`, over `Round.GetByID` and `presentRounds`             |
| `handler/source.go`                   | change | The member `map` of `GET /sources`                                                           |
| `main.go`                             | change | The entry `{Path: "/map", Label: "Map"}` after History, and `NewLocationHandler` in `Routes` |
| `ui/package.json`                     | change | `leaflet` 1.9.4 and `leaflet.markercluster` 1.5.3, with their types for the build            |
| `ui/src/api/types.ts`, `api/index.ts` | change | `Location`, `MapSource`, `locations.list(range)`, `rounds.get(id)`                           |
| `ui/src/entry.ts`                     | change | `/map` and `/history/rounds/:round`                                                          |
| `ui/src/vite-env.d.ts`                | create | The Vite client types, so the type check reads the imports of a stylesheet                   |
| `ui/src/lib/map.ts`                   | create | `createMap(element, source)`, `groupIcon(cluster)`, `frame(map, points)`                     |
| `ui/src/lib/RoundItem.svelte`         | create | One round with its questions, as the list of History draws it                                |
| `ui/src/lib/text.ts`                  | change | `sourceLabel(source)`: `telegram` reads "Check-ins", another source reads its own name       |
| `ui/src/pages/map/Map.svelte`         | create | The range, the layers, the map, the details, and the three attributions                      |
| `ui/src/pages/round/Round.svelte`     | create | One round by its identifier, with `RoundItem`                                                |
| `ui/src/pages/history/History.svelte` | change | Draws each round with `RoundItem`                                                            |

### 4.2 Data model

No table and no migration. `ListLocations` reads `valueSource` of `repository/value.go`,
which already joins the lookup, the place, and the day weather, and joins the round:

```sql
SELECT <valueColumns>, rd.id AS round_id, rd.checkin_name
FROM <valueSource>
LEFT JOIN prompts pr ON pr.id = v.prompt_id
LEFT JOIN rounds rd ON rd.id = pr.round_id
WHERE v.type = 'location' AND v.occurred_at >= :from AND v.occurred_at < :to
ORDER BY v.occurred_at DESC, v.id DESC
LIMIT :limit;
```

`question_values_location_idx (user_id, occurred_at)` serves the range. The handler
asks for 10,001 rows, so a 10,001st row means the range holds too many.

### 4.3 Declarations

**HTTP routes.** The prefix and the permission are those of `spec.md` section 4.3.

| Method | Path           | Access         | Change                                                   | Realizes                                                          |
| ------ | -------------- | -------------- | -------------------------------------------------------- | ----------------------------------------------------------------- |
| `GET`  | `/locations`   | `checkins.use` | create: the location values of a range, newest first     | `PULSE-FR-069` to `PULSE-FR-072`, `PULSE-FR-175`, `PULSE-NFR-008` |
| `GET`  | `/rounds/{id}` | `checkins.use` | create: one round with its questions                     | `PULSE-FR-079`                                                    |
| `GET`  | `/sources`     | `checkins.use` | change: the member `map`, with `tile_url` and `max_zoom` | `PULSE-FR-080`, `PULSE-FR-081`                                    |

**Pages.**

| Path                     | Entry | Shows                                                   | Realizes                                         |
| ------------------------ | ----- | ------------------------------------------------------- | ------------------------------------------------ |
| `/map`                   | Map   | The map of the location values of a range               | `PULSE-FR-069` to `PULSE-FR-080`, `PULSE-FR-175` |
| `/history/rounds/:round` | none  | One round with its questions, and a link to the history | `PULSE-FR-079`                                   |

**Configuration scheme.** Under the entry of `pulse.so` in `config.yaml`.

| Key                   | Type    | Default                                          | Secret | Realizes       |
| --------------------- | ------- | ------------------------------------------------ | ------ | -------------- |
| `map.tile_url`        | URL     | `https://tile.openstreetmap.org/{z}/{x}/{y}.png` | no     | `PULSE-FR-081` |
| `map.attribution`     | string  | `© OpenStreetMap contributors`                   | no     | `PULSE-FR-080` |
| `map.attribution_url` | URL     | `https://www.openstreetmap.org/copyright`        | no     | `PULSE-FR-080` |
| `map.max_zoom`        | integer | `19`, from 1 to 22                               | no     | `PULSE-FR-081` |

`map.tile_url` must hold `{z}`, `{x}`, and `{y}`. A value without one fails the start
of the plugin.

### 4.4 Flow

```mermaid
sequenceDiagram
    participant P as /map
    participant H as pulse
    participant T as Tile source
    P->>H: GET /sources
    H-->>P: map, place, weather
    P->>H: GET /locations?from&to
    H-->>P: items, newest first
    P->>T: tiles of the area on the screen
    T-->>P: images
```

1. The page reads `GET /sources` once, then builds the map with `createMap`.
2. The range starts at the last 30 days of `host.timeZone`, today included. All sends
   no `from` and no `to`.
3. Each change of the range reads `GET /locations` once. The page keeps the items of
   the range before it until the new answer arrives, and keeps them on a failure.
4. The page puts the items of the shown sources into one group layer for every source,
   and frames them. A hidden source takes its items out of the layer.
5. A press on a value or a flight opens its details in a dialog, the same dialog as
   `/calendar`. A press on a group zooms to its bounds, and at `max_zoom` the dialog
   lists the values of the group, newest first.

An item of `GET /locations` holds `id`, `occurred_at`, `source`, `latitude`,
`longitude`, `place`, and `weather` as `GET /questions/{id}/values` gives them, and
`round_id` and `checkin_name` for a value of a round.

### 4.5 Errors

| Condition                                       | Result                                                                     |
| ----------------------------------------------- | -------------------------------------------------------------------------- |
| `from` or `to` is no date, or `to` is before it | 400, the shared `request-invalid`                                          |
| One of `from` and `to` is absent                | 400, the shared `request-invalid`                                          |
| The range holds more than 10,000 values         | 422 at `/to`: "must end sooner, the range holds more than 10000 locations" |
| `GET /rounds/{id}` names a round of nobody      | 404. A round of Beka is a round of nobody for Nina                         |
| `GET /locations` fails in the deck              | An alert with a retry. The map keeps its markers                           |
| `GET /sources` fails in the deck                | An alert with a retry, and no map                                          |
| A tile fails                                    | Leaflet leaves the tile empty. The markers stay                            |

## 5. Design decisions

### `PULSE-DD-034`

**Realizes:** `PULSE-FR-069`, `PULSE-FR-076`
**Decision:** The map is Leaflet 1.9.4, and the groups are Leaflet.markercluster 1.5.3
with `maxClusterRadius` 60 and `spiderfyOnMaxZoom` false. A `clusterclick` at
`max_zoom` opens the list of the group. `groupIcon` draws a group as
`badge badge-primary` with its count.
**Rationale:** Leaflet is about 42 KB and needs no WebGL. markercluster draws 10,000
markers in one pass, divides a group on a closer zoom, and lists a group at
`max_zoom`. A daisyUI badge follows both themes, where the default icon of the
plugin has fixed colors.
**Alternatives:** MapLibre GL with vector tiles: about 250 KB and WebGL for a page of
points. Markers with no group: 300 evenings at home stack on one point.

### `PULSE-DD-035`

**Realizes:** `PULSE-FR-080`, `PULSE-FR-081`, `PULSE-INV-008`
**Decision:** The default tile source is the standard tile layer of OpenStreetMap,
and `GET /sources` gives its address, its attribution, and `max_zoom`. The tile layer
sets `referrerPolicy` to `strict-origin`, and an image of a tile sends no cookie.
**Rationale:** The address of a tile names only `{z}`, `{x}`, and `{y}`: the area on
the screen. The policy of the default source asks for a valid referrer, and
`strict-origin` sends the host of the deck and no path, so no workspace and no page
reach it. The deck calls the source, so the hub sends no request of its own.
**Alternatives:** A proxy of the tiles in the hub: every tile of every person crosses
the hub, and the hub needs a cache. A source that needs a key: a secret in a page.

### `PULSE-DD-036`

**Realizes:** `PULSE-FR-069`, `PULSE-FR-072`, `PULSE-NFR-008`
**Decision:** `GET /locations?from&to` answers `LocationList`, every item of the range
in one list, newest first. A range over 10,000 values answers 422.
**Rationale:** 5,000 items with a place and a day weather are about 1.5 MB of JSON,
one read on the local network. A page of 100 takes 50 requests and breaks the 2
seconds of `PULSE-NFR-008`. The group list of `PULSE-FR-078` reads the items already
in the browser.
**Alternatives:** Pages of 100: 50 requests. Points first and the details on a press:
one request on each press, and the group list waits for many.

### `PULSE-DD-037`

**Realizes:** `PULSE-FR-074`, `PULSE-FR-075`
**Decision:** The page holds one group layer for each `source` of the items, and a
set of the hidden sources in a `$state`. A change of the range refills each layer and
leaves the set as it is. The set lives in the page, and no reload keeps it.
**Rationale:** A layer is the source of `PULSE-FR-030`, so a later importer adds its
layer with no change of the page. A source that the range lacks keeps its toggle from
the answer before it.
**Alternatives:** A layer for each question: an import needs a question of its own.
A set in the URL: one toggle today.

### `PULSE-DD-038`

**Realizes:** `PULSE-FR-079`
**Decision:** `GET /rounds/{id}` answers one `Round`, as an item of `GET /rounds`. The
page `/history/rounds/:round` draws it with `RoundItem`, which History also uses.
**Rationale:** One component draws a round in both places, so they read the same. The
route reuses `Round.GetByID` and `presentRounds`.
**Alternatives:** A link to `/history/:checkin`: the person finds the round in a list.

### `PULSE-DD-039`

**Realizes:** `PULSE-FR-073`
**Decision:** `frame` fits the bounds of the shown items with a padding of 32 pixels.
Items that all share one point, one item included, center on it at zoom 12. No item
shows the world at zoom 2, with the empty state.
**Rationale:** Zoom 12 shows a city with its districts. A fit of the bounds of one
point zooms to `max_zoom`, where a street fills the map.
**Alternatives:** Keep the view of the person on a change of the range: the new values
can lie outside it.

### `PULSE-DD-040`

**Realizes:** `PULSE-FR-070`
**Decision:** The range is two date inputs, with the shortcuts 7, 30, and 365 days of
the data page, and All. The page refuses a first day after the last day before it
sends. All empties both inputs.
**Rationale:** The shortcuts cover most reads, and the inputs cover a trip of 1 to 7
November.
**Alternatives:** Shortcuts alone: no trip in the past.

### `PULSE-DD-082`

**Realizes:** `PULSE-FR-175`
**Decision:** `GET /locations` with neither `from` nor `to` reads every day. The
handler reads it as 1 January of the year 1 to 31 December 9999, so the three queries
keep their form. A range of any count of days is accepted, and 10,000 values stay the
bound. `PeriodBar` reads "All days".
**Rationale:** The deck knows no first day of the person. The bound of 10,000 values
already keeps an answer to the size of `PULSE-NFR-008`, and a bound of days only
refused a long range with few values.
**Alternatives:** The deck sends the first day of the person: one more read before
each All. A parameter `all`: a third member that contradicts `from` and `to`.

## 7. Build plan

| #   | Step                                                                               | Realizes                                          | Done |
| --- | ---------------------------------------------------------------------------------- | ------------------------------------------------- | ---- |
| 1   | `MapConfig`, and the member `map` of `GET /sources`                                | `PULSE-FR-080`, `PULSE-FR-081`                    | [x]  |
| 2   | `ListLocations`, `readSpan`, and `GET /locations`                                  | `PULSE-FR-069` to `PULSE-FR-072`, `PULSE-NFR-008` | [x]  |
| 3   | `GET /rounds/{id}`                                                                 | `PULSE-FR-079`                                    | [x]  |
| 4   | `RoundItem`, the page of one round, and History on `RoundItem`                     | `PULSE-FR-079`                                    | [x]  |
| 5   | The packages, `lib/map.ts`, the page `/map`, and the entry                         | `PULSE-FR-069` to `PULSE-FR-080`, `PULSE-INV-008` | [x]  |
| 6   | The build of the remote and the `.so` with `GOWORK=off`, then the manual scenarios | `PULSE-NFR-008`, `PULSE-INV-008`                  | [x]  |
| 7   | `readLocationRange`, and `GET /locations` with no bound of days                    | `PULSE-FR-175`                                    | [x]  |
| 8   | All on `/map`, and the date inputs with no bound of days                           | `PULSE-FR-175`                                    | [x]  |
| 9   | The build of the remote and the `.so` with `GOWORK=off`, then `PULSE-SC-187`       | `PULSE-FR-175`                                    | [x]  |

## Retired identifiers

This file has no retired identifier.
