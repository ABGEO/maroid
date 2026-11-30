---
id: ADR-0032
title: A plugin groups its navigation entries
type: adr
status: accepted
created: 2026-11-30
updated: 2026-11-30
decided: 2026-11-30
changes: [UI-005, GLO-navigation-group]
supersedes:
superseded_by:
---

# A plugin groups its navigation entries

## Context

`UIManifest.Routes` is a flat list of navigation entries, and the deck lists them in
one fold under the plugin. Pulse declares nine entries and Drivvo eight. `NAVGRP`
asks for a navigation group: a label with no address that folds related entries.

## Decision

`UIRoute` gains `Children`. A route with children is a navigation group. It has a
label and no path, and its children are navigation entries. The hub refuses a
plugin whose group has a path, holds no entry, or holds a group. One path names at
most one navigation entry of a plugin, and the hub refuses a plugin that repeats
one. The component `UIManifest` of `pcap/api.yaml` gains the optional `children`,
and its `path` becomes optional.

## Rationale

The field is additive, so every plugin of both repositories compiles with no change
to its source. The hub already checks the navigation entries at the load, so the
checks of a group sit in the same registrar. One level of groups keeps the
navigation at four levels: Plugins, the plugin, the group, the entry.

## Alternatives

| Alternative                                  | Why we did not select it                                                             |
| -------------------------------------------- | ------------------------------------------------------------------------------------ |
| A separate `UIGroup` type in a list of items | Every plugin of both repositories changes in one step.                               |
| A group inside a group                       | The narrow sidebar holds five levels of indent. No plugin needs more than one level. |
| A group with an address of its own           | One click would both open a page and fold the group.                                 |

## Consequences

- Positive: a plugin with many pages shows them in short folds.
- Negative: every plugin rebuilds against the new `pluginapi`, as `BLD-004` demands.
- Work that follows: `UI-005` gains the group. `NAVGRP` builds the checks and the
  deck. Each plugin adopts groups in a change of its own.
