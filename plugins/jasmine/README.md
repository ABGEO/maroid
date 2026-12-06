# Jasmine

Plants, their environments, and their care.

Plugin identifier: `dev.maroid.jasmine`.

## What it does

- Keeps the plants of a workspace, grouped by environment, such as a room or a balcony.
- Keeps a maintenance log: watering, fertilizing, misting, pruning, repotting, and
  cleaning.
- Sends a care reminder every morning with the due and the overdue care, grouped by
  environment. The Telegram button **Needs care** shows the same list.
- Records the readings of the sensor node in
  [`firmware/jasmine-node`](../../firmware/jasmine-node) over MQTT.
- Shows the plants on the deck, with a widget of the plants that need care.

## Configuration

| Key                           | Default     |
| ----------------------------- | ----------- |
| `cron_schedule.care_reminder` | `0 9 * * *` |

The sensor readings need the `mqtt` section of the hub configuration.

## Build

```sh
pnpm --filter ./plugins/jasmine/ui build
CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/jasmine.so ./plugins/jasmine
```

## Specification

[`specs/features/garden/`](../../specs/features/garden/requirements.md)
