---
id: APIKEY
title: The API keys that a user creates to call the hub from a script
type: spec
status: approved
created: 2026-12-01
updated: 2026-12-01
approved_by: Temuri
approved_on: 2026-12-01
constrained_by: [SEC, API, RES, OWN, DAT, ERR, LOG, UI, TS, TST, GO, REP]
requirements: features/apikey/requirements.md
---

# Specification: The API keys that a user creates to call the hub from a script

[`spec-scenarios.md`](spec-scenarios.md) holds the scenarios. `SPC-001` divides
the two.

## 1. Summary

`/auth/api-keys` lists, creates, and revokes the API keys of the acting user. A core
migration adds `public.api_keys`, which holds the SHA-256 digest of each value. A new
middleware, `auth.Credential`, takes the session cookie or a key on every route under
`/workspaces/{workspaceId}`. The workspace middleware binds a key to its workspace,
and the permission check withholds the actions on the members. The profile page of the
deck gains a section "API keys". `ADR-0034` gives the rules.

## 2. Coverage

| Requirement      | Where this specification realizes it              |
| ---------------- | ------------------------------------------------- |
| `APIKEY-FR-001`  | Section 4.6, `APIKEY-SC-001`                      |
| `APIKEY-FR-002`  | Section 4.3, `APIKEY-SC-002`                      |
| `APIKEY-FR-003`  | Section 4.3, `APIKEY-SC-003`                      |
| `APIKEY-FR-004`  | `APIKEY-DD-012`, `APIKEY-SC-004`                  |
| `APIKEY-FR-005`  | `APIKEY-DD-007`, `APIKEY-DD-012`, `APIKEY-SC-005` |
| `APIKEY-FR-006`  | `APIKEY-DD-007`, `APIKEY-SC-006`                  |
| `APIKEY-FR-007`  | `APIKEY-DD-007`, `APIKEY-SC-007`                  |
| `APIKEY-FR-008`  | `APIKEY-DD-009`, `APIKEY-SC-008`                  |
| `APIKEY-FR-009`  | `APIKEY-DD-012`, `APIKEY-SC-001`                  |
| `APIKEY-FR-010`  | `APIKEY-DD-001`, `APIKEY-SC-009`                  |
| `APIKEY-FR-011`  | Section 4.3, `APIKEY-SC-010`                      |
| `APIKEY-FR-012`  | Section 4.2, `APIKEY-SC-010`                      |
| `APIKEY-FR-013`  | Section 4.3, `APIKEY-SC-011`                      |
| `APIKEY-FR-014`  | `APIKEY-DD-012`, `APIKEY-SC-012`                  |
| `APIKEY-FR-015`  | `APIKEY-DD-004`, `APIKEY-SC-013`                  |
| `APIKEY-FR-016`  | Section 4.4, `APIKEY-SC-013`                      |
| `APIKEY-FR-017`  | Section 4.4, `APIKEY-SC-014`                      |
| `APIKEY-FR-018`  | `APIKEY-DD-011`, `APIKEY-SC-015`                  |
| `APIKEY-FR-019`  | Section 4.4, `APIKEY-SC-016`                      |
| `APIKEY-FR-020`  | `APIKEY-DD-005`, `APIKEY-SC-017`                  |
| `APIKEY-FR-021`  | `APIKEY-DD-004`, `APIKEY-SC-018`, `APIKEY-SC-019` |
| `APIKEY-FR-022`  | `APIKEY-DD-006`, `APIKEY-SC-020`                  |
| `APIKEY-FR-023`  | `APIKEY-DD-005`, `APIKEY-SC-021`                  |
| `APIKEY-FR-024`  | `APIKEY-DD-011`, `APIKEY-SC-022`                  |
| `APIKEY-FR-025`  | `APIKEY-DD-010`, `APIKEY-SC-023`                  |
| `APIKEY-FR-026`  | `APIKEY-DD-010`, `APIKEY-SC-024`                  |
| `APIKEY-FR-027`  | `APIKEY-DD-008`, `APIKEY-SC-025`                  |
| `APIKEY-FR-028`  | `APIKEY-DD-013`, `APIKEY-SC-026`                  |
| `APIKEY-NFR-001` | `APIKEY-DD-004`, `APIKEY-SC-027`                  |
| `APIKEY-NFR-002` | Section 4.4, `APIKEY-SC-028`                      |
| `APIKEY-NFR-003` | `APIKEY-DD-008`, `APIKEY-SC-029`                  |
| `APIKEY-NFR-004` | Section 4.4, `APIKEY-SC-030`                      |
| `APIKEY-NFR-005` | `APIKEY-DD-001`, `APIKEY-SC-009`                  |
| `APIKEY-INV-001` | `APIKEY-DD-002`, `APIKEY-DD-009`, `APIKEY-SC-031` |
| `APIKEY-INV-002` | Section 4.2, `APIKEY-DD-010`                      |
| `APIKEY-INV-003` | `APIKEY-DD-005`, `APIKEY-DD-006`, `APIKEY-SC-014` |

