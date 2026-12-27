# plugin-udev

GPU device access for OpenCharly — the `charly udev` command.

The plugin serves the `udev` word of the method table: the udev-rule manager for the host's GPU
devices (`generate` / `install` / `remove` / `status`). It is a Go module at the repository root,
`github.com/opencharly/plugin-udev`, and its command definition is `#UdevSubcommand` in
`schema/udev.cue`.

## What it provides

| Word | Surface |
|---|---|
| `subcommand:udev` | the `charly udev` command — `generate`, `install`, `remove`, `status` |

## How to use it

```bash
charly udev generate     # print the 99-charly-container-access rules
charly udev install      # install the rules (sudo)
charly udev remove       # remove the rules (sudo)
charly udev status       # report GPU devices + rule status
```

`generate` and `status` are GPU-less and safe to run anywhere.

## Layout

- `plugin.go` — `NewMeta()` / `NewServer()`, and `Run` through `sdk.ServeCommandTable`.
- `command.go` — the four rows and the udev rule content.
- `schema/udev.cue` — `#UdevSubcommand` (D-CLI-8).
- `cmd/serve/main.go` — the out-of-process entry.
- `charly.yml` — the plugin candy at the repository root.
