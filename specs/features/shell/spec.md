---
id: SHELL
title: The frame of the deck
type: spec
status: approved
created: 2026-12-19
updated: 2026-12-19
approved_by: Temuri
approved_on: 2026-12-19
constrained_by: [UI, PLG, API, SEC, RES, ERR, GO, TS, TST, BLD]
requirements: features/shell/requirements.md
---

# Specification: The frame of the deck

## 1. Summary

The hub answers `GET /instance` with its version, its commit, the start of its process,
and the count of its loaded plugins. The status line of the deck reads it every 60 seconds and
shows the values, or that the hub does not answer. The deck marks "Alerts" and
"Settings" as soon entries, shows a message and repeats a failed session check, and
shows a failed page, a failed remote, and a failed route mounter inside the frame.

## 2. Coverage

| Requirement     | Where this specification realizes it                           |
| --------------- | -------------------------------------------------------------- |
| `SHELL-FR-001`  | Section 4.3, `SHELL-DD-001`, `SHELL-SC-001` to `SHELL-SC-003`  |
| `SHELL-FR-002`  | `SHELL-DD-002`, `SHELL-DD-003`, `SHELL-SC-004`, `SHELL-SC-009` |
| `SHELL-FR-003`  | `SHELL-DD-002`, `SHELL-DD-007`, `SHELL-SC-005`, `SHELL-SC-015` |
| `SHELL-FR-004`  | `SHELL-DD-004`, `SHELL-SC-006`, `SHELL-SC-011`                 |
| `SHELL-FR-005`  | `SHELL-DD-006`, `SHELL-SC-010`                                 |
| `SHELL-FR-006`  | `SHELL-DD-006`, `SHELL-SC-012`, `SHELL-SC-013`                 |
| `SHELL-FR-007`  | `SHELL-DD-006`, `SHELL-SC-014`                                 |
| `SHELL-FR-008`  | `SHELL-DD-005`, `SHELL-SC-009`, `SHELL-SC-010`                 |
| `SHELL-FR-009`  | `SHELL-DD-008`, `SHELL-SC-016`                                 |
| `SHELL-FR-010`  | `SHELL-DD-008`, `SHELL-SC-016`                                 |
| `SHELL-FR-011`  | `SHELL-DD-009`, `SHELL-SC-017`                                 |
| `SHELL-FR-012`  | `SHELL-DD-009`, `SHELL-SC-017`                                 |
| `SHELL-FR-013`  | `SHELL-DD-009`, `SHELL-SC-017`                                 |
| `SHELL-FR-014`  | Section 4.4, `SHELL-DD-010`, `SHELL-SC-018`, `SHELL-SC-019`    |
| `SHELL-FR-015`  | `SHELL-DD-010`, `SHELL-SC-018`                                 |
| `SHELL-FR-016`  | `SHELL-DD-010`, `SHELL-SC-018`                                 |
| `SHELL-FR-017`  | Section 4.4, `SHELL-DD-010`, `SHELL-SC-020`                    |
| `SHELL-FR-018`  | `SHELL-DD-011`, `SHELL-SC-021`, `SHELL-SC-022`                 |
| `SHELL-FR-019`  | `SHELL-DD-011`, `SHELL-SC-021`                                 |
| `SHELL-FR-020`  | `SHELL-DD-012`, `SHELL-SC-023`, `SHELL-SC-024`                 |
| `SHELL-FR-021`  | `SHELL-DD-012`, `SHELL-SC-023`                                 |
| `SHELL-FR-022`  | `SHELL-DD-013`, `SHELL-SC-025`                                 |
| `SHELL-FR-023`  | `SHELL-DD-013`, `SHELL-SC-025`                                 |
| `SHELL-FR-024`  | `SHELL-DD-003`, `SHELL-DD-006`, `SHELL-SC-026`, `SHELL-SC-027` |
| `SHELL-NFR-001` | `SHELL-DD-010`, `SHELL-SC-018`                                 |
| `SHELL-NFR-002` | `SHELL-DD-006`, `SHELL-SC-012`                                 |
| `SHELL-NFR-003` | `SHELL-DD-002`, `SHELL-SC-008`                                 |
| `SHELL-INV-001` | `SHELL-DD-006`, `SHELL-SC-010`, `SHELL-SC-012`                 |

## 3. Guideline compliance