## 3. Guideline compliance

| Rule      | Guideline        | How this specification obeys it                                                                                                         |
| --------- | ---------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `SEC-001` | Security         | `public.api_keys` holds the digest and never the value. `APIKEY-DD-002`.                                                                |
| `SEC-004` | Security         | The resolve reads the user record as active on every request. Section 4.4.                                                              |
| `SEC-005` | Security         | `auth.Middleware` reads the cookie alone. `auth.Credential` reads one of the two and refuses both. `APIKEY-DD-004`, `APIKEY-DD-011`.    |
| `SEC-011` | Security         | `auth.Credential` puts no administrator into the context for a key. `APIKEY-DD-005`.                                                    |
| `SEC-012` | Security         | `workspace.RequireEnabled` runs after the credential, unchanged.                                                                        |
| `SEC-013` | Security         | `workspace.Require` checks the role of a key as it checks a session. `APIKEY-DD-006` adds the withheld permissions.                     |
| `SEC-014` | Security         | The value, the reach, and the refusals. `APIKEY-DD-001`, `APIKEY-DD-004` to `APIKEY-DD-006`.                                            |
| `API-003` | HTTP API         | Three routes under `/auth/api-keys`. The routes under `/workspaces/{workspaceId}` take `auth.Credential`. Section 4.3.                  |
| `API-007` | HTTP API         | A 401 of `auth.Credential` carries `WWW-Authenticate: Bearer`. The create reads no `Idempotency-Key`. `APIKEY-DD-009`, `APIKEY-DD-011`. |
| `RES-009` | REST             | `components.yaml` declares the scheme `apiKey`. `APIKEY-DD-014`.                                                                        |
| `OWN-004` | Record ownership | `public.api_keys` is scoped to a user. The migration says why.                                                                          |
| `OWN-006` | Record ownership | The user policy, and one read policy on the digest. Section 4.2.                                                                        |
| `OWN-007` | Record ownership | `database.WithScopeTx` sets `app.api_key_digest` from the context. `APIKEY-DD-003`.                                                     |
| `OWN-008` | Record ownership | No repository method filters by `user_id`. `GetByDigest` filters by the digest, which is no scope.                                      |
| `DAT-009` | Data             | `id` is `UUID DEFAULT uuidv7()`. An insert names no `id`.                                                                               |
| `ERR-003` | Errors           | A refusal answers `access-denied`, `request-invalid`, `not-found`, or `validation-failed`. Section 4.5.                                 |
| `LOG-008` | Logging          | No record holds the value or the digest. `APIKEY-DD-013`.                                                                               |
| `UI-006`  | Web UI           | The section lives in the deck, not in a plugin.                                                                                         |
| `TS-002`  | Frontend style   | Each new component uses runes.                                                                                                          |
| `TST-001` | Testing          | Each test names its scenario.                                                                                                           |

## 4. Design

### 4.1 Components

