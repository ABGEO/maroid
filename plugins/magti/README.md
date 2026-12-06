# Magti

Mobile and home line balances and traffic from [Magti](https://www.magticom.ge).

Plugin identifier: `dev.maroid.magti`.

## What it does

- Reads the state of a subscriber of a workspace: the balance, the packages, and the
  traffic.
- Collects the traffic and the money every morning.
- Shows the lines on the deck, with a widget on the dashboard.

## Account

A workspace connects one Magti account on the deck (the phone number or the
username, and the password), then assigns its subscriber.

## Configuration

Every key has a default.

| Key                               | Default                   |
| --------------------------------- | ------------------------- |
| `base_url`                        | `https://www.magticom.ge` |
| `request_timeout`                 | `15s`                     |
| `state_timeout`                   | `4s`, at most `4s`        |
| `cron_schedule.traffic_collector` | `0 9 * * *`               |

## Commands

```sh
go run ./apps/hub/cmd dev-maroid-magti backfill --help
```

`backfill` collects the traffic and the money of one workspace for a period.

## Build

```sh
pnpm --filter ./plugins/magti/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/magti.so ./plugins/magti
```

## Specification

[`specs/features/magtiacc/`](../../specs/features/magtiacc/requirements.md)