| Rule      | Guideline    | How this specification obeys it                                                                                  |
| --------- | ------------ | ---------------------------------------------------------------------------------------------------------------- |
| `UI-001`  | Web UI       | Every change of the frame lands in `apps/deck`. No plugin changes.                                               |
| `UI-008`  | Web UI       | `PluginHost` keeps its members. `SHELL-DD-013` catches a failure around the call of the `RouteMounter`.          |
| `PLG-004` | Plugin model | The hub still stops at a failed load. `plugin_count` counts the loaded plugins alone.                            |
| `PLG-007` | Plugin model | `buildinfo` sits in `apps/hub/internal`. No plugin imports it, so the linker flag changes no shared package.     |
| `PLG-010` | Plugin model | An entry whose flag is off reaches no registry, so `SHELL-DD-004` leaves it out of the count.                    |
| `API-001` | HTTP API     | `handler.Instance` registers `GET /instance` on the one router.                                                  |
| `API-003` | HTTP API     | Step 2 of section 7 adds the row `GET /instance`, Authenticated, to the table, as `HEALTH` added the probe rows. |
| `API-005` | HTTP API     | `handler.Instance` implements `handler.Handler`.                                                                 |
| `API-006` | HTTP API     | The body is JSON, and a refusal is a problem.                                                                    |
| `SEC-005` | Security     | `auth.Middleware` takes the session cookie alone. A cookie beside a header answers `request-invalid`.            |
| `SEC-014` | Security     | `/instance` is outside `/workspaces*`, so a request with an API key answers `access-denied`.                     |
| `RES-002` | REST         | Step 2 of section 7 adds `instance` to the `Z-134` row of singular names. It names one thing, and no collection. |
| `RES-007` | REST         | `api.yaml` feeds `hub.yaml`.                                                                                     |
| `RES-010` | REST         | The deck reads the body through `@maroid/api-client`, and reads no member that `api.yaml` does not declare.      |
| `ERR-001` | Errors       | The refusals are the problems of `auth.Middleware`. The route adds no problem type.                              |
| `GO-003`  | Go style     | `buildinfo.Version`, `buildinfo.StartedAt`, `handler.Instance`, and `handler.NewInstance` carry a comment.       |
| `TS-002`  | TS style     | Every new or changed component uses runes.                                                                       |
| `TST-004` | Testing      | Section 6 gives a layer for each scenario.                                                                       |
| `BLD-001` | Build        | Section 7 runs the linter and the build of the hub and of the deck.                                              |

## 4. Design

### 4.1 Components

| Path                                                                                     | Action | Holds                                                                                 |
| ---------------------------------------------------------------------------------------- | ------ | ------------------------------------------------------------------------------------- |
| `apps/hub/internal/buildinfo/buildinfo.go`                                               | create | `Version` and `Revision`, which the linker sets, and `StartedAt`.                     |
| `apps/hub/internal/healthcheck/service.go`                                               | change | The constant `version` goes. `health.Component` reads `buildinfo.Version`.            |
| `apps/hub/internal/mcpserver/server.go`                                                  | change | The constant `serverVersion` goes. `mcp.Implementation` reads `buildinfo.Version`.    |
| `apps/hub/internal/handler/instance.go`                                                  | create | `Instance`, `NewInstance`, `Register`, `Read`, and the body type.                     |
| `apps/hub/internal/depresolver/server.go`                                                | change | `buildHandlers` adds `"instance": handler.NewInstance(...)`.                          |
| `apps/hub/build/package/Dockerfile`                                                      | change | The builder stage declares `VERSION` and `REVISION`, and passes both with `-X`.       |
| `apps/deck/kit.config.js`                                                                | change | `version.name` reads `MAROID_VERSION`, or `dev`.                                      |
| `apps/deck/Dockerfile`                                                                   | change | The builder stage declares `ARG VERSION=dev` and sets `MAROID_VERSION` for the build. |
| `apps/deck/src/lib/api/instance.ts`                                                      | create | `instance.read(signal)`. `index.ts` adds it to `api`, and `types.ts` adds `Instance`. |
| `apps/deck/src/lib/state/instance.svelte.ts`                                             | create | `instanceState`, `watchInstance`, and `uptimeOf`.                                     |
| `apps/deck/src/lib/components/layout/Footer.svelte`                                      | change | The status line of `SHELL-DD-006`. The fixed values go.                               |
| `apps/deck/src/lib/components/layout/AppShell.svelte`                                    | change | Starts `watchInstance` and stops it on unmount.                                       |
| `apps/deck/src/lib/components/layout/Header.svelte`                                      | change | `deck · {version}` from `$app/env`.                                                   |
| `apps/deck/src/lib/components/UserDropdown.svelte`                                       | change | The host name of `page.url`, and "Settings" as a soon entry.                          |
| `apps/deck/src/lib/components/layout/Sidebar.svelte`                                     | change | "Alerts" as a soon entry.                                                             |
| `apps/deck/src/lib/components/ui/SoonEntry.svelte`                                       | create | One soon entry: an icon snippet, a label, and the mark "Soon".                        |
| `apps/deck/src/lib/state/user.svelte.ts`                                                 | change | `loadUser` answers `SessionCheck` and takes a signal.                                 |
| `apps/deck/src/lib/components/AuthGate.svelte`                                           | change | The states of `SHELL-DD-010`.                                                         |
| `apps/deck/src/lib/navigation/failure.ts`                                                | create | `failureCopy(status, message)`, which the two error pages share.                      |
| `apps/deck/src/routes/+error.svelte`                                                     | change | Reads `failureCopy`. Serves the pages outside the frame.                              |
| `apps/deck/src/routes/(dashboard)/+error.svelte`                                         | create | The failure inside the frame.                                                         |
| `apps/deck/src/lib/plugins/loader.ts`                                                    | change | `retryPluginRemote(pluginId)` registers the remote again with `force: true`.          |
| `apps/deck/src/routes/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]/+page.ts`     | change | Catches a failed load and answers `failed: true`.                                     |
| `apps/deck/src/routes/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]/+page.svelte` | change | The two messages and the retry of `SHELL-DD-012` and `SHELL-DD-013`.                  |