| Path                                                                            | Change         | Holds                                                                                                                                                                             |
| ------------------------------------------------------------------------------- | -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `apps/hub/db/migrations/20261201100000_table_api_keys_create.*.sql`             | Create         | The table, the policies, the trigger. Section 4.2.                                                                                                                                |
| `apps/hub/internal/model/api_key.go`                                            | Create         | `APIKey`, `APIKeyInput`, `APIKeyGrant`, `APIKeyState`, `APIKeyNameMaxLength = 100`.                                                                                               |
| `apps/hub/internal/domain/errs/errs.go`                                         | Change         | `ErrAPIKeyNotFound`.                                                                                                                                                              |
| `apps/hub/internal/repository/api_key.go`                                       | Create         | `APIKey` with `Create`, `List`, `Delete`, `GetByDigest`, `Touch`.                                                                                                                 |
| `apps/hub/internal/apikey/value.go`                                             | Create         | `Generate() (Value, error)`, `Parse(raw string) (Value, bool)`. `Value` holds the text, the digest, and the last four characters. `APIKEY-DD-001`.                                |
| `apps/hub/internal/apikey/service.go`                                           | Create         | `Service` with `Create`, `List`, `Revoke`, and `ResolveAPIKey`, which implements `auth.APIKeyResolver`.                                                                           |
| `apps/hub/internal/database/tx.go`                                              | Change         | `ContextWithAPIKeyDigest(ctx, digest []byte) context.Context`. `WithScopeTx` sets `app.api_key_digest`. `APIKEY-DD-003`.                                                          |
| `apps/hub/internal/auth/credential.go`                                          | Create         | `Credential(logger, verifier, resolver, keys APIKeyResolver)`, `APIKeyResolver`, `ContextWithAPIKey`, `APIKeyFromContext(ctx) (model.APIKeyGrant, bool)`.                         |
| `apps/hub/internal/auth/middleware.go`                                          | Change         | `Middleware` answers a request that carries `Authorization`: 400 with a cookie, 401 without one. `APIKEY-DD-004`.                                                                 |
| `apps/hub/internal/workspace/middleware.go`                                     | Change         | A key whose workspace is not the workspace of the path answers `not-found`, before the read of the membership. `APIKEY-DD-005`.                                                   |
| `apps/hub/internal/workspace/require.go`                                        | Change         | `RequireOf` answers `access-denied` to a key on a withheld permission. `APIKEY-DD-006`.                                                                                           |
| `apps/hub/internal/authz/hub.go`                                                | Change         | `WithheldFromAPIKey`, the set of `PermissionMembersWrite`, `PermissionMembershipLeave`, `PermissionWorkspaceRemove`.                                                              |
| `apps/hub/internal/handler/api_key.go`                                          | Create         | `APIKey` handler: `List`, `Create`, `Revoke` under `/auth/api-keys`, behind `auth.Middleware`.                                                                                    |
| `apps/hub/internal/handler/workspace.go`                                        | Change         | `GET` and `POST /workspaces` keep `auth.Middleware`. The routes under `/{workspaceId}` take `auth.Credential`. `Get` drops the withheld permissions from `permissions` for a key. |
| `apps/hub/internal/handler/{plugin,plugin_wrapper,file,widget,notification}.go` | Change         | The routes under `/workspaces/{workspaceId}` take `auth.Credential` in place of `auth.Middleware`.                                                                                |
| `apps/hub/internal/depresolver/server.go`                                       | Change         | Builds `apikey.Service` and `handler.APIKey`, and passes the service to each handler that mounts `auth.Credential`.                                                               |
| `specs/api/components.yaml`                                                     | Change         | The security scheme `apiKey`. `APIKEY-DD-014`.                                                                                                                                    |
| `apps/deck/src/lib/api/api-keys.ts`, `types.ts`, `index.ts`                     | Create, change | `apiKeys.list`, `apiKeys.create`, `apiKeys.revoke`. The types `ApiKey` and `CreatedApiKey`.                                                                                       |
| `apps/deck/src/lib/components/profile/ApiKeys.svelte`                           | Create         | The list, the revoke, and the panel of a new value.                                                                                                                               |
| `apps/deck/src/lib/components/profile/ApiKeyForm.svelte`                        | Create         | The form that creates a key. `APIKEY-DD-012`.                                                                                                                                     |
| `apps/deck/src/routes/(dashboard)/profile/+page.svelte`                         | Change         | The section "API keys" after "Connected accounts".                                                                                                                                |

