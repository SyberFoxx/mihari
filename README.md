<div align="center">

# mihari

**Every git repository on your machine, on one screen.**

Read-only. Five tabs. A braille chart, a year calendar, a command palette,
themes, and a diff you can read side by side.

`mihari` — 見張り, *the one who keeps watch*. One panel over every
repository, and not a single command that can change one of them.

[![ci](https://github.com/SyberFoxx/mihari/actions/workflows/ci.yml/badge.svg)](https://github.com/SyberFoxx/mihari/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/SyberFoxx/mihari?label=release)](https://github.com/SyberFoxx/mihari/releases/latest)
![go](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white)

</div>

```
╭─ mihari ─────────────────────────────────────────────╮╭─ downlink · Summary ──────────────────────────────╮
│ Proyectos                                          ││ 1 Summary  2 Changes  3 History  4 Branches  5 …  │
│ ▸ downlink   main   ↑3↓0  2●  ▁▁▁▁█▃▁▁▁▁▅           ││                                                   │
│   mh-overlay main   ok    ·   ▁▁▁▁▁▁▁▁▁█▁           ││ main  ·  ↑3 ahead                                 │
│   nerea      main   ok    ·   ▁▁▁▁▁▁▁▁▁▁█           ││ path        ~/Proyectos/downlink                  │
│ ~                                                  ││ upstream    origin/main                           │
│   gamehost   feat/… ok    ·   ▁▁▁▁▁▁▁█▂▃▁           ││ last        1d ago · feat(diseno): el sistema…    │
│ Documentos                                         ││                                                   │
│   novela     main   ok    ·   ▁▁▁▁▁▁▁▁▁▂▁           ││ activity · 71 commits this year · peak 45 a week  │
╰────────────────────────────────────────────────────╯│  this week ▰▰▰▰▰▰▰▱▱▱▱▱▱▱▱▱                        │
                                                     │            ⢸⣿⣿⣧⣠⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿   ⢸⣿⣿⣶⣄    │
                                                     │            ⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿   ⢸⣿⣿⣿⣿⣿   │
                                                     │ Nov  Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov  │
                                                     │ ····································▒······       │
                                                     │ ·································█··░······       │
                                                     ╰───────────────────────────────────────────────────╯
 ↑↓ repo · 1-5 tabs · J/K file · ctrl+d/u scroll · / filter · ctrl+k commands · y copy · t theme · q quit
```

## What it does

`mihari` walks the directories you configure, finds every git repository — a
plain checkout, a worktree or a submodule — and reads it without writing a
single byte.

- **Summary** — branch, upstream, ahead/behind, last commit, a 52-week braille
  area chart, a 365-day contribution calendar, a this-week gauge and a stacked
  bar with the weight of every kind of pending change.
- **Changes** — every changed file with status and `+/-`, and its diff.
  Wide panes get a **side-by-side view** with the real edit underlined.
- **History** — the last 40 commits with author and relative date.
- **Branches** — every local branch, its upstream and its last commit.
- **Readme** — the repository README rendered as markdown, inside the panel.

## Keys

| Key | Action |
|---|---|
| `↑ ↓ j k` | previous / next repository |
| `1`–`5` | Summary · Changes · History · Branches · Readme |
| `tab` / `shift+tab` | cycle tabs |
| `J` `K` | previous / next file |
| `ctrl+d` / `ctrl+u` | scroll the diff or the readme |
| `/` | filter repositories (fuzzy) |
| `ctrl+k` | command palette |
| `y` | copy path, branch or hash to the clipboard |
| `o` | open the repository directory |
| `s` | cycle side-by-side diff: auto · off · on |
| `S` | cycle sort: name · activity · changed · group |
| `w` | toggle auto refresh (every 5 s) |
| `t` | next colour palette (saved to the config) |
| `r` | rescan everything |
| `?` | the key map |
| `q` | quit |
| mouse | wheel scrolls, click selects a repository |

## Install

```sh
git clone https://github.com/SyberFoxx/mira
cd mihari
make install          # builds and copies to ~/.local/bin/mihari
mira
```

Requires Go 1.24+ to build. At runtime the only dependency is `git`.

## Other modes

```sh
mihari                 # the panel
mihari --once           # plain table, no TUI
mihari --json           # the same snapshot as JSON
mihari --roots /mnt/x   # scan another directory
mihari --serve 23234    # serve the panel over SSH on 127.0.0.1:23234
```

```sh
mihari --completions fish > ~/.config/fish/completions/mihari.fish
mihari --log ~/.cache/mihari.log      # diagnostics when something looks wrong
mihari --github                       # ask gh for the last CI run of each repo
```

`--serve` uses its own host key at `~/.config/mihari/ssh_host_ed25519` and binds
to the loopback address unless you give an explicit host. `--github` shells out
to `gh` per repository, so it is opt-in; every failure is silent and simply
leaves the column empty.

## Configuration

Written on first run to `~/.config/mihari/config.json`:

```json
{
  "roots": ["/home/you"],
  "ignore": ["node_modules", ".cache", ".local", "target", "dist", "vendor"],
  "theme": "starlight",
  "icons": "auto"
}
```

- `roots` — where to look. Add an external drive here.
- `ignore` — directory names never entered, so a package cache full of `.git`
  files cannot slow the scan down.
- `theme` — `starlight`, `catppuccin`, `tokyonight`, `gruvbox` or `nord`.
- `icons` — `auto` asks fontconfig whether a Nerd Font is installed and falls
  back to plain text, so a stock terminal never shows boxes.
- `github` — `true` adds the last CI run of each repository, read through `gh`.
- `themes` — an array of your own palettes; each one needs `name`, `accent`,
  `accent2`, `dim`, `text`, `ok`, `warn`, `bad`, `selbg` and `selfg` as
  `#rrggbb`, and then it joins the `t` cycle.

Bad settings are reported on stderr instead of falling back in silence.

## Why read-only

Every write in git has a failure mode that is silent and destructive: a
`reset --hard`, a stray `checkout --`, a force push. A bug in a panel you
built yourself, over your own repositories, is not a class of bug worth
inviting.

So `mihari` reports; the surgery stays in `lazygit`, `gita` or plain `git`. The
only file it ever writes is its own configuration.

## Recording

`demo.tape` is a [vhs](https://github.com/charmbracelet/vhs) script that
records the panel. It needs `vhs` and `ttyd`, then:

```sh
vhs demo.tape        # writes demo.gif
```

## Tests

```sh
go test ./...
```

Discovery, the `git status --porcelain=v2` parser, week and day bucketing,
fuzzy ranking, the diff pairing, every chart, every palette, the config
round trip, a real `git init` scan, and the exact width of every rendered line
are covered. CI runs the whole suite twice, once under `-race`. The layout tests assert that no pane
ever wraps: a single column of drift shows up as a failure, not as a crooked
box.

## License

MIT
