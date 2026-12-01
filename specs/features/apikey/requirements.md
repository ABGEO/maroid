---
id: APIKEY
title: The API keys that a user creates to call the hub from a script
type: requirements
status: approved
created: 2026-12-01
updated: 2026-12-01
approved_by: Temuri
approved_on: 2026-12-01
constrained_by: [SEC, API, OWN, ERR, LOG, RES]
---

# Requirements: The API keys that a user creates to call the hub from a script

## 1. Problem

A person wants a script, a phone shortcut, or a home automation to read or change
the records of a workspace. The hub accepts two credentials today: the session
cookie of the deck and the token that an MCP client gets from the IdP. A script
cannot sign in through the IdP, and the session cookie is hidden from a script by
design. The person copies the cookie out of the browser by hand, and the copy dies
when the session ends.

## 2. Users

- A user: creates an API key in their profile, gives it to one script, and revokes
  it when the script stops or the key leaks.
- A script: calls the routes of one workspace with the key, and acts as the user
  who created it.

## 3. Out of scope

- An access level on an API key below the workspace role of its user.
- An API key that acts in more than one workspace.
- An API key at `/mcp`. An MCP client keeps the sign in of `MCPHUB`.
- A change to the name, the workspace, or the expiry of an API key after it exists.
- A display of an API key after the answer that creates it.
- A notice before an API key expires.
- An administrator who reads or revokes the API keys of another user.
- A limit on the count of the API keys of a user.
- A rate limit on the requests of an API key.
- A history of revoked API keys.

## 4. Definitions

| Term    | Meaning                                                                                                             |
| ------- | ------------------------------------------------------------------------------------------------------------------- |
| API key | A secret that a user creates. A request that carries it acts as that user, in one workspace, with their role there. |

## 5. Functional requirements

### `APIKEY-FR-001`

A user must create an API key from the deck.

### `APIKEY-FR-002`

A user must give each API key a name of 1 to 100 characters.

**Why:** The person tells two keys apart, and knows which script to fix when one
dies.

**Examples:**

- Normal case: the name is "Home Assistant".
- Limit case: two API keys carry one name. Maroid accepts both.
- Unwanted case: the name is empty. Maroid refuses the key and names the field.

### `APIKEY-FR-003`

A user must name one workspace that they are a member of when they create an API key.

**Examples:**

- Normal case: a user with two workspaces picks "Home". The key acts in "Home" alone.
- Unwanted case: the request names a workspace that the user is not a member of.
  Maroid answers `not-found` and creates no key.

### `APIKEY-FR-004`

The form that creates an API key must show the workspace role of the user in the
workspace that they pick.

**Why:** The key carries no role of its own. The person sees what the key can do
before they create it.

### `APIKEY-FR-005`

A user must give an API key one expiry: 7 days, 30 days, 60 days, 90 days, a date
that they pick, or no expiry. The form must start on 30 days.

**Why:** A key that never expires is a choice the person makes, not a result of a
form they did not change.

### `APIKEY-FR-006`

Maroid must refuse an expiry date that is not after the current date in the time zone
of the user.

**Examples:**

- Normal case: today is 2026-12-01 and the user picks 2027-03-01. Maroid accepts it.
- Unwanted case: the user picks 2026-12-01. Maroid refuses it.

### `APIKEY-FR-007`

An API key with an expiry must work until the end of its expiry date, in the time
zone of the user at the creation of the key.

**Why:** "Expires on 1 March" means the person can use it on 1 March. A later
change of the time zone does not move a moment that the person already read.

**Examples:**

- Normal case: a user in `Asia/Tbilisi` creates a key on 2026-12-01 with 7 days. The
  key works until 2026-12-08 23:59:59 in `Asia/Tbilisi`.
- Limit case: the same user changes their time zone to `Europe/Lisbon` on 2026-12-05.
  The key still stops at 2026-12-08 23:59:59 in `Asia/Tbilisi`.

### `APIKEY-FR-008`

Maroid must show the value of an API key once, in the answer that creates it.

**Why:** Maroid keeps no copy that gives the value back, as `APIKEY-INV-001` gives.

