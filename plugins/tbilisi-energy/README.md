# Tbilisi Energy

Gas bills and usage from [Tbilisi Energy](https://te.ge).

Plugin identifier: `dev.maroid.tbilisi-energy`.

## What it does

- Reads the gas account and the transactions of a workspace.
- Collects the transactions on the first day of each month.
- Sends the gas bill of the last month, with its receipt.
- Shows the usage on the deck, with a widget on the dashboard.

## Account

A workspace connects one Tbilisi Energy account on the deck (the username and the
password), then assigns its customer.

## Configuration

Every key has a default.

| Key                                    | Default            |
| -------------------------------------- | ------------------ |
| `base_url`                             | `https://my.te.ge` |
| `request_timeout`                      | `15s`              |
| `cron_schedule.transactions_collector` | `0 10 1 * *`       |

## Commands

```sh
go run ./apps/hub/cmd dev-maroid-tbilisi-energy backfill --help
```

`backfill` collects the transactions of one workspace for a period.

## Build

```sh
pnpm --filter ./plugins/tbilisi-energy/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/tbilisi-energy.so ./plugins/tbilisi-energy
```

## Specification

[`specs/features/gasacc/`](../../specs/features/gasacc/requirements.md)
