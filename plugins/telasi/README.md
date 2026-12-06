# Telasi

Electricity bills and usage from [Telasi](https://telasi.ge).

Plugin identifier: `dev.maroid.telasi`.

## What it does

- Reads the billing items of the electricity account of a workspace.
- Collects them on the first day of each month.
- Sends the electricity bill of the last month.

The plugin has no pages on the deck.

## Account

A workspace connects one Telasi account on the deck: the email address, the password,
and the account number.

## Configuration

Every key has a default.

| Key                                     | Default                     |
| --------------------------------------- | --------------------------- |
| `base_url`                              | `https://app.telasi.ge/api` |
| `cron_schedule.billing_items_collector` | `0 10 1 * *`                |

## Build

```sh
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/telasi.so ./plugins/telasi
```