`buildinfo` declares:

```go
// Version is the release of the hub. The build sets it with -ldflags -X.
var Version = "dev"

// Revision is the commit of the hub. The build sets it with -ldflags -X.
var Revision = "unknown"

// StartedAt answers the start of the hub process.
func StartedAt() time.Time
```

The package stores `time.Now().UTC()` in an unexported variable at its initialization,
before `app.loadPlugins` runs.

`handler` declares:

```go
// PluginCounter reports the plugins that the hub loaded.
type PluginCounter interface {
    Entries() []registry.PluginEntry
}

// InstanceBuild holds the facts of the build and of the process that answers.
type InstanceBuild struct {
    Version   string
    Revision  string
    StartedAt time.Time
}

func NewInstance(
    logger *slog.Logger,
    verifier auth.TokenVerifier,
    resolver auth.IdentityResolver,
    plugins PluginCounter,
    build InstanceBuild,
) *Instance
```

`buildHandlers` passes `c.PluginCatalog()` and an `InstanceBuild` of `buildinfo.Version`,
`buildinfo.Revision`, and `buildinfo.StartedAt()`. A test passes its own values.

The deck declares:

```ts
// lib/api/types.ts
export interface Instance {
	version: string;
	revision: string;
	started_at: string;
	plugin_count: number;
}

// lib/state/instance.svelte.ts
export type InstancePhase = 'waiting' | 'answers' | 'silent';
export const instanceState: { phase: InstancePhase; instance: Instance | null };
export function watchInstance(): () => void;
export function uptimeOf(startedAt: string, now: number): string;

// lib/state/user.svelte.ts
export type SessionCheck = 'signed-in' | 'refused' | 'failed';
export function loadUser(signal?: AbortSignal): Promise<SessionCheck>;

// lib/navigation/failure.ts
export function failureCopy(
	status: number,
	message: string | undefined
): { title: string; message: string };

// lib/plugins/loader.ts
export function retryPluginRemote(pluginId: string): void;
```

### 4.3 Declarations

**HTTP routes.** `api.yaml` holds the body and the status codes.

| Method | Path        | Access        | Permission | Realizes                                         |
| ------ | ----------- | ------------- | ---------- | ------------------------------------------------ |
| `GET`  | `/instance` | Authenticated | none       | `SHELL-FR-001` to `SHELL-FR-004`, `SHELL-FR-024` |

### 4.4 Flow

The session check, in `AuthGate`:

```mermaid
stateDiagram-v2
    [*] --> Checking
    Checking --> Ready: signed-in
    Checking --> Redirecting: refused
    Checking --> Failed: failed, or no answer in 10 s
    Failed --> Checking: Try again, or 10 s after the end of the check
    Ready --> [*]: render the frame
    Redirecting --> [*]: the client starts a sign in
```