### 4.2 Data model

| Table      | Schema   | Scope | Migration                                     | Realizes                                                             |
| ---------- | -------- | ----- | --------------------------------------------- | -------------------------------------------------------------------- |
| `api_keys` | `public` | user  | `20261201100000_table_api_keys_create.up.sql` | `APIKEY-FR-001`, `APIKEY-FR-012`, `APIKEY-INV-001`, `APIKEY-INV-002` |

```sql
-- A user scopes the table: a key belongs to one person, who alone lists and revokes
-- it. OWN-004.
CREATE TABLE public.api_keys
(
    id           UUID        NOT NULL PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID        NOT NULL
        DEFAULT NULLIF(current_setting('app.user_id', true), '')::uuid,
    workspace_id UUID        NOT NULL,
    name         TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    digest       BYTEA       NOT NULL CHECK (octet_length(digest) = 32),
    last_four    TEXT        NOT NULL CHECK (char_length(last_four) = 4),
    expires_on   DATE,
    expires_at   TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT api_keys_digest_key UNIQUE (digest),
    CONSTRAINT api_keys_expiry_check CHECK ((expires_on IS NULL) = (expires_at IS NULL)),
    CONSTRAINT api_keys_member_fkey FOREIGN KEY (workspace_id, user_id)
        REFERENCES public.workspace_members (workspace_id, user_id) ON DELETE CASCADE
);

CREATE INDEX api_keys_user_idx ON public.api_keys (user_id, id);

ALTER TABLE public.api_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.api_keys FORCE ROW LEVEL SECURITY;

CREATE POLICY api_keys_user_isolation ON public.api_keys
    USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

CREATE POLICY api_keys_holder_read ON public.api_keys
    FOR SELECT
    USING (digest = decode(NULLIF(current_setting('app.api_key_digest', true), ''), 'hex'));
```

The trigger `set_updated_at` runs before each update, as on every table of the hub.
`api_keys_member_fkey` makes `APIKEY-INV-002` hold: the pair names one membership,
and no route changes either column. The repository computes the state in the select:
`expired` when `expires_at <= now()`, else `active`.

### 4.3 Declarations

**HTTP routes.** `api.yaml` holds the bodies and the status codes.

| Method   | Path                           | Access                       | Permission | Realizes                                                               |
| -------- | ------------------------------ | ---------------------------- | ---------- | ---------------------------------------------------------------------- |
| `GET`    | `/auth/api-keys`               | Authenticated                | none       | `APIKEY-FR-011`, `APIKEY-FR-012`                                       |
| `POST`   | `/auth/api-keys`               | Authenticated                | none       | `APIKEY-FR-001` to `APIKEY-FR-003`, `APIKEY-FR-005` to `APIKEY-FR-010` |
| `DELETE` | `/auth/api-keys/{apiKeyId}`    | Authenticated                | none       | `APIKEY-FR-013`                                                        |
| Each     | `/workspaces/{workspaceId}/**` | Authenticated, or an API key | Unchanged  | `APIKEY-FR-015` to `APIKEY-FR-022`                                     |

The create validates in this order: `name` holds 1 to 100 characters, `workspace_id`
is a UUID, `expires_on` is null or a date after the current date in the zone of the
acting user. Each failure names its field in `validation-failed`. A workspace that the
acting user is not a member of then answers `not-found`. `List` answers a page of
`RES-005` in the order of `id`.

### 4.4 Flow