### `APIKEY-FR-009`

The deck must let the user copy the value of a new API key with one click.

### `APIKEY-FR-010`

The value of every API key must start with one fixed prefix that names Maroid.

**Why:** A secret scanner finds a leaked key in a repository. The hub tells an API
key from an IdP token before it verifies either.

### `APIKEY-FR-011`

A user must read the list of their own API keys. Each item names the key, its
workspace, its creation date, its expiry date or no expiry, its last use, its state,
and the last four characters of its value.

**Why:** The last four characters match a key in the list to a key in the
configuration of a script.

### `APIKEY-FR-012`

The state of an API key must be active or expired.

### `APIKEY-FR-013`

A user must revoke one of their own API keys at any time. Maroid then removes it from
the list.

**Examples:**

- Normal case: a user revokes an active key. The next request with it fails.
- Limit case: a user revokes an expired key. The key leaves the list.
- Unwanted case: a user revokes a key of another user. Maroid answers `not-found`.

### `APIKEY-FR-014`

The deck must ask the user to confirm a revoke, and name the key in the question.

### `APIKEY-FR-015`

Maroid must read an API key from the `Authorization` header with the `Bearer` scheme.

**Why:** `Z-104` names the bearer scheme. Every HTTP client sets the header, and the
redaction of a log already covers it.

### `APIKEY-FR-016`

Maroid must give a request that carries an active API key the user of the key as the
acting user, and the workspace of the key as the acting workspace.

### `APIKEY-FR-017`

A request with an API key must act with the current workspace role of its user in the
workspace of the key.

**Examples:**

- Normal case: an editor creates a key. A script changes a plant with it.
- Limit case: a manager lowers the editor to viewer. The next change of a plant with
  the key answers `permission-denied`. A read still works.

### `APIKEY-FR-018`

Maroid must answer `access-denied` to a request whose API key is unknown, revoked, or
expired. The answer must not say which of the three applies.

**Why:** An answer that tells a revoked key from an unknown one confirms to a thief
that a key existed.

### `APIKEY-FR-019`

Maroid must answer `access-denied` to a request with an API key whose user record is
blocked.

### `APIKEY-FR-020`

Maroid must answer `not-found` to a request with an API key that names another
workspace than the workspace of the key.

**Examples:**

- Normal case: the key of "Home" reads a plant of "Home".
- Unwanted case: the key of "Home" reads a plant of "Office", where its user is also
  a member. Maroid answers `not-found`.

### `APIKEY-FR-021`

Maroid must accept an API key only on a route under the address of the workspace of
the key. Every other route must refuse it.

**Why:** A leaked key must not create a new key, change the profile, attach an
external account, or end a session. Each of those keeps the access of a thief after
the revoke.

**Examples:**

- Normal case: the key reads the settings of a plugin of its workspace.
- Unwanted case: the key creates a new API key. Maroid refuses it.
- Unwanted case: the key calls `/mcp`. Maroid refuses it.

### `APIKEY-FR-022`

Maroid must refuse an API key on an action that adds a member, removes a member,
changes a workspace role, lists the user records to add, or removes the workspace.
The role of its user does not change this.

**Why:** A leaked key of a manager could make another person a manager. That access
stays after the revoke. A removed workspace does not come back.

**Examples:**

- Normal case: the key of a manager reads the members of its workspace and their roles.
- Unwanted case: the key of a manager adds a member. Maroid refuses it.
- Unwanted case: the key of a viewer leaves the workspace. Maroid refuses it.

### `APIKEY-FR-023`

An API key must carry no right of an administrator, even when its user is one.

**Examples:**

- Normal case: an administrator who is a viewer of "Home" creates a key for "Home".
  The key reads "Home" and changes nothing.
- Unwanted case: the key lists the user records of the instance. Maroid refuses it.

### `APIKEY-FR-024`

Maroid must refuse a request that carries an API key and a session cookie together.

**Why:** One request has one credential, and no precedence rule decides between two.
`ADR-0004` removed the same rule for the same reason.

### `APIKEY-FR-025`