On the transition from `Failed` to `Ready`, the gate calls
`goto(page.url.href, { invalidateAll: true, replaceState: true })`. The loads of the page ran
while the hub did not answer, so their result is a failure, and the gate runs them again
before it renders the frame. A failed navigation still opens the frame, because a failed
load renders its own error page.

### 4.5 Errors

| Condition                                      | Behavior                                                                       | Message                                                    |
| ---------------------------------------------- | ------------------------------------------------------------------------------ | ---------------------------------------------------------- |
| `/instance` without a cookie, or with a header | 401 `access-denied`. `auth.Middleware` writes it.                              | None                                                       |
| `/instance` with a cookie and a header         | 400 `request-invalid`.                                                         | `One credential per request.`                              |
| A status read fails or passes 10 s             | The phase is `silent`. The status line shows no value.                         | `hub not answering`                                        |
| A status read answers 401                      | The client starts a sign in. The phase does not change.                        | None                                                       |
| The session check fails                        | `AuthGate` shows the panel of `SHELL-DD-010`.                                  | `Maroid cannot reach the hub.` and the control `Try again` |
| A load under `(dashboard)` throws              | `(dashboard)/+error.svelte` renders inside the frame.                          | The copy of `failureCopy`                                  |
| The remote of a plugin does not load           | The page shows the message and a retry. The console logs the error.            | `The page of {plugin name} did not load.` and `Try again`  |
| The route mounter throws                       | The deck empties the target and shows the message. The console logs the error. | `The page of {plugin name} failed to open.`                |

`{plugin name}` is `displayNameOf(knownPlugin(id), id)`. A plugin that the hub no longer
loads has no entry, so the message names the plugin identifier.

## 5. Design decisions

### `SHELL-DD-001`

**Realizes:** `SHELL-FR-001`
**Decision:** `GET /instance` sits behind `auth.Middleware`, outside `/workspaces*`.
**Rationale:** Every person with a session reads it, and the values hold no record of a workspace. `SEC-014` keeps an API key on the routes of its workspace, and the middleware refuses a key with no further code.
**Alternatives:** `GET /status`, which the owner declined beside `/livez` and `/readyz`. `GET /instances/self`, which reads as a resource of the session.

### `SHELL-DD-002`

**Realizes:** `SHELL-FR-002`, `SHELL-FR-003`, `SHELL-NFR-003`
**Decision:** The body holds `version`, `revision`, `started_at`, and `plugin_count`. `started_at` is the start of the process that answers, in UTC with the `Z` suffix. The handler reads four values in memory and no dependency.
**Rationale:** The owner chose a fixed timestamp per process. Two replicas of one rollout start within the rollout window, so two reads differ by minutes at most. A replica that restarted answers a short uptime, which is true. A read of four values in memory stays far under 100 milliseconds.
**Alternatives:** `uptime_seconds`, which the hub counts with its own clock and which changes on every read. The earliest start among the replicas, which needs a table, a heartbeat, and a cleanup of dead replicas.

### `SHELL-DD-003`

**Realizes:** `SHELL-FR-002`, `SHELL-FR-024`
**Decision:** `buildinfo.Version` defaults to `dev`, and `buildinfo.Revision` to `unknown`. The builder stage of the hub image passes `-X github.com/abgeo/maroid/apps/hub/internal/buildinfo.Version=${VERSION}` and `-X …/buildinfo.Revision=${REVISION}` beside `-s -w`. The readiness probe and the MCP server read the same version.
**Rationale:** The image already takes `VERSION` and `REVISION`, and the build script passes the tag and the commit. `HEALTH-DD-003` asks both components to read the stamped value. `go run` stamps nothing and answers `dev` and `unknown`.
**Alternatives:** `debug.ReadBuildInfo`. The toolchain stamps no module version when the root of the repository holds no `go.mod`, so it answers `(devel)`. Its commit needs `.git` in the context of the build, and the context of the hub image is `apps/hub`.

### `SHELL-DD-004`

**Realizes:** `SHELL-FR-004`
**Decision:** `plugin_count` is `len(plugins.Entries())` of the plugin catalog.
**Rationale:** The catalog holds every loaded plugin and no other. The count does not read the plugin allowlist or the enablements.
**Alternatives:** A count of the configuration entries. It counts an entry that a person turned off.

### `SHELL-DD-005`