```mermaid
sequenceDiagram
    participant S as Script
    participant C as auth.Credential
    participant K as apikey.Service
    participant D as PostgreSQL
    participant W as workspace.Middleware
    participant R as workspace.Require
    S->>C: GET /workspaces/{w}/plugins/{p}/api/... with Bearer maroid_...
    C->>C: Refuse a cookie beside the header. apikey.Parse checks the length and the checksum.
    C->>K: ResolveAPIKey(value)
    K->>D: WithScopeTx(app.api_key_digest): GetByDigest, unexpired
    K->>D: GetActiveByID(user_id) in the same transaction
    K->>D: Touch(id) under app.user_id, when the last use is older than 1 minute
    K-->>C: APIKeyGrant and the user record
    C->>W: Acting user, no administrator, the grant, the log attribute
    W->>W: The workspace of the path equals the workspace of the grant
    W->>D: The role of the member, read on each request
    W->>R: The role
    R->>R: Refuse a withheld permission, then check the role
```

The resolve runs one transaction with two reads on unique indexes. No cache holds a
grant, so a revoke and an expiry take effect at the next request. `GetByDigest` selects
only a row with `expires_at IS NULL OR expires_at > now()`, so an expired key and an
unknown key take one path. A user record that is blocked fails `GetActiveByID`.

### 4.5 Errors

| Condition                                                              | Behavior                                | Message                                       |
| ---------------------------------------------------------------------- | --------------------------------------- | --------------------------------------------- |
| A cookie and an `Authorization` header on one request                  | 400 `request-invalid`                   | One credential per request.                   |
| A malformed value, a bad checksum, an unknown, revoked, or expired key | 401 `access-denied`, `WWW-Authenticate` | The standard title.                           |
| A key whose user record is blocked                                     | 401 `access-denied`, `WWW-Authenticate` | The standard title.                           |
| A key on a route that takes the cookie alone                           | 401 `access-denied`, no header          | The standard title.                           |
| A key on a withheld permission                                         | 401 `access-denied`, `WWW-Authenticate` | The standard title.                           |
| A key on the path of another workspace                                 | 404 `not-found`                         | The standard title.                           |
| A create with a bad field                                              | 422 `validation-failed`                 | The field and the reason.                     |
| A create for a workspace of no membership                              | 404 `not-found`                         | The standard title.                           |
| A revoke of a key that the acting user does not hold                   | 404 `not-found`                         | The standard title.                           |
| The write of the last use fails                                        | The request continues. Log at warn.     | `recording the last use of an api key failed` |

### 4.6 The deck

The profile page gains `<Section title="API keys">` after "Connected accounts".
`ApiKeys.svelte` loads the list through `createPager` of `@maroid/ui` and shows a
row for each key: the name, the name of the workspace from `workspaceById`, the
creation date, "Expires on <date>" or "No expiry", "Last used <relative time>" or
"Never used", a badge "Expired" for the state `expired`, and `…` followed by the last
four characters. A button "Create API key" opens `ApiKeyForm.svelte`.

After a create, a panel above the list shows the value in `CopyField`, with the text
"Copy this key now. Maroid shows it once." The panel closes on "Done", and no state
of the page keeps the value after that.

## 5. Design decisions

### `APIKEY-DD-001`

**Realizes:** `APIKEY-FR-010`, `APIKEY-NFR-005`
**Decision:** A value is `maroid_`, then 43 characters of base62 from `crypto/rand`
by rejection sampling, then 6 characters of base62 that hold the CRC32 (IEEE) of the
43, padded with `0`. `Parse` refuses a value that is not 56 characters, does not start
with the prefix, or fails the checksum. The last four characters come from the
checksum.
**Rationale:** 43 characters of base62 hold 256.03 bits. Rejection sampling keeps
each character uniform. The checksum refuses a typing error with no database read,
and a scanner checks a candidate offline. The last four characters of the checksum
tell nothing about the random part.
**Alternatives:** Hexadecimal: 64 characters for the same bits. Base64: `+` and `/`
need an escape in a shell and a URL. No checksum: a scanner reports every string that
starts with the prefix.

