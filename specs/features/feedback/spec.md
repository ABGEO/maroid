---
id: FEEDBACK
title: The result of an action and the safety of unsaved input
type: spec
status: approved
created: 2026-12-19
updated: 2026-12-19
approved_by: Temuri
approved_on: 2026-12-19
constrained_by: [UI, SEC, TS, TST, BLD]
requirements: features/feedback/requirements.md
---

# Specification: The result of an action and the safety of unsaved input

## 1. Summary

A store of result notices and one stack of notices in the root layout report each
success. Each edit form registers with a guard that asks before the deck leaves a page
with unsaved input. On a refused session, the client keeps a draft of each changed form
in the tab before it starts the sign in, and the form takes it back after the return.

## 2. Coverage

| Requirement        | Where this specification realizes it                                                          |
| ------------------ | --------------------------------------------------------------------------------------------- |
| `FEEDBACK-FR-001`  | `FEEDBACK-DD-001`, section 4.5, `FEEDBACK-SC-001` to `FEEDBACK-SC-004`                        |
| `FEEDBACK-FR-002`  | `FEEDBACK-DD-002`, `FEEDBACK-SC-005`                                                          |
| `FEEDBACK-FR-003`  | `FEEDBACK-DD-002`, `FEEDBACK-SC-006`                                                          |
| `FEEDBACK-FR-004`  | `FEEDBACK-DD-001`, `FEEDBACK-SC-007`                                                          |
| `FEEDBACK-FR-005`  | `FEEDBACK-DD-003`, `FEEDBACK-SC-008`                                                          |
| `FEEDBACK-FR-006`  | `FEEDBACK-DD-003`, `FEEDBACK-SC-009`                                                          |
| `FEEDBACK-FR-007`  | `FEEDBACK-DD-003`, `FEEDBACK-SC-010`                                                          |
| `FEEDBACK-FR-008`  | `FEEDBACK-DD-001`, `FEEDBACK-SC-011`                                                          |
| `FEEDBACK-FR-009`  | `FEEDBACK-DD-004`, `FEEDBACK-DD-005`, `FEEDBACK-SC-014` to `FEEDBACK-SC-017`                  |
| `FEEDBACK-FR-010`  | `FEEDBACK-DD-005`, `FEEDBACK-SC-018`                                                          |
| `FEEDBACK-FR-011`  | `FEEDBACK-DD-004`, `FEEDBACK-SC-019`                                                          |
| `FEEDBACK-FR-012`  | `FEEDBACK-DD-005`, `FEEDBACK-SC-020`                                                          |
| `FEEDBACK-FR-013`  | `FEEDBACK-DD-006`, `FEEDBACK-SC-021`, `FEEDBACK-SC-022`                                       |
| `FEEDBACK-FR-014`  | `FEEDBACK-DD-007`, `FEEDBACK-DD-008`, `FEEDBACK-SC-021`, `FEEDBACK-SC-023`, `FEEDBACK-SC-028` |
| `FEEDBACK-FR-015`  | `FEEDBACK-DD-006`, `FEEDBACK-SC-024`                                                          |
| `FEEDBACK-FR-016`  | `FEEDBACK-DD-007`, `FEEDBACK-SC-025`, `FEEDBACK-SC-026`                                       |
| `FEEDBACK-FR-017`  | `FEEDBACK-DD-007`, `FEEDBACK-SC-027`                                                          |
| `FEEDBACK-NFR-001` | `FEEDBACK-DD-001`, `FEEDBACK-SC-012`                                                          |
| `FEEDBACK-NFR-002` | `FEEDBACK-DD-003`, `FEEDBACK-SC-013`                                                          |
| `FEEDBACK-INV-001` | `FEEDBACK-DD-006`, `FEEDBACK-SC-024`                                                          |
| `FEEDBACK-INV-002` | `FEEDBACK-DD-007`, `FEEDBACK-SC-025`, `FEEDBACK-SC-027`                                       |

