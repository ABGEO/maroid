---
id: ADR-0031
title: A plugin builds the address of its own route
type: adr
status: accepted
created: 2026-11-29
updated: 2026-11-29
decided: 2026-11-29
changes: []
supersedes:
superseded_by:
---

# A plugin builds the address of its own route

## Context

`PULSE-FR-106` connects a Swarm account through OAuth 2.0. Swarm sends the browser
back to a return address that Maroid names at the start, and the address must sit
under the host that the app registered at Swarm. `PULSE-DD-058` makes that return a
route of pulse, `GET /swarm/callback`, which `API-004` mounts under
`/workspaces/{workspaceId}/plugins/{id}/api`.

A plugin cannot build that address today. `pluginapi.PluginPages.PageURL` answers the
address of a page of the deck, from `auth.deck_url`. The public address of the hub is
`server.external_url`, and no interface of `libs/pluginapi` carries it. A plugin that
copies it into its own configuration holds a second value that drifts from the first.

A change to `libs/pluginapi` changes the build identifier of the package. Every plugin
then builds again (`BLD-002`, `BLD-004`).

## Decision

`pluginapi.PluginPages` gains `RouteURL(ctx context.Context, pattern string) (string, error)`.
It answers `<server.external_url>/workspaces/<acting workspace>/plugins/<id>/api<pattern>`,
and `ErrPageAddressAbsent` when the unit of work carries no acting workspace.
`pluginapi.APIVersion` stays `v1`.

## Rationale

The hub owns the external address and the prefix of `API-004`, so the hub builds the
address, as it builds the address of a page. The method joins `PageURL` on the
interface that a plugin already holds, so no new getter joins `Host`. The acting
workspace comes from the unit of work, as `PageURL` reads it, so a plugin never names
a workspace. A plugin reaches the hub only through the host (`PLG-007`).

`APIVersion` stayed `v1` through each earlier change of the host interface
(`ADR-0029`). The Go loader refuses a plugin that another build of `libs/pluginapi`
built.

## Alternatives

| Alternative                                         | Why we did not select it                                                                       |
| --------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| A key `swarm.hub_url` in the configuration of pulse | The address of the hub then lives twice, and a change of one leaves the other wrong.           |
| The return on a page of the deck, through `PageURL` | The code of Swarm passes through the remote, and the route of pulse is no longer the return.   |
| A new interface `PluginRoutes` with its own getter  | A second getter on `Host` for one method. Every plugin still builds again.                     |
| A raise of `APIVersion` to `v2`                     | Every plugin changes its metadata for one method. The Go loader already refuses the old build. |

## Consequences

- Positive: a plugin names the address of any of its routes to an external service, for
  example the return of an OAuth flow or the address of a webhook.
- Negative: every plugin builds again. Each test fake of `pluginapi.PluginPages` gains
  `RouteURL`.
- Work that follows: `PULSE` build plan of `spec-swarm.md`, step 1.