### `APIKEY-DD-002`

**Realizes:** `APIKEY-INV-001`
**Decision:** The hub stores the SHA-256 digest of the whole value as 32 bytes, with a
unique constraint. The value exists in memory during the create and the resolve, and
nowhere else.
**Rationale:** `ADR-0034`. A value of 256 bits gives a search no start, so a slow
digest adds processor time and no protection.
**Alternatives:** bcrypt or Argon2, which cost 50 to 100 milliseconds of processor
time for each request of a script. An HMAC with a key in the secret store: it adds a
dependency to each request for a guard that 256 bits already give.

### `APIKEY-DD-003`

**Realizes:** `APIKEY-FR-016`, `APIKEY-NFR-004`
**Decision:** `database.ContextWithAPIKeyDigest` puts the hexadecimal digest into the
context. `WithScopeTx` sets `app.api_key_digest` beside `app.user_id` and
`app.workspace_id` in its one `set_config` statement, as the empty string when the
context carries none. The policy `api_keys_holder_read` admits a select of the row
with that digest. `ResolveAPIKey` puts the digest into a context of its own, which the
request never receives, so no later transaction of the request sets it.
**Rationale:** The owner chose a context value over an argument, so no caller of
`WithScopeTx` changes. Forced row security stays on, and the holder of the value is
the one party that computes the digest. `PluginDB.WithTx` sets nothing new, so no
plugin reaches the table.
**Alternatives:** A function with `SECURITY DEFINER` under a role with `BYPASSRLS`:
a new role in every deployment. A shared table of the digests: two tables to keep in
step, and a row that belongs to a person in a table that `OWN-004` keeps for rows of
nobody.

### `APIKEY-DD-004`

**Realizes:** `APIKEY-FR-015`, `APIKEY-FR-021`, `APIKEY-NFR-001`
**Decision:** `auth.Middleware` stays the middleware of every route that takes the
cookie alone, and refuses a request with an `Authorization` header. `auth.Credential`
is a second middleware that takes the cookie or a key. Only the routes under
`/workspaces/{workspaceId}` mount it. `Credential` reads the header as `Bearer
<value>`, and a value without the prefix answers `access-denied`. No cache holds a
grant.
**Rationale:** A route refuses a key unless its handler names `Credential`, so a new
route of the hub is closed by default. A test walks the router with `chi.Walk` and
fails when a route outside the prefix reaches `Credential`.
**Alternatives:** One middleware with a list of the paths that take a key: a path that
the list forgets opens with no failure. A middleware on the whole router: `API-002`
fixes the chain, and the public routes would read a credential.

### `APIKEY-DD-005`

**Realizes:** `APIKEY-FR-020`, `APIKEY-FR-023`, `APIKEY-INV-003`
**Decision:** `workspace.Middleware` compares the workspace of the path with the
workspace of the grant before it reads the membership, and answers `not-found` when
they differ. `Credential` puts `ContextWithAdministrator(ctx, false)` for a key, so
`AdmitAdministrator` admits nobody who is not a member.
**Rationale:** Every route under the prefix already runs `workspace.Middleware`, so one
comparison covers the hub and every plugin. `not-found` tells the key nothing about
the other workspace, as `ERR-003` gives for a workspace of no membership.
**Alternatives:** A check in each handler: a handler that forgets it opens another
workspace.

### `APIKEY-DD-006`

**Realizes:** `APIKEY-FR-022`, `APIKEY-INV-003`
**Decision:** `workspace.RequireOf` answers `access-denied` when the context carries a
grant and the permission is in `authz.WithheldFromAPIKey`: `members.write`,
`membership.leave`, and `workspace.remove`. `members.write` also guards
`GET /member-candidates`. `handler.Workspace.Get` drops the same three from
`permissions` for a key, so a client reads what the key reaches.
**Rationale:** The three permissions guard every action of `APIKEY-FR-022`, so the
check names permissions and no route. `access-denied` matches the answer of a route
that takes no key. `permission-denied` names a role that the member already holds.
**Alternatives:** A route list in `Credential`: it misses a route that a later
feature adds under one of these permissions.

