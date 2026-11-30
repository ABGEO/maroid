---
id: PLUGACC
title: The administrator and the enablement in the command line, the bot, the scheduler, and the deck
type: spec
status: approved
created: 2026-10-02
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-10-16
constrained_by: [SEC, OWN, TG, JOB, CLI, UI, TS, SPC, LNG]
requirements: features/plugacc/requirements.md
---

# Specification: The administrator and the enablement in the command line, the bot, the scheduler, and the deck

`spec.md` holds the data model, the routes, and the checks of the hub. This file holds
the four clients that read them. `SPC-001` divides them.

## 1. The command line

| Command              | Flags                                                       | Does                                                                                             | Realizes         |
| -------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------ | ---------------- |
| `maroid user invite` | `--first-name`, `--last-name`, `--user`, `--ttl`, `--admin` | `--admin` marks the record as an administrator, for a new record and for one that `--user` names | `PLUGACC-FR-001` |

`InviteRequest` gains `Administrator bool`, and `auth.Service.Invite` writes the mark
in the transaction that writes the record or the invitation. `CLI-001` keeps its tree,
because the command exists.

## 2. The bot

| Path                                                     | Action | Holds                                                                                                            |
| -------------------------------------------------------- | ------ | ---------------------------------------------------------------------------------------------------------------- |
| `apps/hub/internal/telegram/command/wrapper.go`          | change | `Wrapper.Handle` refuses a command of a disabled plugin before the permission. `command.Checks` holds its checks |
| `apps/hub/internal/plugin/registrar/telegram_command.go` | change | `NewWrapper` receives the name of the plugin from its metadata                                                   |
| `apps/hub/internal/plugin/loader/loader.go`              | change | `telegramChecks` sets `Checks.Workspaces` to `workspace.Manager`                                                 |

**The refusal.** `Wrapper.Handle` reads the acting workspace from the context and asks
`EnablementChecker.IsEnabled`. For a plugin that the workspace does not enable it reads
the acting workspace through `Checks.Workspaces`, sends one message through
`Checks.Replier`, writes one line at the level `info`, and runs nothing, which realizes
`PLUGACC-FR-038`. The check runs before the permission of `PERMS`, so the message
never names a permission.

The message is one line:

```text
The plugin `<plugin>` is not enabled in the workspace `<workspace>`. A manager can enable it
```

`<plugin>` is `Metadata.Name` of the plugin, and `<workspace>` is the name of the acting
workspace. A failed read of the workspace returns its error and sends nothing.

`BOTMENU` builds the bot menu from the enablements of the acting workspace, and its
`botmenu.Runner` gives this answer in place of `Wrapper.Handle`. `ADR-0033`.

## 3. The scheduler

`CronScopePerWorkspace` of `IDENT-DD-007` reads its workspaces from
`EnablementService.WorkspacesEnabling`, which answers every workspace that enables the
plugin of the job, so a job runs for those and for no other, which realizes
`PLUGACC-FR-020`. This feature carries out step 15 of `features/ident/spec.md`.

| Path                                 | Action | Holds                                                                                                                               |
| ------------------------------------ | ------ | ----------------------------------------------------------------------------------------------------------------------------------- |
| `libs/pluginapi/cron.go`             | change | `CronScopePerWorkspace`                                                                                                             |
| `apps/hub/internal/registry/cron.go` | change | `RegisterOf` keeps the plugin of each job. `Entries` answers each job with its plugin. A job identifier is unique within its plugin |
| `apps/hub/internal/worker/cron.go`   | change | `runForEachWorkspace`, from `WorkspacesEnabling`                                                                                    |

A job of the hub names no plugin, so no workspace enables it. A job of the hub that
declares `CronScopePerWorkspace` fails the preparation of the worker with
`ErrCronScopeWithoutPlugin`, in place of a job that never runs.

`ADR-0014` replaces the paragraph above. A job of the hub for each workspace runs for
every workspace of the instance. `features/psecret/spec.md` gives the change.

## 4. The deck

