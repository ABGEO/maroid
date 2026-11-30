---
id: NAVGRP
title: The navigation groups of a plugin
type: spec
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [UI, ARC, PLG, BLD, GO, TST, SPC]
requirements: features/navgrp/requirements.md
---

# Specification: The navigation groups of a plugin

## 1. Summary

`UIRoute` gains `Children`. A route with children is a navigation group: it has a
label and no path, and folds the navigation entries it holds. The hub refuses a
group with a path, an empty group, a nested group, and a path that two entries
repeat. The deck places each entry with its group in the navigation, the trail, the
not-found page, and the plugin detail page. `ADR-0032` changes `UI-005`.

## 2. Coverage

| Requirement      | Where this specification realizes it                           |
| ---------------- | -------------------------------------------------------------- |
| `NAVGRP-FR-001`  | Section 4.3, `NAVGRP-DD-001`, `NAVGRP-SC-001`, `NAVGRP-SC-003` |
| `NAVGRP-FR-002`  | Section 4.3, `NAVGRP-SC-001`, `NAVGRP-SC-009`                  |
| `NAVGRP-FR-003`  | Section 4.3, `NAVGRP-DD-007`, `NAVGRP-SC-002`, `NAVGRP-SC-015` |
| `NAVGRP-FR-004`  | Section 4.3, `NAVGRP-DD-001`, `NAVGRP-DD-008`, `NAVGRP-SC-008` |
| `NAVGRP-FR-005`  | Section 4.5, `NAVGRP-SC-004`                                   |
| `NAVGRP-FR-006`  | Section 4.5, `NAVGRP-SC-005`                                   |
| `NAVGRP-FR-007`  | Section 4.5, `NAVGRP-SC-006`                                   |
| `NAVGRP-FR-008`  | Section 4.5, `NAVGRP-DD-004`, `NAVGRP-SC-007`                  |
| `NAVGRP-FR-009`  | Section 4.4, `NAVGRP-SC-009`                                   |
| `NAVGRP-FR-010`  | Section 4.4, `NAVGRP-DD-005`, `NAVGRP-SC-010`                  |
| `NAVGRP-FR-011`  | Section 4.4, `NAVGRP-SC-009`, `NAVGRP-SC-010`                  |
| `NAVGRP-FR-012`  | Section 4.4, `NAVGRP-SC-011`                                   |
| `NAVGRP-FR-013`  | Section 4.4, `NAVGRP-DD-006`, `NAVGRP-SC-012`                  |
| `NAVGRP-FR-014`  | Section 4.4, `NAVGRP-SC-013`                                   |
| `NAVGRP-FR-015`  | Section 4.4, `NAVGRP-DD-007`, `NAVGRP-SC-014`                  |
| `NAVGRP-INV-001` | Section 4.5, `NAVGRP-DD-004`, `NAVGRP-SC-007`                  |

## 3. Guideline compliance

| Rule                 | Guideline     | How this specification obeys it                                                                                |
| -------------------- | ------------- | -------------------------------------------------------------------------------------------------------------- |
| `UI-005`             | Web UI        | `ADR-0032` changes it. Section 4.3 gives the new contract.                                                     |
| `UI-006`             | Web UI        | A remote declares nothing new. The navigation comes from the Go manifest alone.                                |
| `PLG-005`            | Plugin model  | The group is a field of `UIManifest`. No new interface, no new registrar.                                      |
| `PLG-004`            | Plugin model  | `APIVersion` stays `v1`. `NAVGRP-DD-008`.                                                                      |
| `ARC-008`            | Architecture  | `UIRegistrar` checks every manifest with one rule. No rule names a plugin.                                     |
| `GO-003`, `GO-004`   | Go style      | `IsGroup` carries a documentation comment. Each refusal wraps an error of `errs` with the plugin and the item. |
| `GO-005`, `GO-008`   | Go style      | The four new errors live in `apps/hub/internal/domain/errs`.                                                   |
| `SPC-002`            | Specification | The feature changes the body of an existing route. The component `UIManifest` of `pcap/api.yaml` changes.      |
| `BLD-001`, `BLD-004` | Build         | Section 7 lints the hub and the deck, then builds and loads every plugin of both repositories.                 |
| `TST-004`            | Testing       | The deck has no test runner. Every deck scenario is manual.                                                    |

