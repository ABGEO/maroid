# Contributing

Bug reports and proposals go in [issues](https://github.com/abgeo/maroid/issues).
Open an issue before a pull request for a new plugin or a new feature.

## The process

The code comes from the documents in [`specs/`](../specs/README.md). Read that guide
first.

| Lane      | For                                                                                         | Start with                                                    |
| --------- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------- |
| Full lane | A new plugin, a new feature, a change a user can see, a change to a hub and plugin contract | `requirements.md`, then `spec.md`, in `specs/features/<key>/` |
| Fast lane | A defect, a refactor that keeps the behavior, a dependency update                           | The identifier that the change restores                       |

If no statement in `specs/` covers the change, the fast lane is not correct.

Before you write code, read the guideline that governs the work.
[`specs/guidelines/README.md`](../specs/guidelines/README.md) indexes them. The prefix of
a rule names its file: `PLG-004` is in `plugin-model.md`.

## Setup

The [README](../README.md#run-it) shows how to start the services, the hub, and the
deck.

## Checks

Run the lint and the build of each part that you changed, and of each part that
depends on it. Each must pass.

| You changed         | Run                                                                                    |
| ------------------- | -------------------------------------------------------------------------------------- |
| `plugins/<name>`    | `cd plugins/<name> && golangci-lint run ./...`                                         |
|                     | `CGO_ENABLED=1 go build -buildmode=plugin -o build/plugins/<name>.so ./plugins/<name>` |
| `plugins/<name>/ui` | `pnpm --filter ./plugins/<name>/ui build`, before the `.so`                            |
| `apps/hub`          | `cd apps/hub && golangci-lint run ./...` then `go build ./apps/hub/...`                |
| `apps/deck`         | `pnpm --filter @maroid/deck lint` then `pnpm --filter @maroid/deck check`              |
| `libs/<name>` (Go)  | `cd libs/<name> && golangci-lint run ./...`                                            |
| `libs/pluginapi`    | The above, then build every plugin and check that the hub loads each one.              |

[`build-release.md`](../specs/guidelines/build-release.md) holds the full table.

## Rules that catch a newcomer

- A plugin never imports `apps/hub` or another plugin. Shared code goes in `libs/`.
- A plugin reaches the database through `pluginapi.PluginDB` and owns one schema.
- A new table carries `user_id` and forced row level security. A repository never
  filters by user.
- A Svelte component uses runes. A plugin UI imports from `@maroid/plugin-sdk`, never
  from `apps/deck`.
- A test cites the identifier of the scenario that it verifies. Production code
  carries no identifier.
- Never change a test to make it pass. Correct the specification.

## Pull request

- The title is the commit message: `<type>(<scope>): <description>`.
  [`git.md`](../specs/guidelines/git.md) holds the types and the scopes. The commit hook
  checks the message with commitlint.
- The pull request merges as one squashed commit.
- Sign off each commit with `git commit -s`. The sign-off certifies the
  [Developer Certificate of Origin](https://developercertificate.org/): you have the
  right to submit the change under the license of the project. To sign off the commits
  of a branch, run `git rebase --signoff main`.
- A document, a comment, and a commit message follow
  [`language.md`](../specs/guidelines/language.md): no em dash, no filler word, active
  voice, short sentences.

By contributing, you agree to license your work under the
[Sustainable Use License 1.0](../LICENSE).