| Path                                                                  | Action | Holds                                                                                                                               |
| --------------------------------------------------------------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------- |
| `apps/deck/src/routes/(dashboard)/admin/+layout.svelte`               | create | Renders a page of `/admin` for an administrator alone                                                                               |
| `apps/deck/src/routes/(dashboard)/admin/users/+page.svelte`           | create | The users: create, invite, block, unblock, mark, and the link to an allowlist                                                       |
| `apps/deck/src/routes/(dashboard)/admin/users/[user]/+page.svelte`    | create | One user and their allowlist                                                                                                        |
| `apps/deck/src/routes/(dashboard)/admin/workspaces/+page.svelte`      | create | Every workspace, with links to its members and its plugins                                                                          |
| `apps/deck/src/routes/(dashboard)/admin/plugins/+page.svelte`         | create | Every loaded plugin, and the workspaces that enable each one                                                                        |
| `apps/deck/src/routes/(dashboard)/w/[workspace]/plugins/+page.svelte` | create | The plugins in use and the plugins to turn on, the switch of each, and the state of the settings of each plugin in use              |
| `apps/deck/src/lib/api/{users,enablements}.ts`                        | create | The routes of `spec.md` section 4.3                                                                                                 |
| `apps/deck/src/lib/state/plugins.svelte.ts`                           | change | The entries of the plugins of the acting workspace, from `/workspaces/{id}/plugins`                                                 |
| `apps/deck/src/lib/navigation/breadcrumbs.ts`                         | change | Names a plugin and a workspace from the page that loaded them, and names `/admin/plugins`                                           |
| `apps/deck/src/routes/(dashboard)/plugins/+page.svelte`               | delete | `PLUGACC-FR-036` keeps every list of plugins inside a workspace                                                                     |
| `libs/api-client/src/problem.ts`                                      | change | `PROBLEM_TYPE.administratorLast`                                                                                                    |
| `apps/deck/src/lib/components/layout/Sidebar.svelte`                  | change | Names the plugins of the acting workspace alone, links the page of its plugins, and links an administrator to the pages of `/admin` |

The pages under `/admin` render for an administrator alone. `GET /auth/sessions/self`
already answers the person of the session, and gains `is_administrator` for that test.
The hub still guards each route, so a hidden link is a convenience.

The page of the plugins of a workspace holds two lists, which realizes
`PLUGACC-FR-036`.

- **In use** names every plugin that the workspace enables, from the list of the
  enablements, for every member. A row of a plugin that declares settings shows whether
  a required field holds no value, and links the settings page of the plugin.
- **To turn on** names each plugin of `GET /plugins` that the workspace does not enable.
  It shows for a person who holds `plugins.write` alone.

A manager switches a plugin of their allowlist on or off, and an administrator switches
any plugin, which realizes `PLUGACC-FR-024`. A manager switches off an enabled plugin
that their allowlist does not hold, and cannot switch it on again.

An administrator who is no member of the workspace reads both lists with no state of
the settings and no link to them. `PLUGACC-INV-002` closes the settings of the
workspace to them.

The deck holds no list of plugins outside a workspace for a person who is no
administrator. The sidebar links the page of the plugins of the acting workspace in
place of the page `/plugins`, which goes.

The page `/admin/plugins` names every plugin of `GET /plugins`, with its version and its
capabilities, and the workspaces that enable it, which realizes `PLUGACC-FR-037`. The
deck reads the workspaces from `plugin_ids` in the answer of `GET /workspaces?scope=all`,
so the page needs no new route. It renders for an administrator alone, as every page
under `/admin` does.

The sidebar, the breadcrumbs, and the pages of a plugin read the entry of each plugin
from the list of the enablements of the acting workspace, as `PLUGACC-DD-009` gives,
not from `GET /plugins`. A member reaches every enabled plugin whatever their allowlist
holds, which realizes `PLUGACC-FR-017` and `PLUGACC-FR-025`.

An administrator in a workspace that they are not a member of sees no page of a plugin
in the sidebar, and the pages of the workspace say that they manage it as an
administrator, which realizes `PLUGACC-FR-033`. The deck reads the membership from the
list of `GET /workspaces`, and the name of the workspace from the read of
`GET /workspaces/{id}`, so the header and the breadcrumbs name it.

The form of a new user lists every loaded plugin, and the administrator picks the
allowlist there. The picker is disabled while the form marks an administrator, and the
page of an administrator shows the allowlist disabled, with a note that an
administrator reaches every plugin, which realizes `PLUGACC-FR-035`. The form sends `allowed_plugins` with the record, which realizes
`PLUGACC-FR-032`. The page of one user changes the names, the mark of an administrator, the block, and
the allowlist, which realizes `PLUGACC-FR-034`, `PLUGACC-FR-029`, `PLUGACC-FR-030`,
`PLUGACC-FR-005`, `PLUGACC-FR-006`, and `PLUGACC-FR-008`.

An administrator reaches every action of `PLUGACC-FR-023` from the pages of `/admin`,
and the members and the plugins of any workspace through the pages of `/w/{id}`, which
admit an administrator for those two pages as `PLUGACC-DD-003` gives. The address of
an invitation shows one time, with a control that copies it.

## Retired identifiers

| ID             | Retired    | Reason                                                                                                                   |
| -------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------ |
| PLUGACC-DD-007 | 2026-10-04 | The owner postponed the menu of each chat (`PLUGACC-FR-031`, `PLUGACC-NFR-002`). Its later design takes new identifiers. |
| PLUGACC-DD-008 | 2026-10-04 | The owner postponed the menu of each chat (`PLUGACC-FR-031`, `PLUGACC-NFR-002`). Its later design takes new identifiers. |
