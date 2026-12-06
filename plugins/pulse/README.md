# Pulse

Check-ins that ask about your day on Telegram, and the values of the answers.

Plugin identifier: `dev.maroid.pulse`.

## What it does

- Keeps your own check-ins. A check-in is a set of questions that Pulse asks on
  Telegram at the time you choose. The Telegram buttons **Pause** and **Resume** stop
  and restart a check-in.
- Records each answer as a value. A question takes a scale, a yes or no, a number, a
  choice, a text, or a location.
- Adds the weather and the name of a place to an answer with a location.
- Imports values from Swarm check-ins, JetLovers flights, and Apple Health metrics.
- Shows the values on the deck: the history, a calendar, a map, and a year grid of
  the days. The widget **Today** shows the values of the day.

## Configuration

Every key has a default. Swarm stays off until you set both of its credentials.

| Key                                      | Default                                          |
| ---------------------------------------- | ------------------------------------------------ |
| `map.tile_url`                           | `https://tile.openstreetmap.org/{z}/{x}/{y}.png` |
| `map.max_zoom`                           | `19`                                             |
| `place.base_url`                         | `https://nominatim.openstreetmap.org`            |
| `weather.base_url`                       | `https://api.open-meteo.com`                     |
| `swarm.client_id`, `swarm.client_secret` | None. Create an app on Foursquare.               |
| `swarm.api_url`                          | `https://api.foursquare.com`                     |
| `swarm.auth_url`                         | `https://foursquare.com`                         |
| `swarm.version`                          | `20261129`                                       |
| `jetlovers.api_url`                      | `https://api.jetlovers.com`                      |

Each source also takes `attribution`, `attribution_url`, and `timeout` (`10s`, at most
`30s`). [`config/config.go`](config/config.go) holds every key.

## Commands

```sh
go run ./apps/hub/cmd dev-maroid-pulse swarm backfill --help
```

`swarm backfill` records the Swarm check-ins of one person for a period.

## Build

```sh
pnpm --filter ./plugins/pulse/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/pulse.so ./plugins/pulse
```

Run the tests one package at a time: `go test -p 1 ./...`. The packages start
PostgreSQL in containers, and parallel packages time out.

## Specification

[`specs/features/pulse/`](../../specs/features/pulse/requirements.md)