## 3. Guideline compliance

| Rule      | Guideline | How this specification obeys it                                                                        |
| --------- | --------- | ------------------------------------------------------------------------------------------------------ |
| `UI-001`  | Web UI    | Every change lands in `apps/deck`. No plugin changes.                                                  |
| `UI-008`  | Web UI    | `PluginHost` keeps its members. A plugin page registers no edit form and calls no `notify`.            |
| `SEC-005` | Security  | The session stays in its cookie. The draft holds no credential, and `FEEDBACK-DD-006` keeps no secret. |
| `TS-002`  | TS style  | Every new or changed component uses runes. The two stores are `.svelte.ts` modules.                    |
| `TS-005`  | TS style  | The stack uses the daisyUI `toast` and `alert`. The guard uses `ConfirmDialog` of `@maroid/ui`.        |
| `TST-004` | Testing   | Section 6 gives a layer for each scenario. The deck has no unit runner, so each scenario is manual.    |
| `BLD-001` | Build     | Section 7 runs the lint and the check of the deck.                                                     |

## 4. Design

### 4.1 Components

| Path                                                      | Action | Holds                                                                                          |
| --------------------------------------------------------- | ------ | ---------------------------------------------------------------------------------------------- |
| `apps/deck/src/lib/state/notices.svelte.ts`               | create | `noticeState`, `notify`, `dismiss`, `hold`, and `release`.                                     |
| `apps/deck/src/lib/components/ui/NoticeStack.svelte`      | create | The live region and the visible stack of `FEEDBACK-DD-003`.                                    |
| `apps/deck/src/lib/forms/unsaved.svelte.ts`               | create | The registry of edit forms, the guard state, `keepDrafts`, `loadDrafts`, and `draftKeys`.      |
| `apps/deck/src/lib/components/UnsavedGuard.svelte`        | create | `beforeNavigate`, `afterNavigate`, and the `ConfirmDialog` of `FEEDBACK-DD-005`.               |
| `apps/deck/src/routes/+layout.svelte`                     | change | Renders `NoticeStack` and `UnsavedGuard` beside the page.                                      |
| `apps/deck/src/lib/components/layout/AppShell.svelte`     | change | The banner of `FEEDBACK-DD-008` above the page.                                                |
| `apps/deck/src/lib/api/client.ts`                         | change | `redirectToAuth` calls `muteNotices()`, then `keepDrafts(open)`, before it starts the sign in. |
| `apps/deck/src/lib/components/AuthGate.svelte`            | change | Calls `loadDrafts(user.id)` when the session check answers `signed-in`.                        |
| `apps/deck/src/lib/components/UserDropdown.svelte`        | change | `signOut` asks `confirmLeave` first when `hasUnsavedInput()`.                                  |
| `apps/deck/src/lib/components/settings/SchemaForm.svelte` | change | `changed`, `current`, and `fill`, for the forms that a schema draws.                           |
| `apps/deck/src/lib/settings/form.ts`                      | change | `withoutSecrets`, which drops each field of kind `secret` from a draft.                        |
| `apps/deck/src/lib/users/change.ts`                       | create | `changeNotice`, the notice of an accepted change of a user.                                    |
| Each edit form of section 4.4                             | change | Calls `trackForm`, drops its own success message, and calls `notify` after a save.             |
| Each action site of section 4.5 that is not an edit form  | change | Calls `notify` after the action succeeds. Pages drop the inline success of a test message.     |

### 4.2 Types

