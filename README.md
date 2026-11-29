<div align="center">

<img src="docs/title.svg" alt="mihari" width="320">

**Every git repository on this machine, on one screen.**

Read-only by design: nothing here stages, commits, pushes or resets.

[![ci](https://github.com/SyberFoxx/mihari/actions/workflows/ci.yml/badge.svg)](https://github.com/SyberFoxx/mihari/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/SyberFoxx/mihari?label=release)](https://github.com/SyberFoxx/mihari/releases/latest)
![go](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white)
![license](https://img.shields.io/badge/license-MIT-2ec4b6)

<img src="docs/screenshot.svg" alt="the panel: the repository list on the left, a summary with a braille chart and a year calendar on the right" width="100%">

</div>

## Why

You have nine repositories, five of them half finished, and no idea which one
you touched last week. `git status` answers for one directory at a time. A file
manager shows folders, not branches.

`mihari` answers the only question worth answering in the morning: **what is
the state of everything, right now, and where should I put today.**

It reports. The surgery stays in `lazygit`, `gita` or plain `git`.

## Five tabs

| Tab | What it shows |
|---|---|
| **Summary** | branch, upstream, ahead/behind, last tag and how far you are past it, a 52-week braille area chart, a 365-day contribution calendar, a this-week gauge and a stacked bar with the weight of every kind of pending change |
| **Changes** | every changed file with status and `+/-`, and its diff — side by side when the pane is wide, with the real edit underlined |
| **History** | the last 40 commits with author and relative date |
| **Branches** | every local branch, its upstream and its last commit |
| **Readme** | the repository README rendered as markdown, inside the panel |

## Keys

| Key | Action |
|---|---|
| `↑ ↓ j k` | previous / next repository |
| `1`–`5` | Summary · Changes · History · Branches · Readme |
| `tab` / `shift+tab` | cycle tabs |
| `J` `K` | previous / next file |
| `ctrl+d` / `ctrl+u` | scroll the diff or the readme |
| `/` | filter repositories (fuzzy, ranked) |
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

Every release ships a tarball per platform, plus `checksums.txt`:

```sh
curl -L -O https://github.com/SyberFoxx/mihari/releases/latest/download/mihari_v1.0.0_linux_amd64.tar.gz
sha256sum -c checksums.txt --ignore-missing
tar xzf mihari_*.tar.gz && install -Dm755 mihari/mihari ~/.local/bin/mihari
```

If you have a Go toolchain:

```sh
go install github.com/SyberFoxx/mihari@latest
```

Or build it yourself, which is how the released binaries are made:

```sh
git clone https://github.com/SyberFoxx/mihari
cd mihari
make install          # build, inject the version, copy to ~/.local/bin
make dist             # cross-compile every target and write the checksums
```

Go 1.24+ to build. At runtime the only dependency is `git`.

## Other modes

```sh
mihari                    # the panel
mihari --once             # plain table, no TUI
mihari --json             # the same snapshot as JSON
mihari --roots /mnt/x     # scan another directory
mihari --github           # ask gh for the last CI run of each repository
mihari --serve 23234      # serve the panel over SSH on 127.0.0.1:23234
mihari --log ~/.cache/mihari.log
mihari --completions fish > ~/.config/fish/completions/mihari.fish
mihari --snapshot --size 118x34   # one frame of text, for docs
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
  "icons": "auto",
  "github": false
}
```

- `roots` — where to look. Add an external drive here.
- `ignore` — directory names never entered, so a package cache full of `.git`
  files cannot slow the scan down.
- `theme` — `starlight`, `catppuccin`, `tokyonight`, `gruvbox` or `nord`.
- `icons` — `auto` asks fontconfig whether a Nerd Font is installed and falls
  back to plain text, so a stock terminal never shows boxes.
- `github` — adds the last CI run of each repository, read through `gh`.
- `themes` — an array of your own palettes; each one needs `name`, `accent`,
  `accent2`, `dim`, `text`, `ok`, `warn`, `bad`, `selbg` and `selfg` as
  `#rrggbb`, and then it joins the `t` cycle.

Bad settings are reported on stderr instead of falling back in silence.

## Why read-only

Every write in git has a failure mode that is silent and destructive: a
`reset --hard`, a stray `checkout --`, a force push. A bug in a panel you built
yourself, over your own repositories, is not a class of bug worth inviting.

So `mihari` reports, and the surgery stays in a tool that has been reviewed by
people who are not you at two in the morning. The only file it ever writes is
its own configuration.

## The name

見張り — *mihari*, the one who keeps watch. One panel over every repository, and
not a single command that can change one of them.

## Recording

`demo.tape` is a [vhs](https://github.com/charmbracelet/vhs) script that
records the panel. It needs `vhs` and `ttyd`:

```sh
vhs demo.tape        # writes demo.gif
```

The screenshot above is generated from a real frame, without a browser:

```sh
mihari --snapshot --size 118x34 > /tmp/frame.ansi
python3 scripts/ansi2svg.py /tmp/frame.ansi docs/screenshot.svg
```

## Tests

```sh
go test ./...        # and: make race
```

Discovery, the `git status --porcelain=v2` parser, week and day bucketing,
fuzzy ranking, the diff pairing, every chart, every palette, the config round
trip, a real `git init` scan, and the exact width of every rendered line are
covered. CI runs the whole suite twice, once under `-race`, after `gofmt` and
`go vet`.

## License

MIT
