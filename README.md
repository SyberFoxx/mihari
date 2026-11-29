# repos

One screen for every git repository on this machine. Read-only by design: it
shows branches, pending changes, history and activity, and it never stages,
commits, pushes or resets anything.

```
╭─ repos ──────────────────────────────────────────────╮╭─ downlink · Summary ──────────────────────────────╮
│ Proyectos                                            ││ 1 Summary  2 Changes  3 History  4 Branches       │
│ ▸ downlink      main    ↑3↓0   2●  ▂▄▆█▆▃▂▁          ││                                                   │
│   mh-overlay    main    —      ·   ▁▁▂▁▁▁▁▁          ││ main  ·  ↑3 ahead                                │
│   GERA-LINK     main    —      ·   ▂▂▁▁▂▁▁▁          ││ path        ~/Proyectos/downlink                  │
│ ~                                                    ││ upstream    origin/main                           │
│   gamehost      feat/…  —      ·   ▃▅▂▇▆▂▁▁          ││ last        1d ago · feat(diseno): el sistema…    │
│ Documentos                                           ││                                                   │
│   novela-repo   main    —      ·   ██▇▆▅▆▇█          ││ activity · last 12 weeks · peak 9 commits         │
╰──────────────────────────────────────────────────────╯│       ▂▄▆█▆▃▂▁                                   │
                                                        │ heatmap · last 84 days                            │
                                                        │  ░▒▓█▓▒░░░▒▓                                      │
╰──────────────────────────────────────────────────────╯
 ↑↓ repo · 1-4 tabs · J/K file · ctrl+d/u scroll · r rescan · q quit
```

## Look and feel

Five palettes ship with the binary — `starlight`, `catppuccin`, `tokyonight`,
`gruvbox` and `nord` — and `t` cycles through them, saving the choice to the
config. The focused pane gets a gradient border in the palette's accent pair.

Nerd Font glyphs are used for the summary labels. `icons` is `auto` by
default: the panel asks fontconfig whether a Nerd Font is installed and falls
back to plain text when it is not, so a stock terminal never shows boxes.

The activity view is a **braille area chart** (2x4 sub-cells per character,
52 weeks) next to a **365-day contribution calendar**, both built from the
same one-year `git log` call.

## What it shows

- **Summary** — branch, upstream, ahead/behind, last commit, a 52-week
  braille chart, a 365-day contribution calendar, a this-week gauge and a
  stacked bar showing the weight of every kind of pending change.
- **Changes** — every changed file with its status and `+/-` counts, plus the
  unified diff of the selected file.
- **History** — the last 40 commits with author and relative date.
- **Branches** — every local branch, its upstream, its last commit.

## Install

```sh
make install          # builds and copies to ~/.local/bin/repos
repos                 # draw the panel
repos --once          # plain snapshot, no TUI (useful for scripts)
repos --json          # the same snapshot as JSON
```

Requires Go 1.24+ to build. The binary has no runtime dependencies beyond
`git`.

## Configuration

Written on first run to `~/.config/repos/config.json`:

```json
{
  "roots": ["/home/you"],
  "ignore": ["node_modules", ".cache", ".local", "target", "dist", "vendor"],
  "theme": "starlight",
  "icons": "auto"
}
```

Add a directory to `roots` to scan it too, for example an external drive. Any
directory name in `ignore` is never entered, so a package cache full of
`.git` files cannot slow the scan down.

A directory is reported when it contains `.git` as a directory **or** as a
file, so worktrees and submodule checkouts are found too. A repository is
never descended into, so a vendored checkout inside another repository is
counted once.

## Why read-only

The panel answers "what is happening in my repositories". It does not answer
"change something". Every write operation in git has a failure mode that is
silent and destructive — a `reset --hard`, a stray `checkout --`, a force
push — and a bug in this tool would be a bug over your own work.

For the surgery, use a tool that is battle-tested: `lazygit`, `gita` or plain
`git`. This panel composes with them instead of reimplementing them.

## Tests

```sh
go test ./...
```

Discovery and the `git status --porcelain=v2` parser are covered; they are the
two places where a silent mistake would misreport your repositories.
