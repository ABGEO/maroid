# Telmico

Electricity bills and usage from [Telmico](https://telmico.ge).

Plugin identifier: `dev.maroid.telmico`.

## What it does

- Reads the electricity account, the transactions, and the bills of a workspace.
- Collects them on the first day of each month.
- Sends the electricity bill of the last month, with its document.
- Shows the usage on the deck, with a widget on the dashboard.

## Account

A workspace connects one Telmico account on the deck (the username and the
password), then assigns its customer.

## Configuration

Every key has a default.

| Key                                    | Default                 |
| -------------------------------------- | ----------------------- |
| `base_url`                             | `https://my.telmico.ge` |
| `request_timeout`                      | `15s`                   |
| `cron_schedule.transactions_collector` | `0 10 1 * *`            |

## Commands

```sh
go run ./apps/hub/cmd dev-maroid-telmico backfill --help
```

`backfill` collects the transactions and the bills of one workspace for a period.

## Build

```sh
pnpm --filter ./plugins/telmico/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/telmico.so ./plugins/telmico
```

## Specification

[`specs/features/elecacc/`](../../specs/features/elecacc/requirements.md)