```ts
// lib/state/notices.svelte.ts
export interface Notice {
	id: number;
	text: string;
}
export const noticeState: { notices: Notice[] };
export function notify(text: string): void;
export function dismiss(id: number): void;
export function hold(id: number): void;
export function release(id: number): void;
export function muteNotices(): void;

// lib/forms/unsaved.svelte.ts
export interface EditForm<T> {
	/** Unique among the forms of one page. A form of one record adds the record identifier. */
	readonly key: string;
	/** True while the values differ from the stored ones, and false from the end of a successful save. */
	dirty: () => boolean;
	/** The values without a secret field and without a password, or null when the form keeps nothing. */
	draft: () => T | null;
	/** The entity tag of the read that the form edits, when its save sends one. */
	tag?: () => string | undefined;
	restore: (values: T, tag: string | undefined) => void;
	/** False until the record of the form arrived. The form restores after it turns true. */
	ready?: () => boolean;
}
export function trackForm<T>(form: EditForm<T>): void;
export function hasUnsavedInput(): boolean;
export function confirmLeave(): Promise<boolean>;
export function discardUnsaved(): void;
/** The guard gives the dialog that `confirmLeave` opens. */
export function setLeaveAsker(ask: (() => Promise<boolean>) | undefined): void;
/** The guard calls it after each completed navigation. */
export function settleNavigation(to: URL | null): void;
export function keepDrafts(open: URL): void;
export function loadDrafts(userId: string): void;
/** The keys of the restorable drafts that start with the prefix. */
export function draftKeys(prefix: string): string[];
export const restoredState: { shown: boolean };
```

The tab storage holds one entry under the name `maroid.drafts`:

```ts
interface StoredDrafts {
	user_id: string;
	/** The path and the query of the return address. */
	address: string;
	forms: Record<string, { values: unknown; tag?: string }>;
}
```

### 4.3 Flow

```mermaid
sequenceDiagram
    participant F as Edit form
    participant C as API client
    participant S as Tab storage
    participant I as Sign in
    F->>C: save
    C-->>C: 401
    C->>S: keepDrafts(open address)
    C->>I: startSignIn(return address)
    I-->>C: return address opens
    Note over C: AuthGate answers signed-in
    C->>S: loadDrafts(user id): read, then remove
    F->>F: trackForm finds its draft, restore(values, tag)
    Note over F: banner shows, the form holds unsaved input
```

### 4.4 Edit forms

| Form                                   | Key                                                                     | Left out of the draft             |
| -------------------------------------- | ----------------------------------------------------------------------- | --------------------------------- |
| `profile/ProfileNameForm` (`NameForm`) | `profile-name`                                                          | None                              |
| `profile/TimeZoneForm`                 | `profile-time-zone`                                                     | None                              |
| `profile/ChangePasswordForm`           | `profile-password`                                                      | Every field. `draft` answers null |
| `profile/ApiKeyForm`                   | `api-key`                                                               | None                              |
| `providers/AddProviderForm`            | `add-provider`                                                          | `client_secret`                   |
| `providers/ProviderForm`               | `provider:{id}`                                                         | `client_secret`                   |
| `settings/SettingsForm`                | `settings:{plugin}`                                                     | Each field of kind `secret`       |
| `notifications/ProviderDialog`         | `notification-provider:{id or new}`                                     | Each secret field of the kind     |
| `notifications/RouteDialog`            | `notification-route:{id}`, or `notification-route:new:{plugin}:{topic}` | Each secret field of the kind     |
| `users/CreateUserForm`                 | `create-user`                                                           | None                              |
| `users/NameForm` on a user page        | `user-name:{id}`                                                        | None                              |
| `users/LocalAccount`                   | `local-account:{id}`                                                    | Every field. `draft` answers null |
| `workspace/AddMemberForm`              | `add-member`                                                            | None                              |
| `workspace/CreateWorkspaceForm`        | `create-workspace`                                                      | None                              |
| `workspace/RenameWorkspaceForm`        | `rename-workspace`                                                      | None                              |

A form that sends an entity tag gives `tag`: `ProfileNameForm`, `TimeZoneForm`,
`ProviderForm`, `SettingsForm`, and `RenameWorkspaceForm`. A form whose key names a record
reads the key through a getter, because the record can change while the form lives.
`NameForm` takes `formKey` and `tag`, and passes a restored tag to its parent through
`onrestore`.