Maroid must delete the API keys of a user for a workspace when the user leaves it or
a manager removes the user from it.

**Why:** A forgotten key must not wake up when a manager adds the person back.

### `APIKEY-FR-026`

Maroid must delete every API key of a workspace when the workspace is removed.

### `APIKEY-FR-027`

Maroid must record the time of the last request that an API key authenticated. The
list must show "never used" for a key with no request.

### `APIKEY-FR-028`

The log record of a request with an API key must name the identifier of the key.

**Why:** The person who reads the log finds which script made a change. `LOG-008`
keeps the value out.

## 6. Non-functional requirements

### `APIKEY-NFR-001`

A revoked API key must fail on the first request after Maroid answers the revoke.
Measure at the response to that request.

### `APIKEY-NFR-002`

An expired API key must fail on the first request after the end of its expiry date.
Measure at the response to that request.

### `APIKEY-NFR-003`

The last use that the list shows must be no more than 1 minute older than the last
request that the key authenticated. Maroid must record the last use of one key no
more than once in 1 minute.

**Why:** A script that sends ten requests a second must not cause ten writes a
second.

### `APIKEY-NFR-004`

The check of an API key must add no more than 5 milliseconds to a request at the 95th
percentile. Measure from the read of the header to the resolved acting user.

### `APIKEY-NFR-005`

The value of an API key must hold at least 256 bits from a cryptographic random
source.

**Why:** A key that nobody can guess needs no lockout after failed attempts.

## 7. Invariants

### `APIKEY-INV-001`

Maroid holds no copy of the value of an API key from which a person or a process can
read the value back.

**Why:** A copy of the database then gives no thief a working key.

### `APIKEY-INV-002`

An API key belongs to one user and acts in one workspace for its whole life.

### `APIKEY-INV-003`

An API key never reaches an action that the workspace role of its user does not hold.

## 8. Constraints from the guidelines

| Rule      | Guideline        | Effect on this feature                                                                                     |
| --------- | ---------------- | ---------------------------------------------------------------------------------------------------------- |
| `SEC-005` | Security         | A web route reads the session cookie alone. `ADR-0034` adds the API key as a second credential.            |
| `SEC-001` | Security         | Maroid stores no credential. `ADR-0034` lets it store the digest of an API key.                            |
| `API-003` | HTTP API         | The access column names a session or a bearer token. `ADR-0034` adds the API key to the workspace routes.  |
| `API-007` | HTTP API         | A 401 of a web route carries no `WWW-Authenticate`. `ADR-0034` decides the header of a 401 for an API key. |
| `SEC-004` | Security         | The user record is the allowlist. A blocked user stops every key of the user.                              |
| `SEC-011` | Security         | The rights of an administrator stay with the session. `APIKEY-FR-023`.                                     |
| `SEC-012` | Security         | A plugin that the workspace does not enable answers `not-found` to a key too.                              |
| `SEC-013` | Security         | Every action that a key reaches checks the permission against the role of the user.                        |
| `OWN-003` | Record ownership | A request with a key carries one acting user and one acting workspace.                                     |
| `OWN-004` | Record ownership | The API keys belong to a user. The migration states the scope.                                             |
| `ERR-003` | Errors           | A refusal answers `access-denied`, `permission-denied`, or `not-found`.                                    |
| `LOG-008` | Logging          | No log record holds the value of a key.                                                                    |
| `Z-104`   | REST standard    | The bearer scheme meets the rule. A header of its own would need a deviation under `Z-183`.                |

## 9. Open questions

| #   | Question                                                                                                            | Owner  | Answer                      |
| --- | ------------------------------------------------------------------------------------------------------------------- | ------ | --------------------------- |
| 1   | Does a key of a manager reach the routes that add a member, change a role, or remove the workspace?                 | Temuri | No. `APIKEY-FR-022`.        |
| 2   | Does the ADR that changes `SEC-005`, `API-003`, and `API-007` land before stage 2, or as part of the specification? | Temuri | Before stage 2: `ADR-0034`. |

Answer every question before the approval. An open question blocks stage 2.

## Retired identifiers

This file has no retired identifier.
