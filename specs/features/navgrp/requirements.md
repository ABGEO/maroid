---
id: NAVGRP
title: The navigation groups of a plugin
type: requirements
status: approved
created: 2026-11-30
updated: 2026-11-30
approved_by: Temuri
approved_on: 2026-11-30
constrained_by: [UI, ARC, PLG, BLD]
---

# Requirements: The navigation groups of a plugin

## 1. Problem

The navigation lists the navigation entries of a plugin in one flat list under the plugin.
Pulse declares nine entries, and Drivvo declares eight:

- A person reads the whole list to find one page.
- Pages that belong together, the pages of the records or the pages of the setup, do not sit together.
- The author of a plugin cannot show which pages belong together.

## 2. Users

| Person                  | Needs                                                              |
| ----------------------- | ------------------------------------------------------------------ |
| A member of a workspace | To find a page of a plugin in a short list of related pages.       |
| The author of a plugin  | To put related navigation entries under one label that folds them. |

## 3. Out of scope

- A navigation group inside a navigation group.
- A navigation group that opens a page.
- An icon for a navigation group.
- A navigation group outside the fold of its plugin in the navigation.
- The open state of a navigation group after a reload of the browser.
- The groups of each plugin. Each plugin adopts navigation groups in a change of its own.

## 4. Definitions

| Term             | Meaning                                                                                                        |
| ---------------- | -------------------------------------------------------------------------------------------------------------- |
| navigation group | A label that the deck lists under the plugin in the navigation, and that folds one or more navigation entries. |

## 5. Functional requirements

### Declaration

### `NAVGRP-FR-001`

A plugin must declare a navigation group with a label and one or more navigation entries.

**Examples:**

- Normal case: Pulse declares the group "Records" with the entries "Data" and "History".
- Limit case: a group holds one entry.

### `NAVGRP-FR-002`

A plugin must declare navigation entries and navigation groups in one list, and the deck must show them in the order of the declaration.

**Why:** A page that belongs to no group, "Preferences" for example, stays at the level of the groups.

**Examples:**

- Normal case: Pulse declares "Records", then "Map", then "Setup". The navigation shows the three in that order.
- Normal case: the entries of a group show in the order that the plugin declares them.

### `NAVGRP-FR-003`

A plugin that declares no navigation group must keep the navigation, the trail, and the plugin detail page that it had before this feature.

**Why:** The plugins of two repositories declare flat entries today. A plugin adopts groups when its author decides.

### `NAVGRP-FR-004`

The author of a plugin that declares no navigation group must not change the source of the plugin for this feature.

**Why:** A rebuild of each plugin is the only cost of the change to the contract.

### Refusals

### `NAVGRP-FR-005`

Maroid must refuse to load a plugin that declares a navigation group with no navigation entry.

**Why:** An empty group folds nothing, and the person opens it for no page.

### `NAVGRP-FR-006`

Maroid must refuse to load a plugin that declares a navigation group inside a navigation group.

### `NAVGRP-FR-007`

Maroid must refuse to load a plugin that declares a navigation group with an address.

**Why:** A group folds its entries. An address would make one click both open a page and fold the group.

### `NAVGRP-FR-008`

Maroid must refuse to load a plugin that declares one path in two navigation entries.

**Why:** Two entries with one path would make the active entry, and its group, depend on the order of the declaration.

**Examples:**

- Unwanted case: the groups "Records" and "Setup" both hold `/data`. The hub does not load the plugin.
- Unwanted case: `/data` sits in "Records" and also outside a group. The hub does not load the plugin.

### The navigation

### `NAVGRP-FR-009`

The deck must show a navigation group inside the fold of its plugin, as one item that folds its navigation entries.

**Example:** the navigation shows Plugins, then Pulse, then Records, then Data.

### `NAVGRP-FR-010`

The deck must choose the active navigation entry from the entries inside every navigation group and the entries outside a group, with one rule for both.

**Examples:**

- Normal case: at `/data`, the entry "Data" in the group "Records" is active.
- Normal case: at `/plants/0199c5e2`, the entry `/plants` in the group "Garden" is active.

### `NAVGRP-FR-011`

The deck must open the navigation group that holds the active navigation entry when a page opens.

**Examples:**

- Normal case: at `/data`, the group "Records" is open, and the group "Setup" is closed.
- Limit case: the active entry sits outside a group. Every group of the plugin is closed.

### `NAVGRP-FR-012`

A person must open or close a navigation group with one click on its label, and the click must not change the page.

### The trail and the pages

### `NAVGRP-FR-013`

The trail of a page under an entry in a navigation group must show the label of the group, with no link, before the entry.

**Why:** The trail and the navigation show one path to the page.

**Examples:**

- Normal case: at `/data`, the trail reads Pulse, Records, Data. "Records" has no link.
- Normal case: at `/plants/0199c5e2`, the trail reads Jasmine, Garden, Plants, and the page title. "Plants" links to `/plants`.
- Limit case: the entry sits outside a group. The trail shows no group.

### `NAVGRP-FR-014`

The not-found page of a plugin must link to the first navigation entry in the order of the navigation.

**Examples:**

- Normal case: the first item is the group "Records", which holds "Data" first. The page links to "Data".
- Normal case: the first item is the entry "Map". The page links to "Map".

### `NAVGRP-FR-015`

The plugin detail page must show the label of the navigation group of each navigation entry that sits in a group.

**Example:** the row of "Data" shows "Records". The row of "Map" shows no group.

## 6. Invariants

### `NAVGRP-INV-001`

One path names at most one navigation entry of a plugin.

**Why:** The active entry and its group must follow from the address alone.

## 7. Constraints from the guidelines

| Rule      | Guideline     | Effect on this feature                                                                                          |
| --------- | ------------- | --------------------------------------------------------------------------------------------------------------- |
| `UI-005`  | Web UI        | The manifest lists the navigation entries. The rule gains the navigation group and its refusals, so it changes. |
| `PLG-005` | Plugin model  | The group is part of the user interface capability. It needs no new capability and no manifest file.            |
| `BLD-004` | Build release | The contract lives in a module that every plugin imports. Every plugin rebuilds, and the hub loads each one.    |
| `ARC-008` | Architecture  | The hub checks the groups of every plugin with one rule. No rule names Pulse.                                   |

## 8. Open questions

| #   | Question                                                         | Owner  | Answer                                          |
| --- | ---------------------------------------------------------------- | ------ | ----------------------------------------------- |
| 1   | The key of the feature.                                          | Temuri | `NAVGRP`.                                       |
| 2   | Where a navigation group sits in the navigation.                 | Temuri | Inside the fold of its plugin. `NAVGRP-FR-009`. |
| 3   | How deep a navigation group nests.                               | Temuri | One level. `NAVGRP-FR-006`.                     |
| 4   | Whether the trail shows the group.                               | Temuri | Yes, with no link. `NAVGRP-FR-013`.             |
| 5   | Whether a plugin may declare one path in two navigation entries. | Temuri | No. `NAVGRP-FR-008`.                            |

## Retired identifiers

This file has no retired identifier.