### 4.5 Notices

Each notice is one sentence that names the record, from the values that the site holds.

| Site                                                                  | Action                 | Notice                                                                                                                                                                           |
| --------------------------------------------------------------------- | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ProfileNameForm`                                                     | save the name          | `Your name is saved.`                                                                                                                                                            |
| `TimeZoneForm`                                                        | save, clear            | `Your time zone is saved.`, `Your time zone is cleared.`                                                                                                                         |
| `ChangePasswordForm`                                                  | change the password    | `The new password works from the next sign in.`                                                                                                                                  |
| `ApiKeys`                                                             | create, revoke         | `The API key {name} is created.`, `The API key {name} is revoked.`                                                                                                               |
| `ConnectedAccounts`                                                   | detach                 | `{provider} is no longer connected to your profile.`                                                                                                                             |
| `AddProviderForm`, `ProviderForm`                                     | add, save              | `{name} is added.`, `{name} is saved.`                                                                                                                                           |
| `RemoveProvider`                                                      | remove                 | `{name} is removed.`                                                                                                                                                             |
| `SettingsForm`                                                        | save                   | `The settings of {plugin} are saved.`                                                                                                                                            |
| `ProviderDialog`, `RouteDialog`                                       | create, save           | `{name} is saved.`, `The route of {topic} is saved.`                                                                                                                             |
| Notifications page                                                    | switch, remove, test   | `{name} is on.` or `off.`, `{name} is removed.`, `The route of {topic} is on.` or `off.`, `The route of {topic} is removed.`, `The test message is sent. Check the destination.` |
| `CreateUserForm`, users page                                          | create, invite         | `{name} is invited.`, `A new invitation for {name} is ready.`                                                                                                                    |
| Users page, user page                                                 | names, block, admin    | `{name} is saved.`, `{name} is blocked.` or `unblocked.`, `{name} administers the instance.` or `no longer administers the instance.`                                            |
| `LocalAccount`                                                        | give, reset, remove    | The sentence that the site shows today.                                                                                                                                          |
| `PluginAllowlist`                                                     | allow, disallow        | `{plugin} is allowed for {name}.`, `{plugin} is no longer allowed for {name}.`                                                                                                   |
| `AddMemberForm`                                                       | add                    | `{name} is a member of {workspace}.`                                                                                                                                             |
| Members page                                                          | role, remove, leave    | `{name} is now {role}.`, `{name} is removed from {workspace}.`, `You left {workspace}.`                                                                                          |
| `CreateWorkspaceForm`, `RenameWorkspaceForm`, `RemoveWorkspaceDialog` | create, rename, remove | `{name} is created.`, `The workspace is renamed to {name}.`, `{name} is removed.`                                                                                                |
| Plugins page, plugin page (`switchPlugin`)                            | switch on, switch off  | `{plugin} is on for {workspace}.`, `{plugin} is off for {workspace}.`                                                                                                            |

The sign out shows no notice: the browser leaves the deck.

## 5. Design decisions

### `FEEDBACK-DD-001`

**Realizes:** `FEEDBACK-FR-001`, `FEEDBACK-FR-004`, `FEEDBACK-FR-008`, `FEEDBACK-NFR-001`
**Decision:** `notify(text)` appends a notice to a module store, and drops the oldest when the store holds 3. The site calls it right after the hub accepts the action, before it reloads a list or calls `goto`. `redirectToAuth` calls `muteNotices()`, and from then `notify` shows nothing. `NoticeStack` lives in the root layout.
**Rationale:** A module store outlives every page, so a notice stays across `goto`. The client resolves a write that the hub refused with 401 to null, the same value as a write with no body, so the site cannot tell the two apart. The mute keeps a refused write from a notice. The call runs in the same task as the answer, which keeps the render far under 100 milliseconds. A call before the reload shows the result while the list still loads.
**Alternatives:** A context of the layout. A page that calls `goto` unmounts its context. A notice after the reload, which waits for a second read.

### `FEEDBACK-DD-002`

**Realizes:** `FEEDBACK-FR-002`, `FEEDBACK-FR-003`
**Decision:** Each form of section 4.4 drops its success `Alert` and its `notice` state. `NameForm` drops its `notice` prop. The notifications page drops the success of a test message. Every failure keeps its `Alert` or its banner, and no site calls `notify` for a failure.
**Rationale:** The owner chose one place for a success, and a failure beside what failed.
**Alternatives:** A notice for a failure too, which the owner declined.

### `FEEDBACK-DD-003`

**Realizes:** `FEEDBACK-FR-005`, `FEEDBACK-FR-006`, `FEEDBACK-FR-007`, `FEEDBACK-NFR-002`
**Decision:** `NoticeStack` renders `<div class="toast toast-end bottom-12 z-[60]" role="status" aria-live="polite">` at every moment, empty or not. Each notice is an `alert alert-success` with the text and a close button labelled `Close`. A notice closes 6 seconds after it shows. `pointerenter` and `focusin` call `hold`, which stops the timer. `pointerleave` and `focusout` call `release`, which starts it again with the time that remained, and with 2 seconds at least.
**Rationale:** A live region that exists before its content announces each added notice once, and moves no focus. `bottom-12` keeps the stack above the status line of `h-10`, and `z-[60]` above its `z-50`. 6 seconds sits inside the window of 5 to 8.
**Alternatives:** `role="alert"`, which interrupts the reader. A region that mounts with its first notice, which some readers do not announce.

### `FEEDBACK-DD-004`

**Realizes:** `FEEDBACK-FR-009`, `FEEDBACK-FR-011`
**Decision:** A form calls `trackForm` once in its script. The registry adds the form on mount and removes it on destroy. `hasUnsavedInput()` answers whether one registered form answers `dirty()`. A form compares its values with the stored values, so a value typed back to the stored one is clean. A form that calls `goto` after a save answers `dirty()` false from the end of the save.
**Rationale:** Every form already computes `changed` to enable its save control. The registry reads it, and adds no second copy of the values.
**Alternatives:** A comparison by the guard of each input with its default value. It cannot tell a stored value from a typed one.

### `FEEDBACK-DD-005`

**Realizes:** `FEEDBACK-FR-009`, `FEEDBACK-FR-010`, `FEEDBACK-FR-012`
**Decision:** `UnsavedGuard` registers one `beforeNavigate`. With no unsaved input, it does nothing. On `leave`, it calls `cancel()`, and the browser asks with its own text. On `link`, `goto`, or `popstate`, it calls `cancel()` and `confirmLeave()`, which opens `ConfirmDialog` with the title `Leave this page?`, the text `The changes on this page are not saved. They are lost when you leave.`, `Leave`, and `Stay`. On `Leave`, it calls `discardUnsaved()`, which lets the next navigation pass until one completes, and repeats the navigation: `history.go(delta)` for `popstate`, `goto(to.url)` inside the deck, and `location.assign` for another origin. `signOut` of the user menu asks the same before it calls the hub.
**Rationale:** SvelteKit shows the dialog of the browser for a `leave` that a handler cancels, and the deck cannot draw over an unload. One handler covers every exit inside the deck.
**Alternatives:** `window.confirm`, which looks unlike every other dialog of the deck and blocks the page.

### `FEEDBACK-DD-006`

**Realizes:** `FEEDBACK-FR-013`, `FEEDBACK-FR-015`, `FEEDBACK-INV-001`
**Decision:** `redirectToAuth` calls `keepDrafts(open)` before `startSignIn`, with the address that `returnAddressOf` reads. It writes `maroid.drafts` to `sessionStorage` with the user that `loadDrafts` recorded at the session check, the path and the query of that address, and `draft()` and `tag()` of each form that answers `dirty()`. A form whose `draft()` answers null adds nothing. With no such form, with no user, or on an address of the sign in, it writes nothing. It calls `discardUnsaved()` first, so the browser leaves for the sign in with no question. Each `draft()` builds its object from the fields that section 4.4 does not leave out.
**Rationale:** The sign in leaves and comes back in the same tab, so `sessionStorage` holds the draft across it and no other tab reads it. A form that builds its draft from named fields cannot copy a secret by accident.
**Alternatives:** `localStorage`, which every tab reads and which outlives the tab. A filter on the input type, which misses a secret in a text field.

### `FEEDBACK-DD-007`

**Realizes:** `FEEDBACK-FR-014`, `FEEDBACK-FR-016`, `FEEDBACK-FR-017`, `FEEDBACK-INV-002`
**Decision:** `AuthGate` calls `loadDrafts(user.id)` on `signed-in`. It reads `maroid.drafts`, removes it from the storage, and keeps it in memory only when the user and the address match the open page. `trackForm` restores a form whose key the memory holds, once `ready()` answers true, and removes the key. The first navigation that completes at another address empties the memory and hides the banner.
**Rationale:** A read that removes the entry leaves nothing for a second user or a later tab. The address check discards a draft when the sign in opens the home (`WEBSESS-FR-010`). The first navigation away ends the life of the draft. A reload of the same page by `AuthGate` keeps it.
**Alternatives:** A time limit on the draft. It keeps a draft alive across pages, which the requirement forbids.

### `FEEDBACK-DD-008`

**Realizes:** `FEEDBACK-FR-014`
**Decision:** A restored form passes its kept tag back to its own tag state, so its save sends the tag of the read that the person edited. A record that changed during the sign in answers the conflict message that the form shows today. A restore sets `restoredState.shown`, and `AppShell` shows `The changes that you typed before the sign in are back. They are not saved yet.` in an info `Alert` above the page. A page whose form opens on a click (`ApiKeys`, the notifications page) opens the form of each key that `draftKeys` answers for its prefix: `api-key`, `notification-provider:`, or `notification-route:`.
**Rationale:** The owner chose a conflict over a silent overwrite, and one banner for the page. A closed form cannot take its values back.
**Alternatives:** The tag of the read after the return, which overwrites a change of another person. A message in each form, which the owner declined.

## 6. Scenarios

`spec-scenarios.md` holds `FEEDBACK-SC-001` through `FEEDBACK-SC-028`.

## 7. Build plan

| #   | Step                                                                                                                    | Realizes                                                                       | Done |
| --- | ----------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | ---- |
| 1   | `notices.svelte.ts`, `NoticeStack`, and the root layout.                                                                | `FEEDBACK-FR-004` to `FEEDBACK-FR-008`, `FEEDBACK-NFR-001`, `FEEDBACK-NFR-002` | [x]  |
| 2   | `notify` at each site of section 4.5. Drop each inline success.                                                         | `FEEDBACK-FR-001` to `FEEDBACK-FR-003`                                         | [x]  |
| 3   | `unsaved.svelte.ts` (registry and guard), `UnsavedGuard`, `signOut`, and `trackForm` in each form of section 4.4.       | `FEEDBACK-FR-009` to `FEEDBACK-FR-012`                                         | [x]  |
| 4   | `keepDrafts`, `loadDrafts`, `draft`, `tag`, and `restore` in each form, the banner, and the forms that open on a click. | `FEEDBACK-FR-013` to `FEEDBACK-FR-017`, `FEEDBACK-INV-001`, `FEEDBACK-INV-002` | [x]  |
| 5   | Lint and check the deck (`BLD-001`). Run `FEEDBACK-SC-001` to `FEEDBACK-SC-028` in Chrome.                              | Every row                                                                      | [ ]  |

## Retired identifiers

This file has no retired identifier.