## 4. Design

### 4.1 Components

| Path                                                                                     | Action | Holds                                                                                                                            |
| ---------------------------------------------------------------------------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------- |
| `specs/adr/a-plugin-groups-its-navigation-entries.md`                                    | create | `ADR-0032`.                                                                                                                      |
| `specs/guidelines/web-ui.md`                                                             | change | `UI-005` as `ADR-0032` gives it.                                                                                                 |
| `specs/guidelines/glossary.md`                                                           | change | `GLO-navigation-group`.                                                                                                          |
| `specs/features/pcap/api.yaml`                                                           | change | The items of `UIManifest.routes`: `label` required, `path` and `children` optional.                                              |
| `libs/pluginapi/ui.go`                                                                   | change | `UIRoute.Children []UIRoute`, `json:"children,omitempty"`. `path` gains `omitempty`. `func (r UIRoute) IsGroup() bool`.          |
| `libs/pluginapi/ui_test.go`                                                              | create | `NAVGRP-SC-001`, `NAVGRP-SC-002`.                                                                                                |
| `apps/hub/internal/domain/errs/errs.go`                                                  | change | `ErrUIGroupWithPath`, `ErrEmptyUIGroup`, `ErrNestedUIGroup`, `ErrDuplicateUIRoute`.                                              |
| `apps/hub/internal/plugin/registrar/ui.go`                                               | change | `Register` checks each group, each entry, and the paths of every entry. Section 4.5.                                             |
| `apps/hub/internal/plugin/registrar/ui_test.go`                                          | change | `NAVGRP-SC-003` to `NAVGRP-SC-007`.                                                                                              |
| `apps/deck/src/lib/api/types.ts`                                                         | change | `UIEntry{path, label}`, `UIGroup{label, children: UIEntry[]}`, `UIRoute = UIEntry \| UIGroup`.                                   |
| `apps/deck/src/lib/api/index.ts`                                                         | change | Exports `UIEntry` and `UIGroup`.                                                                                                 |
| `apps/deck/src/lib/plugins/navigation.ts`                                                | create | `isGroup(route): route is UIGroup`. `entriesOf(manifest): PlacedEntry[]`. `PlacedEntry{entry: UIEntry, group: UIGroup \| null}`. |
| `apps/deck/src/lib/components/layout/Sidebar.svelte`                                     | change | A group renders as a nested fold. Section 4.4.                                                                                   |
| `apps/deck/src/lib/navigation/breadcrumbs.ts`                                            | change | `routeCrumbs` reads `entriesOf` and adds the crumb of a group. Section 4.4.                                                      |
| `apps/deck/src/routes/(dashboard)/w/[workspace]/plugins/[plugin]/[...path]/+page.svelte` | change | `firstEntry` is the first item of `entriesOf`.                                                                                   |
| `apps/deck/src/lib/components/plugins/CapabilityPanel.svelte`                            | change | The table of `ui` reads `entriesOf`, with a column "Group" when the plugin declares a group.                                     |

### 4.2 Data model

This feature adds no table.

### 4.3 Declarations

**The navigation contract.** `ADR-0032` gives it.