**Realizes:** `SHELL-FR-008`
**Decision:** `kit.config.js` sets `version.name` to `process.env.MAROID_VERSION || 'dev'`. The deck image sets `MAROID_VERSION` from its `VERSION` argument in the builder stage. The header shows `deck · {version}` from `$app/env`, and the status line shows `hub {version}`.
**Rationale:** SvelteKit carries the value to `$app/env` with no code of the deck. A fixed name replaces the default timestamp, so two builds of one tag carry one version.
**Alternatives:** A Vite `define`. It adds a second name for a value that SvelteKit already holds.

### `SHELL-DD-006`

**Realizes:** `SHELL-FR-005`, `SHELL-FR-006`, `SHELL-FR-007`, `SHELL-FR-024`, `SHELL-NFR-002`, `SHELL-INV-001`
**Decision:** `watchInstance` starts in `waiting`, reads `/instance` with `AbortSignal.timeout(10_000)`, and schedules the next read 60 seconds after the end of the last one. A success sets `answers` and the body. A throw or a timeout sets `silent` and clears the body. A `null` answer (a 401) changes nothing. The status line shows:

| Phase     | Dot     | Text                                                              |
| --------- | ------- | ----------------------------------------------------------------- |
| `waiting` | neutral | `waiting for the hub`                                             |
| `answers` | success | `hub {version} ({commit}) · up {uptime} · {count} plugins loaded` |
| `silent`  | error   | `hub not answering`                                               |

`{commit}` is the first 7 characters of `revision`. The status line leaves out the commit and its parentheses when `revision` is `unknown`.
**Rationale:** A stop of the hub right after a read reaches the status line after 60 seconds and one read of at most 10 seconds: 70 seconds, under the 75 of `SHELL-NFR-002`. The owner chose no stale value while the hub does not answer.
**Alternatives:** A fixed interval of 60 seconds. A slow read then overlaps the next one. The last values beside a red dot, which the owner declined.

### `SHELL-DD-007`

**Realizes:** `SHELL-FR-003`
**Decision:** `uptimeOf` subtracts `started_at` from the browser clock and clamps the result at 0. One day or more shows `{d}d {hh}h`. One hour or more shows `{h}h {mm}m`. Less shows `{m}m`. The status line computes it at each read.
**Rationale:** The examples of the requirement read in days and hours for a long run and in minutes for a short one. A browser clock ahead of the hub would show a negative time, and the clamp shows `0m`.
**Alternatives:** A ticking value every second. The read every 60 seconds already refreshes it, and a tick adds a timer for no fact.

### `SHELL-DD-008`

**Realizes:** `SHELL-FR-009`, `SHELL-FR-010`
**Decision:** The copyright reads `new Date().getFullYear()`. The user menu shows `page.url.hostname` in place of `self-hosted · maroid.local`.
**Rationale:** The year of the browser is the year that the person reads. The deck serves the address that the person opened, so the address names the instance.
**Alternatives:** A host name from the hub. The hub sits behind a proxy and does not know the public name.

### `SHELL-DD-009`

**Realizes:** `SHELL-FR-011`, `SHELL-FR-012`, `SHELL-FR-013`
**Decision:** `SoonEntry` renders a `<li class="menu-disabled">` that holds a `<button type="button" disabled>` with the icon, the label, and a `badge badge-xs` that reads `Soon`. The badge hides in the narrow navigation, and the dimmed style of `menu-disabled` stays.
**Rationale:** A disabled button takes no click and no focus, and the accessibility tree marks it disabled. A link with `href="#"` changes the address.
**Alternatives:** `aria-disabled` on a link with no `href`. A screen reader names it a link, and a click still reaches its handler.

### `SHELL-DD-010`

**Realizes:** `SHELL-FR-014`, `SHELL-FR-015`, `SHELL-FR-016`, `SHELL-FR-017`, `SHELL-NFR-001`
**Decision:** `loadUser` answers `signed-in` for a user, `refused` for a `null` answer, and `failed` for a throw or an abort. `AuthGate` passes `AbortSignal.timeout(10_000)`. On `failed`, it shows a panel with the message and `Try again`, and schedules the next check 10 seconds after the end of the last one. `Try again` cancels the timer and checks at once. Section 4.4 gives the states.
**Rationale:** The client answers `null` on 401 after it starts the sign in (`WEBSESS-FR-009`), so `refused` keeps the wait indicator until the browser leaves. Every other failure ends in a throw. A timeout turns a hung proxy into a failure.
**Alternatives:** A check on an exponential schedule. A restart of the hub takes seconds, and the owner chose 10 seconds.

### `SHELL-DD-011`