### `APIKEY-DD-007`

**Realizes:** `APIKEY-FR-005`, `APIKEY-FR-006`, `APIKEY-FR-007`
**Decision:** The create takes `expires_on`, a date or null. The deck turns a preset
of N days into the date N days after today in the zone of the person. The hub sets
`expires_at` to the start of the day after `expires_on` in the zone of
`pluginapi.ActingTimeZone`, which is UTC for a person who set none. The list answers
`expires_on` for the display.
**Rationale:** One rule serves a preset and a picked date. The moment is fixed at the
create, so a later change of the zone does not move it, and the date that the person
read stays the date that the list shows.
**Alternatives:** A preset as a count of hours from the create: the key would stop in
the middle of the day it names.

### `APIKEY-DD-008`

**Realizes:** `APIKEY-FR-027`, `APIKEY-NFR-003`
**Decision:** `ResolveAPIKey` reads `last_used_at` with the key. When it is null or
older than 1 minute, a second `WithScopeTx` under the acting user runs
`UPDATE ... SET last_used_at = now() WHERE id = $1 AND (last_used_at IS NULL OR
last_used_at < now() - interval '1 minute')`. A failure logs at warn and the request
continues.
**Rationale:** A script at 10 requests a second causes one write a minute. The
condition in the update keeps two parallel requests to one write. The last use is a
hint for the person, and its failure must not refuse a valid key.
**Alternatives:** A write on every request: 600 writes a minute for that script. A
buffer in memory that flushes later: a crash loses it, and two replicas disagree.

### `APIKEY-DD-009`

**Realizes:** `APIKEY-FR-008`, `APIKEY-INV-001`
**Decision:** `POST /auth/api-keys` mounts no `idempotency.Middleware`, and answers
`value` in the 201 body alone. `GET /auth/api-keys` answers no `value`.
**Rationale:** The idempotency store keeps the body of the first answer for a repeat,
which would put the value in the database. `API-007` now names this exception. A
repeat creates a second key that the person sees and revokes.
**Alternatives:** Store the answer with the value removed: a repeat then answers a key
with no value, which the person cannot use.

### `APIKEY-DD-010`

**Realizes:** `APIKEY-FR-025`, `APIKEY-FR-026`, `APIKEY-INV-002`
**Decision:** `api_keys_member_fkey` references the membership with
`ON DELETE CASCADE`. A leave, a removal of a member, and the removal of a workspace,
which deletes its memberships, each delete the keys.
**Rationale:** The database deletes the keys in the transaction that deletes the
membership, so no code path forgets them. A cascade runs as the owner of the table, so
the policy hides no row from it, as `WSREMOVE` already relies on.
**Alternatives:** A delete in the workspace service: each later path that removes a
member must repeat it.

### `APIKEY-DD-011`

**Realizes:** `APIKEY-FR-018`, `APIKEY-FR-024`
**Decision:** `Credential` answers 400 `request-invalid` to a request with the cookie
and the header. Every refusal of a key answers the same 401 `access-denied` with
`WWW-Authenticate: Bearer realm="maroid", error="invalid_token"`. A request with no
credential at a route of `Credential` gets `WWW-Authenticate: Bearer realm="maroid"`.
**Rationale:** `SEC-005` and `API-007`. One answer for each failure of a key tells a
caller nothing about a key that existed.
**Alternatives:** `error_description` with the reason: it tells a thief which key
existed.

### `APIKEY-DD-012`