| Element                   | Rule                                                                                                | Realizes        |
| ------------------------- | --------------------------------------------------------------------------------------------------- | --------------- |
| `UIManifest.Routes`       | Lists navigation entries and navigation groups, in the order of the navigation.                     | `NAVGRP-FR-002` |
| A navigation entry        | `UIRoute{Path, Label}`. `Children` is nil. The rules of `PLROUTE-FR-008` and `PLGINFO-FR-012` stay. | `NAVGRP-FR-003` |
| A navigation group        | `UIRoute{Label, Children}`. `IsGroup` answers true when `Children` is not nil. `Path` is empty.     | `NAVGRP-FR-001` |
| A child of a group        | A navigation entry. Its `Children` is nil.                                                          | `NAVGRP-FR-006` |
| The wire form of an entry | `{"path":"/map","label":"Map"}`, as before this feature.                                            | `NAVGRP-FR-003` |
| The wire form of a group  | `{"label":"Records","children":[{"path":"/data","label":"Data"}]}`. No `path` key.                  | `NAVGRP-FR-001` |

An author declares a group in Go as:

```go
Routes: []pluginapi.UIRoute{
	{Label: "Records", Children: []pluginapi.UIRoute{
		{Path: "/data", Label: "Data"},
		{Path: "/history", Label: "History"},
	}},
	{Path: "/map", Label: "Map"},
},
```

### 4.4 The deck

`entriesOf` answers every navigation entry in the order of the navigation, each with
the group that holds it or null. Every reader below takes the entries from it.

| Place                  | Behavior                                                                                                                                                                                                                    | Realizes                         |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------- |
| The fold of the plugin | Lists each item of `routes` in order. An entry is a link. A group is a nested `<details>` whose `<summary>` holds the label, and whose list holds the links of its children.                                                | `NAVGRP-FR-002`, `NAVGRP-FR-009` |
| The active entry       | `activeEntry` of `PLROUTE` runs over the paths of every item of `entriesOf`.                                                                                                                                                | `NAVGRP-FR-010`                  |
| The open state         | The fold of the plugin is open when the plugin holds the active entry. A group is open when one of its children is the active entry. A click on a `<summary>` folds the group in the browser, with no navigation.           | `NAVGRP-FR-011`, `NAVGRP-FR-012` |
| The trail              | Before the first crumb that a group positions, the trail adds a crumb with the label of the group and no `href`. The entry that the address matches exactly positions the page even when the page title replaces its crumb. | `NAVGRP-FR-013`                  |
| The not-found page     | Links to `entriesOf(manifest)[0].entry`. No entry, no link.                                                                                                                                                                 | `NAVGRP-FR-014`                  |
| The plugin detail page | The table of `ui` lists every item of `entriesOf`: Page, Group, Path. The column "Group" shows only when one entry has a group.                                                                                             | `NAVGRP-FR-015`, `NAVGRP-FR-003` |

The trail of `/history/rounds/<id>` in a Pulse that groups "Data" and "History" as
"Records" reads: the workspace, Pulse, Records, History, and the page title.

### 4.5 Errors

`UIRegistrar.Register` checks the manifest before it registers it. The first failure
stops the start of the hub, as for every registrar error.

| Condition                                                                 | Error                                                                                      | Realizes                          |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | --------------------------------- |
| A group has a path.                                                       | `fmt.Errorf("checking the group %s of plugin %s: %w", label, id, errs.ErrUIGroupWithPath)` | `NAVGRP-FR-007`                   |
| A group holds no child. `Children` is an empty slice, not nil.            | `fmt.Errorf("checking the group %s of plugin %s: %w", label, id, errs.ErrEmptyUIGroup)`    | `NAVGRP-FR-005`                   |
| A child of a group is a group.                                            | `fmt.Errorf("checking the group %s of plugin %s: %w", label, id, errs.ErrNestedUIGroup)`   | `NAVGRP-FR-006`                   |
| Two entries, in a group or not, have one path.                            | `fmt.Errorf("checking the route %s of plugin %s: %w", path, id, errs.ErrDuplicateUIRoute)` | `NAVGRP-FR-008`, `NAVGRP-INV-001` |
| An entry, in a group or not, breaks `PLROUTE-FR-008` or `PLGINFO-FR-012`. | The error of today, with the same message.                                                 | `NAVGRP-FR-003`                   |