**Realizes:** `SHELL-FR-018`, `SHELL-FR-019`
**Decision:** `routes/(dashboard)/+error.svelte` renders inside the layout of `(dashboard)`, so the frame stays. It shows the status, the copy of `failureCopy`, and one link: the home page of the workspace of the address when the person is a member of it, or else the home of the deck. The root `+error.svelte` keeps the pages outside the frame and an address that matches no route. `failureCopy` replaces a message that repeats the title, or the `Internal Error` that the router gives an unexpected throw, with `Nothing lives at this address.` for a 404 and `Reload the page.` for any other status.
**Rationale:** SvelteKit renders the nearest error page above the route that failed. The home of the deck already opens the landing workspace. A workspace address that failed with 404 names no workspace to link to.
**Alternatives:** A `svelte:boundary` in `AppShell`. It catches a failure of rendering, not a failure of a load.

### `SHELL-DD-012`

**Realizes:** `SHELL-FR-020`, `SHELL-FR-021`
**Decision:** The load of a plugin page catches the throw of `loadPluginRoute`, logs it, and answers `{ route: null, failed: true, pluginId }`. The page shows the message and `Try again`. The control calls `retryPluginRemote(pluginId)` and then `invalidateAll()`.
**Rationale:** A throw in the load reaches `(dashboard)/+error.svelte`, which cannot name the plugin or retry the remote. The federation runtime keeps a remote that failed, and `registerRemotes` with `force: true` replaces it.
**Alternatives:** A reload of the browser. It loads the deck and every remote again.

### `SHELL-DD-013`

**Realizes:** `SHELL-FR-022`, `SHELL-FR-023`
**Decision:** The effect that mounts the page calls `route.mount` inside `try`. A throw logs the error, empties the target, sets `mountFailed`, and shows the message. A change of address runs the cleanup of the effect, which clears `mountFailed`.
**Rationale:** A `RouteMounter` is synchronous (`UI-008`), so `try` catches a throw of the first render. The frame never depended on the page, so the navigation keeps working.
**Alternatives:** A `svelte:boundary` around the target. The remote renders with its own Svelte instance, and the boundary of the deck does not see its failure.

## 6. Scenarios

`spec-scenarios.md` holds `SHELL-SC-001` through `SHELL-SC-027`.

## 7. Build plan

| #   | Step                                                                                                                                                                             | Realizes                                                           | Done |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ | ---- |
| 1   | Create `buildinfo`. Point `healthcheck` and `mcpserver` at it. Change the hub Dockerfile. Write `SHELL-SC-007`.                                                                  | `SHELL-FR-002`                                                     | [x]  |
| 2   | Create `handler.Instance` and wire it. Add the `API-003` row and the `instance` name to the `Z-134` row of `RES-002`. Write `SHELL-SC-001` to `SHELL-SC-006` and `SHELL-SC-008`. | `SHELL-FR-001` to `SHELL-FR-004`, `SHELL-NFR-003`                  | [x]  |
| 3   | The deck: `api.instance`, `instanceState`, the status line, the header, the host name, the year, `kit.config.js`, and the deck Dockerfile.                                       | `SHELL-FR-002` to `SHELL-FR-010`, `SHELL-NFR-002`, `SHELL-INV-001` | [x]  |
| 4   | `SoonEntry`, "Alerts", and "Settings".                                                                                                                                           | `SHELL-FR-011` to `SHELL-FR-013`                                   | [x]  |
| 5   | `loadUser` and `AuthGate`.                                                                                                                                                       | `SHELL-FR-014` to `SHELL-FR-017`, `SHELL-NFR-001`                  | [x]  |
| 6   | `failureCopy`, the root error page, and `(dashboard)/+error.svelte`.                                                                                                             | `SHELL-FR-018`, `SHELL-FR-019`                                     | [x]  |
| 7   | `retryPluginRemote`, the load, and the page of a plugin.                                                                                                                         | `SHELL-FR-020` to `SHELL-FR-023`                                   | [x]  |
| 8   | Lint and build the hub and the deck (`BLD-001`). Run `SHELL-SC-009` to `SHELL-SC-025` in Chrome.                                                                                 | Every row                                                          | [ ]  |
| 9   | `buildinfo.Revision`, the hub Dockerfile, `revision` in `/instance`, and the commit in the status line. Write `SHELL-SC-026`.                                                    | `SHELL-FR-024`                                                     | [x]  |

## Retired identifiers

This file has no retired identifier.