**Realizes:** `APIKEY-FR-004`, `APIKEY-FR-005`, `APIKEY-FR-009`, `APIKEY-FR-014`
**Decision:** `ApiKeyForm.svelte` holds a name field, a workspace select that starts
on `landingWorkspace(workspaceState.workspaces)`, the line "This key acts with your
role in <workspace>: <role>" from the role of that workspace, and an expiry select with 7,
30, 60, 90 days, "Custom date", and "No expiry", which starts on 30 days. "Custom date"
shows a date input whose minimum is tomorrow in `timeZone()`. The revoke asks through
`ConfirmDialog`: "Revoke <name>?", with the label "Revoke".
**Rationale:** The workspace that the person opened last is the one they most likely
script. The role line answers what the key can do before it exists.
**Alternatives:** A workspace page for the keys: the owner chose the profile.

### `APIKEY-DD-013`

**Realizes:** `APIKEY-FR-028`
**Decision:** `Credential` calls `httplog.SetAttrs(ctx, slog.String("api_key_id", id))`
for a key that resolves. A refusal logs at info with the reason and no value, and the
identifier when the row exists.
**Rationale:** The access record of `LOG-010` then names the key of each request.
`LOG-008` keeps the value and the digest out.
**Alternatives:** A table of the uses: a write per request, which `APIKEY-NFR-003`
avoids.

### `APIKEY-DD-014`

**Realizes:** `APIKEY-FR-015`
**Decision:** `components.yaml` declares the scheme `apiKey`: `type: http`,
`scheme: bearer`, with a description that names the routes of `SEC-014`. The fragment
of this feature declares `/auth/api-keys` under `sessionCookie` alone. The fragments
of the routes under `/workspaces/{workspaceId}` gain the alternative when the merge of
`RES-008` exists.
**Rationale:** `RES-008` has no build yet, so an edit to every fragment of both
repositories now changes no artifact.
**Alternatives:** Edit each fragment now: more than 20 files, in two repositories, with
no reader.

## 6. Scenarios

[`spec-scenarios.md`](spec-scenarios.md) holds `APIKEY-SC-001` to `APIKEY-SC-031`.

## 7. Build plan

| #   | Step                                                                                             | Realizes                                                                                                                | Done |
| --- | ------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------- | ---- |
| 1   | Migration, model, `ErrAPIKeyNotFound`, repository, and the context value of `WithScopeTx`        | `APIKEY-FR-012`, `APIKEY-FR-025`, `APIKEY-FR-026`, `APIKEY-INV-001`, `APIKEY-INV-002`                                   | [x]  |
| 2   | `apikey.Generate`, `Parse`, and the service with create, list, revoke, and resolve               | `APIKEY-FR-002`, `APIKEY-FR-003`, `APIKEY-FR-006` to `APIKEY-FR-008`, `APIKEY-FR-010`, `APIKEY-FR-013`, `APIKEY-FR-027` | [x]  |
| 3   | `handler.APIKey`, the wiring, and `api.yaml`                                                     | `APIKEY-FR-011`, `APIKEY-FR-013`                                                                                        | [x]  |
| 4   | `auth.Credential`, the change of `auth.Middleware`, the log attribute                            | `APIKEY-FR-015`, `APIKEY-FR-016`, `APIKEY-FR-018`, `APIKEY-FR-019`, `APIKEY-FR-024`, `APIKEY-FR-028`                    | [x]  |
| 5   | The workspace binding, the withheld permissions, and `Credential` on each route under the prefix | `APIKEY-FR-017`, `APIKEY-FR-020` to `APIKEY-FR-023`                                                                     | [x]  |
| 6   | The deck: the client, the section, the form, the panel, the revoke                               | `APIKEY-FR-001`, `APIKEY-FR-004`, `APIKEY-FR-005`, `APIKEY-FR-009`, `APIKEY-FR-014`                                     | [x]  |
| 7   | The measured scenarios and the manual check in the browser                                       | `APIKEY-NFR-001` to `APIKEY-NFR-004`                                                                                    | [x]  |

## 8. Out of scope for this specification

- The alternative `apiKey` on each fragment under `/workspaces/{workspaceId}`. It
  returns with the merge of `RES-008`. `APIKEY-DD-014`.

## Retired identifiers

This file has no retired identifier.
