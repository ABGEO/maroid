---
id: ADR-0034
title: An API key is a second credential of a web route
type: adr
status: accepted
created: 2026-12-01
updated: 2026-12-01
decided: 2026-12-01
changes:
  [
    SEC-001,
    SEC-005,
    SEC-011,
    SEC-014,
    API-003,
    API-007,
    RES-002,
    RES-009,
    OWN-006,
    OWN-007,
    GLO-api-key
  ]
supersedes:
superseded_by:
---

# An API key is a second credential of a web route

## Context

`APIKEY` asks for a key that a user creates in the deck and gives to a script. The
script calls the routes of one workspace with it and acts as the user.

Four rules stand against it:

- `SEC-005` reads the credential of a web request from the session cookie alone, and
  reads no `Authorization` header there. `ADR-0004` removed the header on purpose:
  two sources need a precedence rule.
- `SEC-001` says that Maroid stores no credential on the user record. An API key
  needs a stored form that the hub checks on each request.
- `API-003` gives every web route one access: public, the session, a member, or an
  administrator. No row takes a key.
- `API-007` gives no `WWW-Authenticate` header to a 401 of a web route, because the
  cookie has no scheme.

A script cannot use either credential of today. The sign in at the IdP needs a
browser, and the session cookie is `HttpOnly` and dies with the session. `/mcp` takes
a bearer token of the IdP, and an MCP client gets it through the flow that
`MCPHUB-FR-001` gives, which a script does not run.

## Decision

The hub accepts an API key as a second credential, on the routes of one workspace
alone.

1. **The header.** The key travels in `Authorization` with the `Bearer` scheme.
2. **The value.** The value is `maroid_` and 43 characters of base62 that hold 256
   bits from `crypto/rand`, and 6 characters of base62 that hold a CRC32 of the rest.
   The prefix tells a key from a token of the IdP before the hub verifies either. A
   secret scanner finds it by the prefix and checks it by the checksum.
3. **The stored form.** The hub stores the SHA-256 digest of the value, and never the
   value. The secret store holds no key.
4. **The reach.** A key acts as its user, in its one workspace, with the current
   workspace role of the user there. It reaches the routes under
   `/workspaces/{workspaceId}` of its workspace. It reaches no action that adds a
   member, removes a member, changes a role, lists the user records to add, or
   removes the workspace. It carries no right of an administrator.
5. **One credential.** A web request that carries a session cookie and an
   `Authorization` header answers 400 `request-invalid`. A route that takes no key
   answers 401 `access-denied` to a request with a key.
6. **The routes of the keys.** `GET` and `POST /auth/api-keys` and
   `DELETE /auth/api-keys/{apiKeyId}` take the session cookie alone. They sit beside
   `/auth/identities`, because a key is a credential of the person. The create
   reads no `Idempotency-Key`, because the store of a repeat would keep the value.
7. **The lookup.** The hub finds a key before it knows the user. The table of the
   keys holds the policy of a user, and a second policy for a read: a row whose
   digest equals `app.api_key_digest`. `database.WithScopeTx` sets that value from
   the context, beside the acting user and the acting workspace. Only the holder of
   the value computes the digest, so the read proves the possession.

`/mcp` does not change. It verifies a token of the IdP, and a key fails that
verification.

## Rationale

The bearer scheme is the one that `Z-104` names, so `hub.yaml` meets the rule for the
key with no deviation. Every HTTP client sets the header, and the redaction of
`LOG-008` already covers it.

`ADR-0004` removed the header because the hub then read two sources for one request
and chose between them. This decision reads two sources too, and never chooses. A
request that carries both is malformed, and a route reads exactly one kind.

A key holds 256 random bits, so a thief who copies the digests from the database
cannot find one value by search. A slow digest guards a password that a person
chose. It buys nothing here and costs every request of a script tens of
milliseconds of processor time.

The hub needs the value of a key once, at its creation, and never again. A copy in
the secret store adds a call to every request and keeps a value that nothing reads.

A key that follows the current role loses an action in the first request after a
manager lowers the role, as `PERMS-NFR-001` gives for a session. A key that holds one
workspace exposes one workspace when it leaks. A key that cannot change the members
cannot give a thief an access that survives the revoke.

## Alternatives

| Alternative                                                  | Why we did not select it                                                                                                                                    |
| ------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| An `X-API-Key` header                                        | `Z-183` allows no such header, so `RES-002` gains a deviation. The log needs a second redaction rule.                                                       |
| A client of the IdP for each script, with client credentials | The token names a client, not a person, and carries no `federated_claims`. `SEC-003` resolves no user. Each key needs a client in the configuration of Dex. |
| A long-lived token that the hub signs                        | `SEC-002` says that the hub signs no token. A revoke still needs a list in the database, so the signature saves no read.                                    |
| The value in the secret store                                | The hub never reads the value back. A call to the store on every request adds a dependency and time to each request of a script.                            |
| A slow digest: bcrypt or Argon2                              | It guards a value with low entropy. A key has 256 bits. It costs processor time on every request.                                                           |
| A key for every workspace of the user                        | A leak exposes every workspace, and the workspaces that the user joins later. A request to the wrong workspace lands.                                       |
| A role on the key below the role of the user                 | The owner deferred it. An optional field adds it later, and a key of today keeps its meaning.                                                               |
| A key at `/mcp`                                              | An MCP client signs in through the IdP. A second credential there needs a second verification path for one entry point.                                     |
| The cookie wins when a request carries both                  | `ADR-0004` removed a precedence rule for this reason.                                                                                                       |

