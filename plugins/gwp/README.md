# GWP

Water bills and usage from [Georgian Water and Power](https://www.gwp.ge).

Plugin identifier: `dev.maroid.gwp`.

## What it does

- Reads the water meters and the balance of the customer of a workspace.
- Collects the readings on the 15th of each month.
- Sends a notification for each new reading, with the balance.
- Shows the usage on the deck, with a widget on the dashboard.

## Account

A workspace connects one GWP account on the deck (the username and the password),
then assigns its customer.

## Configuration

Every key has a default. The proxy is off unless you turn it on.

| Key                                | Default                              |
| ---------------------------------- | ------------------------------------ |
| `base_url`                         | `https://www.gwp.ge/api`             |
| `request_timeout`                  | `15s`                                |
| `cron_schedule.readings_collector` | `0 0 15 * *`                         |
| `proxy.enabled`                    | `false`                              |
| `proxy.scheme`                     | `https`                              |
| `proxy.host`, `proxy.port`         | None. Required when the proxy is on. |
| `proxy.username`, `proxy.password` | None                                 |

## Build

```sh
pnpm --filter ./plugins/gwp/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/gwp.so ./plugins/gwp
```

## Specification

[`specs/features/gwpacc/`](../../specs/features/gwpacc/requirements.md)
