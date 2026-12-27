# AGENTS.md — plugin-udev

Standalone plugin repo owning the `charly udev` command (`subcommand:udev`). The plugin is the
Go module `github.com/opencharly/plugin-udev` at the repository root, and the root `charly.yml` is
its plugin candy: `module:`, `provide:` and the `udev` skill node (D-PLUG-1).

Canonical files:

- `charly.yml` — the `plugin-udev:` plugin candy (`module:`, `provide:`) and the `udev` skill node.
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row of `subcommand:udev`.
- `command.go` — the four command rows (`generate`, `install`, `remove`, `status`) and the rule
  content.
- `schema/udev.cue` — `#UdevSubcommand`, the command's typed definition (D-CLI-8).
- `cmd/serve/main.go` — the out-of-process entry (`transport.Serve`).
- `.agents/skills/udev/SKILL.md` — the `charly udev` reference.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-automation:udev` — the GPU device access rules and the `charly udev` commands.
- `/charly-internals:plugin` — the plugin authoring reference: the plugin candy (`module:`,
  `provide:`), the method table. Load before touching the server or the manifest.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` at the repo root — compile the plugin module.
- `go test ./...` at the repo root — the plugin's Go tests (`schema_test.go`, `command_test.go`, `plugin_test.go`).
- The merge gate is the **org-wide** `charly/pr-validator` (required check `validate / validate`,
  defined in `opencharly/.github`); this repo has **no** per-repo candy gate.

## Modify this repo

- One word `udev`: `provide: {subcommand: {udev: {}}}`. Core reads the command line by
  `#UdevSubcommand` from the plugin's CUE module (D-SCH-10).
- Each row writes to the command's own `Stdout` and `Stderr` (`sdk.Command`), never the process's
  (D-PROTO-10); `install` and `remove` run `sudo tee` / `sudo rm` / `sudo udevadm`.
- `schema/udev.cue` is the typed definition of the command; `command.go` mirrors it in `udevArgs`.

## Landing

- PR-only. Every change lands through a pull request; the org-required `charly/pr-validator`
  validates the diff and body and arms native auto-merge on PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and body, at its
  CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in `opencharly/opencharly` and
  `charly/AGENTS.md` in the charly repo. Do not restate its rules here.