## Consequences

- Positive: a script reaches the data of one workspace with one header.
- Positive: the rules of the role, the enablement, and the permission apply to a key
  with no check of its own, because the key resolves to an acting user.
- Negative: every web route now declares which credential it takes, and the router
  carries two groups of middleware.
- Negative: a key that leaks works until its user revokes it or it expires. Maroid
  detects no leak.
- Work that follows: the text below enters the guidelines and the glossary. Each
  specification below changes as the table gives.

### The guideline text

`SEC-001` gains a paragraph after its second:

> Maroid stores the digest of each API key, and never its value. `SEC-014` gives the
> key.

`SEC-005` becomes:

> The hub reads the credential of a web request from the session cookie, or from an
> API key that `SEC-014` gives. A row of `API-003` names which ones a route takes.
>
> The session cookie holds the access token that the IdP issued for the hub. It
> holds no identity token.
>
> A web request carries one credential. A request that carries a session cookie and
> an `Authorization` header answers `request-invalid`.
>
> `/mcp` reads a bearer header that holds a token of the IdP. `API-003` names it, and
> `SEC-002` gives the verification. `/mcp` reads no cookie and no API key.
>
> **Why:** A request with one credential needs no precedence rule. The attributes
> that `SEC-008` gives hold for every cookie, and a key travels in no cookie.

`SEC-011` gains a sentence at the end of its first paragraph:

> An API key carries none of these rights, even when its user is an administrator.

`SEC-014` is new:

> A user creates an API key for one workspace that they are a member of. A request
> with the key acts as that user, in that workspace, with their current workspace
> role.
>
> The key travels in the `Authorization` header with the `Bearer` scheme. The value
> starts with `maroid_`, holds 256 random bits, and ends with a checksum.
>
> A key reaches the routes under `/workspaces/{workspaceId}` of its workspace. It
> reaches no action that adds a member, removes a member, changes a role, lists the
> user records to add, or removes the workspace. Every other route answers
> `access-denied` to a request with a key.
>
> **Why:** A script cannot sign in at the IdP. A key that one workspace bounds, and
> that cannot change the members, leaves a thief no access after the revoke.

`API-003`: the access of `/workspaces*` becomes "Authenticated, or an API key of the
workspace". The access of the two rows "Member, enabled" becomes "Member, enabled,
session or API key". The table gains two rows:

> | `GET, POST /auth/api-keys` | The API keys of the acting user | Authenticated |
> | `DELETE /auth/api-keys/{apiKeyId}` | The revoke of one API key | Authenticated |

The rule gains a sentence under the table:

> "Authenticated" names the session cookie. `SEC-014` gives which routes of
> `/workspaces*` take an API key.

`API-007`: "A 401 of a web route carries no `WWW-Authenticate` header" to the end of
the paragraph becomes:

> A 401 of a route that takes an API key carries `WWW-Authenticate` with the
> `Bearer` scheme. A 401 of a route that takes the session cookie alone carries no
> `WWW-Authenticate` header. RFC 9110 asks for one, and no scheme of that header
> describes the cookie that `SEC-005` gives. `/mcp` carries it on every 401.

`RES-002`, the row of `Z-104`: "`mcp.yaml` uses bearer and meets the rule" becomes
"`mcp.yaml` uses bearer and meets the rule, and so does the API key of `SEC-014` in
`hub.yaml`".

`RES-009`: the row of `hub.yaml` becomes:

> | `hub.yaml` | `apiKey` in the session cookie that `SEC-005` gives, and `http` bearer for the API key of `SEC-014` | `SEC-005`, `SEC-014` |

The rule gains a sentence:

> An operation that takes the session cookie and an API key declares the two schemes
> as two alternatives.

`API-007`: "A write that creates reads `Idempotency-Key`." gains a sentence:

> A write whose answer holds a secret reads no `Idempotency-Key`, because the store
> of a repeat keeps the answer.

`OWN-006`: "A table that a user scopes uses the same policy on `user_id` and
`app.user_id`." gains a sentence:

> A table of a credential adds one policy for a read, on the digest of the
> credential and `app.api_key_digest`, because a request names its credential
> before its user. `SEC-014`.

`OWN-007`: the row of `database.WithScopeTx` becomes:

> | `database.WithScopeTx` | The hub, on a table that `public` holds. It also sets `app.api_key_digest` when the context carries one. |

`GLO-api-key` is new:

> | `GLO-api-key` | API key | A secret that a user creates for one workspace. A request that carries it acts as that user, in that workspace, with their workspace role. `SEC-014`. |

### Specifications to examine

| Document                    | Why                                                                                                    |
| --------------------------- | ------------------------------------------------------------------------------------------------------ |
| `features/websess/spec.md`  | The middleware that reads the cookie gains a sibling that reads a key, and the refusal of both.        |
| `features/perms/spec.md`    | The check of a permission reads the role of the acting user. Confirm that a key reaches the same path. |
| `features/wspace/spec.md`   | A member who leaves or is removed loses the keys of the workspace (`APIKEY-FR-025`).                   |
| `features/wsremove/spec.md` | The removal of a workspace deletes its keys (`APIKEY-FR-026`).                                         |
| `features/mcphub/spec.md`   | `MCPHUB-DD-001` stays true. Confirm that a key at `/mcp` answers as an invalid token.                  |
| `features/profile/spec.md`  | The profile of the deck holds the list of the keys and the form that creates one.                      |

### Migration

One new table of the hub, scoped to a user. No migration of a row, and no migration of
a browser: the session cookie does not change.
