# Tbilisi Parking

Start and stop a parking session in Tbilisi, and check the balance.

Plugin identifier: `dev.maroid.parking`.

## What it does

- Starts and stops a parking session from Telegram or from the deck.
- Shows the active session and the balance. The Telegram buttons are **Start**,
  **Stop**, **Status**, and **Balance**.
- Collects the past sessions and the transactions every hour.
- Shows the nearby parking lots on a map.
- Adds a widget of the balance to the dashboard.

## Account

Each person connects their own parking account on the deck: the username and the
password.

## Configuration

Every key has a default.

| Key                               | Default                                          |
| --------------------------------- | ------------------------------------------------ |
| `base_url`                        | `https://api.municipal.gov.ge`                   |
| `request_timeout`                 | `15s`                                            |
| `collector_pages`                 | `5`, from 1 to 20                                |
| `cron_schedule.history_collector` | `15 * * * *`                                     |
| `map.tile_url`                    | `https://tile.openstreetmap.org/{z}/{x}/{y}.png` |
| `map.attribution`                 | `© OpenStreetMap contributors`                   |
| `map.max_zoom`                    | `19`, from 15 to 22                              |
| `map.timeout`                     | `3s`, at most `4s`                               |

## Commands

```sh
go run ./apps/hub/cmd dev-maroid-parking backfill --help
```

`backfill` collects the full parking history of one user.

## Build

```sh
pnpm --filter ./plugins/parking/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/parking.so ./plugins/parking
```

## Specification

- [`specs/features/parkacc/`](../../specs/features/parkacc/requirements.md): the account
- [`specs/features/parkhist/`](../../specs/features/parkhist/requirements.md): the history
- [`specs/features/parkmap/`](../../specs/features/parkmap/requirements.md): the map
