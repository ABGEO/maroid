# Pensions

Contributions, asset value, and portfolios from the
[pension service of Georgia](https://pensions.ge).

Plugin identifier: `dev.maroid.pensions`.

## What it does

- Reads the pension account of a person: the summary, the contributions, and the
  shares of each portfolio.
- Collects the account on the first day of each month.
- Shows the account on the deck, with a widget on the dashboard.

## Account

Each person connects their own pension account on the deck: the username and the
password.

## Configuration

Every key has a default.

| Key                               | Default                        |
| --------------------------------- | ------------------------------ |
| `base_url`                        | `https://api7.pensions.ge/api` |
| `request_timeout`                 | `15s`                          |
| `cron_schedule.account_collector` | `0 10 1 * *`                   |

## Commands

```sh
go run ./apps/hub/cmd dev-maroid-pensions backfill --help
```

`backfill` collects the pension account of one user for a period.

## Build

```sh
pnpm --filter ./plugins/pensions/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/pensions.so ./plugins/pensions
```

## Specification

[`specs/features/pension/`](../../specs/features/pension/requirements.md)
