# Drivvo

Vehicles, refuels, maintenance, and costs from [Drivvo](https://www.drivvo.com).

Plugin identifier: `dev.maroid.drivvo`.

## What it does

- Reads the car log of a workspace: each vehicle, its refuels, its services, its
  expenses, and its reminders.
- Collects the log every hour.
- Shows the vehicles and their costs on the deck, with a widget on the dashboard.

## Account

A workspace connects one Drivvo account on the deck: the email address and the
password.

## Configuration

Every key has a default.

| Key                               | Default                  |
| --------------------------------- | ------------------------ |
| `base_url`                        | `https://api.drivvo.com` |
| `request_timeout`                 | `15s`                    |
| `app_version`                     | `23`                     |
| `app_version_name`                | `14.2.3`                 |
| `cron_schedule.car_log_collector` | `0 * * * *`              |

## Build

```sh
pnpm --filter ./plugins/drivvo/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/drivvo.so ./plugins/drivvo
```

## Specification

[`specs/features/drivvo/`](../../specs/features/drivvo/requirements.md)