The messages of the errors:

| Error                 | Message                                                   |
| --------------------- | --------------------------------------------------------- |
| `ErrUIGroupWithPath`  | `ui manifest: navigation group with a path`               |
| `ErrEmptyUIGroup`     | `ui manifest: navigation group with no entry`             |
| `ErrNestedUIGroup`    | `ui manifest: navigation group inside a navigation group` |
| `ErrDuplicateUIRoute` | `ui manifest: two navigation entries with one path`       |

## 5. Design decisions

### `NAVGRP-DD-001`

**Realizes:** `NAVGRP-FR-001`, `NAVGRP-FR-004`
**Decision:** `UIRoute` gains `Children []UIRoute`. A group is a `UIRoute` with children and no path.
**Rationale:** The owner chose the additive field. Every plugin of both repositories compiles with no change to its source.
**Alternatives:** A separate `UIGroup` type in a list of an interface type. The types are stricter, and every plugin of both repositories changes in one step.

### `NAVGRP-DD-002`

**Realizes:** `NAVGRP-FR-001`, `NAVGRP-FR-005`
**Decision:** `IsGroup` answers true when `Children` is not nil. An empty, non-nil slice is an empty group, and the hub refuses it.
**Rationale:** An author who writes `Children: []pluginapi.UIRoute{}` means a group. A route with no path and nil children stays an entry at the root, which `PLGINFO-FR-012` refuses.
**Alternatives:** `len(Children) > 0`. An empty group then reads as an entry at the root, and the error names the wrong defect.

### `NAVGRP-DD-003`

**Realizes:** `NAVGRP-FR-005`, `NAVGRP-FR-006`, `NAVGRP-FR-007`
**Decision:** The registrar refuses each defect of a group with an error of its own, and names the label of the group.
**Rationale:** The author reads the defect at the first start of the hub, as for `PLROUTE-FR-008`.
**Alternatives:** One error for every defect of a group. The author then reads the manifest to find which rule broke.

### `NAVGRP-DD-004`

**Realizes:** `NAVGRP-FR-008`, `NAVGRP-INV-001`
**Decision:** The registrar compares the paths of every entry after it trims the slashes at both ends.
**Rationale:** The deck trims the leading slash when it builds an address, so `/data` and `data/` open one page.
**Alternatives:** A comparison of the raw path. `/data` and `data` then pass, and two entries open one page.

### `NAVGRP-DD-005`

**Realizes:** `NAVGRP-FR-010`, `NAVGRP-FR-013`, `NAVGRP-FR-014`, `NAVGRP-FR-015`
**Decision:** One function, `entriesOf`, flattens the navigation of a plugin into the entries and their groups. The navigation, the trail, the not-found page, and the detail page read it.
**Rationale:** Four readers of one manifest follow one order and one rule for the group of an entry.
**Alternatives:** Each reader walks `routes`. Four copies of the walk drift apart.

### `NAVGRP-DD-006`

**Realizes:** `NAVGRP-FR-013`
**Decision:** The crumb of a group has no `href`, and comes before the first crumb that an entry of the group positions. The exact entry positions the page when the page title replaces its crumb.
**Rationale:** The owner chose a crumb with no link. A page title, "Data" renamed by the page for example, still sits in its group.
**Alternatives:** No crumb for a group. The trail and the navigation then show two paths to one page.

### `NAVGRP-DD-007`

**Realizes:** `NAVGRP-FR-003`, `NAVGRP-FR-015`
**Decision:** The detail page shows the column "Group" only when one entry of the plugin sits in a group.
**Rationale:** A plugin with no group keeps the table of today.
**Alternatives:** The column on every plugin, empty for a plugin with no group. It changes ten plugins that declare no group.

### `NAVGRP-DD-008`

