---
id: API
title: The HTTP API
type: guideline
status: active
created: 2026-09-11
updated: 2026-12-19
scope: [apps/hub/internal/server/, apps/hub/internal/handler/, apps/hub/internal/middleware/]
related: [ARC, ERR, PLG, RES, SEC, UI]
---

# The HTTP API

## API-001

The hub serves APIs that `RES-007` names, on one router. The router is chi.

## API-002

The router applies this middleware, in this order:
the flow identifier, the cache period, the external address, the real address,
the access log, the recoverer, `StripSlashes`, the JSON content type, CORS when
`cors.enabled` is true, and `If-Match`.

The flow identifier comes first, so every later middleware and every log record
reaches it. `ERR-006` gives the value, the generator, and the header.

The cache period and the external address come before every handler. A handler
overrides the period, and a page builds its links from the address and never from
`Host`. `RES-005`. The chain reads `If-Match` once, so no route parses it. It
comes after CORS, so a browser reads the problem that a malformed value answers.

The real address and the recoverer are of the hub, not of chi. `SEC-009` gives the
reason for the first, and `ERR-001` for the second. The access log is
`go-chi/httplog`, and `LOG-010` gives what it writes.

## API-007

A 405 names the methods that the route holds, in the `Allow` header, because
RFC 9110 asks every 405 for one. Chi builds that header in its own responder and
drops it as soon as a router sets one of its own, so the router of the hub builds
it again.

A 401 of a route that takes an API key carries `WWW-Authenticate` with the
`Bearer` scheme. A 401 of a route that takes the session cookie alone carries no
`WWW-Authenticate` header. RFC 9110 asks for one, and no scheme of that header
describes the cookie that `SEC-005` gives. `/mcp` carries it on every 401.

A route inside its sunset window carries `Deprecation` and `Sunset`. `RES-011`
gives the window.

Every answer carries `X-Flow-ID`, which `ERR-006` gives, and `Cache-Control`. The
value is `no-cache, no-store, must-revalidate, max-age=0` unless the route names
another, as `Z-227` asks. An asset of a plugin under `assets/` names
`public, max-age=31536000, immutable`, because its name carries its content hash.
Every other asset of a plugin keeps its name across builds, the Module Federation
manifest and entry among them, and names `public, no-cache`, so a reader
revalidates it with its entity tag.

A route that answers a record that a client writes carries `ETag`, and a write to
that record reads `If-Match`. A record that moved since the read answers 412,
`precondition-failed`. A write with no `If-Match` lands, because `Z-182` does not
make the header mandatory.

A write that creates reads `Idempotency-Key`. A repeat under one key answers the
first result, and a repeat with another body answers `request-invalid`. `Z-230`.
A write whose answer holds a secret reads no `Idempotency-Key`, because the store
of a repeat keeps the answer.

**Why:** A client reads `Allow` to learn what the route takes. A header that names
a scheme nobody implements teaches a client nothing.

## API-003

`Z-<number>` names a rule of the standard that `RES-001` binds.

The hub fixes these routes:

| Method and path                                    | Serves                                           | Access                                        |
| -------------------------------------------------- | ------------------------------------------------ | --------------------------------------------- |
| `POST /auth/sessions`                              | The start of a sign in                           | Public                                        |
| `GET /auth/sessions/self`                          | The acting user of the session                   | Authenticated                                 |
| `DELETE /auth/sessions/self`                       | The end of a session                             | Public                                        |
| `GET /auth/callback`                               | The finish of a flow                             | Public                                        |
| `POST /auth/invitation-redemptions`                | The redemption of an invitation                  | Public                                        |
| `POST /auth/identities`                            | The start of an attach                           | Authenticated                                 |
| `GET, POST /auth/api-keys`                         | The API keys of the acting user                  | Authenticated                                 |
| `DELETE /auth/api-keys/{apiKeyId}`                 | The revoke of one API key                        | Authenticated                                 |
| `GET /auth/identities`                             | The external accounts of the acting user         | Authenticated                                 |
| `DELETE /auth/identities/{provider}`               | The removal of one external account              | Authenticated                                 |
| `/plugins`                                         | The list of loaded plugins                       | Authenticated                                 |
| `GET /instance`                                    | The instance status of the hub process           | Authenticated                                 |
| `/workspaces*`                                     | The workspaces, the members, and the enablements | Authenticated, or an API key of the workspace |
| `/workspaces/{workspaceId}/plugins/{id}/api/*`     | The routes of a plugin                           | Member, enabled, session or API key           |
| `/workspaces/{workspaceId}/plugins/{id}/settings*` | The settings of a plugin                         | Member, enabled, session or API key           |
| `GET, PATCH /users/self`                           | The user record of the acting user               | Authenticated                                 |
| `/users*`                                          | The user records and the plugin allowlists       | Administrator                                 |
| `/providers*`                                      | The providers of the instance                    | Administrator                                 |
| `/plugins/{id}/ui/*`                               | The assets of a plugin                           | Public. See `SEC-006`.                        |
| `/telegram/webhook`                                | The Telegram updates                             | Secret token, allowlist                       |
| `/.well-known/oauth-protected-resource*`           | The discovery of the IdP for an MCP client       | Public                                        |
| `/mcp`                                             | The Model Context Protocol tools                 | Bearer, MCP audience                          |
| `GET /livez`                                       | The liveness of the process                      | Public                                        |
| `GET /readyz`                                      | The readiness of the process                     | Public                                        |

"Authenticated" names the session cookie. `SEC-014` gives which routes of
`/workspaces*` take an API key.

A path holds no verb, as `Z-141` asks. `RES-002` holds the method, the status,
and the name that `GET /auth/callback` deviates on, and `RES-004` the one address
that a standard derives.

The three routes that start a flow at the IdP answer 202 with the address to
visit, and the deck navigates there. A `GET` cannot serve them, because each one
mints a binding and writes a cookie, which `Z-149` forbids a `GET` to do.

`GET /auth/callback` finishes a sign in, an attach, and a redemption. One client
of the IdP holds one redirect address, so one route finishes all three.

`self` is the pseudo-identifier that `Z-143` names for a resource whose
identifier comes from the session cookie.

`/users/self` is the one route under `/users*` that a user who is no
administrator reaches. It reads and changes the names of the acting user alone.

`DELETE /auth/sessions/self` is public. A sign out behind an access check
answers 401 for a dead cookie. A second sign out must answer as the first one did.

## API-004

A plugin declares a route as `pluginapi.Route` with a method, a pattern, and a handler.
The hub mounts every route of a plugin under `/workspaces/{workspaceId}/plugins/{id}/api`.
A plugin does not choose its own prefix.

**Why:** The prefix comes from the plugin identifier, so two plugins cannot collide.

## API-005

A handler implements `handler.Handler` and registers itself on a `chi.Router`.
A handler function returns an error. `handler.Wrap` logs the error.

## API-006

A response body is JSON. A success response obeys `RES-001`, and an error
response obeys `ERR-001`.

## Retired identifiers

This file has no retired identifier.