**Realizes:** `NAVGRP-FR-004`
**Decision:** `pluginapi.APIVersion` stays `v1`.
**Rationale:** The change adds a field. The loader of the hub already refuses a plugin that another source of `pluginapi` built, so a rebuild is the only cost (`BLD-002`, `BLD-004`).
**Alternatives:** `v2`. Every plugin of both repositories then changes its metadata for no new protection.

## 6. Scenarios

A manual scenario runs against `pnpm hub:serve` and `pnpm deck:dev`, in workspace H
with Pulse and Jasmine enabled. For the scenarios `NAVGRP-SC-009` to `NAVGRP-SC-014`,
a local change to the manifest of Pulse declares "Records" with "Data" and "History",
then "Map", then "Setup" with "Check-ins" and "Questions", then the other entries.
The change is reverted after the check.

### `NAVGRP-SC-001`

**Verifies:** `NAVGRP-FR-001`, `NAVGRP-FR-002`
**Layer:** unit

**Given** a manifest with the group "Records" of "Data" and "History", then the entry "Map".
**When** the test encodes it as JSON.
**Then** the routes read `[{"label":"Records","children":[{"path":"/data","label":"Data"},{"path":"/history","label":"History"}]},{"path":"/map","label":"Map"}]`, and `IsGroup` answers true for "Records" alone.

### `NAVGRP-SC-002`

**Verifies:** `NAVGRP-FR-003`
**Layer:** unit

**Given** the entry `{Path: "/map", Label: "Map"}`.
**When** the test encodes it as JSON.
**Then** the text is `{"path":"/map","label":"Map"}`.

### `NAVGRP-SC-003`

**Verifies:** `NAVGRP-FR-001`
**Layer:** integration

**Given** a plugin with the group "Records" of one entry, and the entry "Map".
**When** `UIRegistrar.Register` runs.
**Then** it registers, and the registry holds the group and the entry in the order of the declaration.

### `NAVGRP-SC-004`

**Verifies:** `NAVGRP-FR-005`
**Layer:** integration

**Given** a plugin with the group "Records" whose `Children` is an empty slice.
**When** `UIRegistrar.Register` runs.
**Then** the error wraps `errs.ErrEmptyUIGroup` and names "Records". The registry holds no manifest for the plugin.

### `NAVGRP-SC-005`

**Verifies:** `NAVGRP-FR-006`
**Layer:** integration

**Given** a plugin with the group "Records" that holds the group "Old" of the entry `/archive`.
**When** `UIRegistrar.Register` runs.
**Then** the error wraps `errs.ErrNestedUIGroup` and names "Records". The registry holds no manifest for the plugin.

### `NAVGRP-SC-006`

**Verifies:** `NAVGRP-FR-007`
**Layer:** integration

**Given** a plugin with the group "Records" at the path `/records`, of the entry `/data`.
**When** `UIRegistrar.Register` runs.
**Then** the error wraps `errs.ErrUIGroupWithPath` and names "Records". The registry holds no manifest for the plugin.

### `NAVGRP-SC-007`

**Verifies:** `NAVGRP-FR-008`, `NAVGRP-INV-001`
**Layer:** integration

**Given** three plugins. The first holds `/data` in "Records" and in "Setup". The second holds `/data` in "Records" and `data/` outside a group. The third holds `/data` in "Records" and `/map` outside a group.
**When** `UIRegistrar.Register` runs for each.
**Then** the first two answer an error that wraps `errs.ErrDuplicateUIRoute`. The third registers.

### `NAVGRP-SC-008`

**Verifies:** `NAVGRP-FR-004`
**Layer:** manual

**Given** the change of this feature, and no change to the source of a plugin.
**When** the owner builds every plugin of this repository and of `maroid-plugins`, then starts the hub.
**Then** every build passes, and the hub loads every plugin.

### `NAVGRP-SC-009`

**Verifies:** `NAVGRP-FR-002`, `NAVGRP-FR-009`, `NAVGRP-FR-011`
**Layer:** manual

**Given** the local manifest of Pulse.
**When** the owner opens `/data` of Pulse.
**Then** the fold of Pulse lists Records, Map, Setup, and the other entries, in that order. "Records" is open with "Data" active. "Setup" is closed.

### `NAVGRP-SC-010`

**Verifies:** `NAVGRP-FR-010`, `NAVGRP-FR-011`
**Layer:** manual

**Given** the local manifest of Pulse.
**When** the owner opens a round at `/history/rounds/<id>`, then `/map`.
**Then** at the round, "History" is active in the open "Records". At `/map`, "Map" is active and every group is closed.

### `NAVGRP-SC-011`

**Verifies:** `NAVGRP-FR-012`
**Layer:** manual

**Given** the page `/map` of Pulse.
**When** the owner clicks "Setup", then clicks it again.
**Then** "Setup" opens, then closes. The address stays `/map`.

### `NAVGRP-SC-012`

**Verifies:** `NAVGRP-FR-013`
**Layer:** manual

**Given** the local manifest of Pulse.
**When** the owner opens `/data`, then a round at `/history/rounds/<id>`, then `/map`.
**Then** the trails read "Pulse / Records / Data", "Pulse / Records / History / <title>", and "Pulse / Map". "Records" has no link. "History" links to `/history`.

### `NAVGRP-SC-013`

**Verifies:** `NAVGRP-FR-014`
**Layer:** manual

**Given** the local manifest of Pulse.
**When** the owner opens `/nowhere` of Pulse.
**Then** the not-found page links to "Data".

### `NAVGRP-SC-014`

**Verifies:** `NAVGRP-FR-015`
**Layer:** manual

**Given** the local manifest of Pulse.
**When** the owner opens the detail page of Pulse.
**Then** the table of the UI shows the column "Group". The row of "Data" shows "Records". The row of "Map" shows no group.

### `NAVGRP-SC-015`

**Verifies:** `NAVGRP-FR-003`
**Layer:** manual

**Given** Jasmine, which declares no group.
**When** the owner opens the plant page of `P003`, then the detail page of Jasmine.
**Then** the navigation lists the four entries of Jasmine with "Plants" active. The trail reads "Jasmine / Plants / <title>". The table of the UI has no column "Group".

## 7. Build plan

| #   | Step                                                                                                                                                   | Realizes                                             | Done |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------- | ---- |
| 1   | Propose `ADR-0032`. Change `UI-005`, the glossary, and `pcap/api.yaml`.                                                                                | `NAVGRP-FR-001`, `NAVGRP-FR-005` to `NAVGRP-FR-008`  | [x]  |
| 2   | `libs/pluginapi`: `Children`, `IsGroup`, `NAVGRP-SC-001`, `NAVGRP-SC-002`. `cd libs/pluginapi && golangci-lint run ./...`.                             | `NAVGRP-FR-001` to `NAVGRP-FR-004`                   | [x]  |
| 3   | The hub: the four errors, the checks, `NAVGRP-SC-003` to `NAVGRP-SC-007`. `cd apps/hub && golangci-lint run ./...`, `go build ./apps/hub/...`.         | `NAVGRP-FR-005` to `NAVGRP-FR-008`, `NAVGRP-INV-001` | [x]  |
| 4   | The deck: the types, `navigation.ts`, the navigation, the trail, the not-found page, the detail page. `pnpm --filter @maroid/deck lint`, then `check`. | `NAVGRP-FR-009` to `NAVGRP-FR-015`                   | [x]  |
| 5   | Build every plugin of both repositories, and start the hub. `NAVGRP-SC-008`.                                                                           | `NAVGRP-FR-004`                                      | [x]  |
| 6   | The manual scenarios, with the local manifest of Pulse. Revert it after.                                                                               | Every manual scenario                                | [x]  |

## 8. Out of scope for this specification

This specification postpones no requirement. The groups of each plugin follow in a
change of their own.

## Retired identifiers

This file has no retired identifier.
