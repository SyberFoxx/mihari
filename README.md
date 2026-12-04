<div align="center">

<img src="docs/title.svg" alt="mihari" width="320">

**Every git repository on this machine, on one screen.**

Read-only by design: nothing here stages, commits, pushes or resets.

[![ci](https://github.com/SyberFoxx/mihari/actions/workflows/ci.yml/badge.svg)](https://github.com/SyberFoxx/mihari/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/SyberFoxx/mihari?label=release)](https://github.com/SyberFoxx/mihari/releases/latest)
![go](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go&logoColor=white)
![license](https://img.shields.io/badge/license-MIT-2ec4b6)

<img src="demo.gif" alt="the panel in motion: scrolling repositories, the history tab, the timeline, a readme and the command palette" width="100%">

<details>
<summary>Still frame</summary>

<img src="docs/screenshot.svg" alt="the summary tab: repository list, braille chart and a year calendar" width="100%">

</details>

</div>

## Why

You have nine repositories, five of them half finished, and no idea which one
you touched last week. `git status` answers for one directory at a time. A file
manager shows folders, not branches.

`mihari` answers the only question worth answering in the morning: **what is
the state of everything, right now, and where should I put today.**

It reports. The surgery stays in `lazygit`, `gita` or plain `git`.

It opens with a short reveal while the scan counts its roots — any key skips
it — and an empty machine gets a radar and the path of the config instead of a
bare sentence.

## Nine tabs

| Tab | What it shows |
|---|---|
| **Summary** | branch, upstream, ahead/behind, last tag and how far you are past it, a 52-week braille area chart, a 365-day contribution calendar, a this-week gauge and a stacked bar with the weight of every kind of pending change |
| **Changes** | every changed file with status and `+/-`, and its diff — side by side when the pane is wide, with the real edit underlined |
| **History** | the last 40 commits with author and relative date |
| **Branches** | every local branch, its upstream and its last commit — plus the branches that never merged into the trunk and every stash |
| **Graph** | the commit topology of every branch, drawn by `git log --graph` and coloured here — lanes, merges, tags and where each branch sits |
| **Readme** | the repository README rendered as markdown, inside the panel |
| **Tasks** | the work a repository declares in `odd/tasks/*.md`, with the pending count in the tab bar |
| **Timeline** | every repository's recent commits on one axis — the view no single-repo client can offer. `/` searches commit messages across every repository |
| **Pulse** | when you commit, as a 24-hour braille clock with the busiest hour marked; what the repository is made of, by tracked file; and the last 30 days as a sparkline |

## Keys

| Key | Action |
|---|---|
| `↑ ↓ j k` | previous / next repository |
| `enter` / `l` | move into the pane: the arrows scroll what you are reading |
| `esc` / `h` | back to the list |
| `1`–`9` | Summary · Changes · History · Branches · Readme · Tasks · Graph · Timeline · Pulse |
| `tab` / `shift+tab` | cycle tabs |
| `[` / `]` | jump between the two tab groups |
| `J` `K` | previous / next file, commit in History, or branch in Branches |
| `ctrl+d` / `ctrl+u` | scroll half a screen |
| `g` / `G` | top or bottom of the pane |
| `/` | filter repositories (fuzzy, ranked) |
| `ctrl+k` | command palette |
| `ctrl+f` | find everywhere: repository names, recent commit subjects and task lines |
| `y` | copy the path, the branch, or the GitHub link of the selected commit |
| `o` | open the repository, or the selected commit on GitHub |
| `d` | hand this repository to `lazygit` (the only place writes happen) |
| `!` | show only repositories that need a decision |
| `s` | cycle side-by-side diff: auto · off · on |
| `S` | cycle sort: name · activity · changed · group |
| `w` | toggle live refresh (watches `.git` with fsnotify) |
| `t` | palette picker: arrows preview live, `enter` keeps and saves, `esc` restores |
| `r` | rescan everything |
| `ctrl+g` | turn the host view on or off (saved to the config) |
| `ctrl+s` | scope the list: all · local only · github only · failing CI |
| `?` | the key map |
| `q` | quit |
| mouse | wheel scrolls, click selects a repository |

A repository that moved since you last opened it carries a dot, and with the
host view on, its row carries the last pipeline (`✓`, `✗` or `…`). `ctrl+f`
searches repositories, recent commits and `odd/tasks` lines at once; enter
opens the result on the tab that shows it.

The window title carries the count that matters — `mihari · 3 need attention` —
and with live refresh on, a repository that changes under the watcher raises an
OSC 9 notification naming it. Terminals without OSC 9 ignore it silently.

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
mihari --json --full      # ...with branches, stashes and per-file counts
mihari --roots /mnt/x     # scan another directory
mihari --github           # add the host view: open PRs, remote-only branches, and every repo of the account
mihari --fetch            # update remote-tracking refs first, so ahead/behind is real
mihari --serve 23234      # serve the panel over SSH on 127.0.0.1:23234
mihari --log ~/.cache/mihari.log
mihari --completions fish > ~/.config/fish/completions/mihari.fish
mihari --snapshot --size 118x34   # one frame of text, for docs
mihari --dump-theme               # the active palette as JSON, ready to extend
mihari --no-cache                 # ignore the history cache and read everything
```

With `github` enabled, the Branches tab also shows what exists on the host:
the branches that never came down to this machine and every open pull request.
With `github` enabled the list also carries the repositories that exist on the
account and were never cloned here, each with its own card: language, last
push, stars and a link — and when you open one, History, Branches and Readme
are read from the API instead of the disk, so a repository you never cloned
still has commits, branches and its README. `o` opens it, `y` copies the link,
and `d` refuses because there is nothing local to hand to lazygit.

It does not fetch on its own — it compares, so your `.git` is never touched,
and it has an eight second ceiling per repository. `--fetch` is the explicit
exception. An unreachable host, a missing `gh` or a
repository without `origin` is reported in the pane instead of hidden.

`--serve` uses its own host key at `~/.config/mihari/ssh_host_ed25519` and binds
to the loopback address unless you give an explicit host. `--github` shells out
to `gh` per repository, so it is opt-in; every failure is silent and simply
leaves the column empty.

## The tab bar

Nine tabs, grouped in two: what this repository is doing (`Summary`,
`Changes`, `History`, `Branches`) and what surrounds it (`Readme`, `Tasks`,
`Graph`, `Timeline`, `Pulse`). The bar lays itself out to fit the pane — one row if it can, two
if it must, dropping counters and then numbers before it ever clips a tab.

## Configuration

Written on first run to `~/.config/mihari/config.json`:

```json
{
  "roots": ["/home/you"],
  "ignore": ["node_modules", ".cache", ".local", "target", "dist", "vendor"],
  "theme": "starlight",
  "icons": "auto",
  "github": false,
  "motion": false,
  "style": { "border": "auto", "glyphs": "unicode" }
}
```

- `roots` — where to look. Add an external drive here.
- `ignore` — directory names never entered, so a package cache full of `.git`
  files cannot slow the scan down.
- `theme` — `starlight`, `catppuccin`, `tokyonight`, `gruvbox`, `nord`, `sakura` or `tinta`.
- `icons` — `auto` asks fontconfig whether a Nerd Font is installed and falls
  back to plain text, so a stock terminal never shows boxes.
- `motion` — `true` drifts the header gradient, tints the spinner and eases the
  scroll over a few frames. Off by default: with it off the panel repaints on
  events and never on a timer.
- `github` — adds the last CI run of each repository, read through `gh`.
- `themes` — an array of your own palettes; each one needs `name`, `accent`,
  `accent2`, `dim`, `text`, `ok`, `warn`, `bad`, `selbg` and `selfg` as
  `#rrggbb`, and then it joins the `t` cycle.

- `style.border` — `auto`, `rounded`, `heavy`, `double` or `ascii`. With
  `auto` (the default) the palette names its own frame; an explicit value wins.
- `style.glyphs` — `unicode` or `ascii`, for terminals without the block
  characters.

Extra palettes are also read from `~/.config/mihari/themes/*.json`, one palette
per file. A palette can be partial: name the one it extends and change only
what you want. The picker re-reads that directory when it opens, so a palette
saved on disk is there without restarting.

Every repository also wears a hue of its own: a stable rotation of the palette
accent derived from its name. `downlink` keeps its colour across runs, tabs and
themes, which makes the list readable by shape and colour instead of by name
alone.

```json
{
  "name": "mine",
  "extends": "catppuccin",
  "accent": "#ff79c6",
  "selbg": "#2b1e35",
  "border": "heavy"
}
```

A palette can also name its frame: `rounded`, `heavy`, `double` or `ascii`. The
picker previews it with the colours, and overlays sit on a one-cell shadow
derived from the palette, so nothing floats without weight.

`mihari --dump-theme` prints the active palette already shaped like that, so you
can start from what you are looking at.

Bad settings are reported on stderr instead of falling back in silence.

## The history cache

Reading a year of commits is the expensive part of a scan, and it only changes
when the commit does. `mihari` keeps that history in
`~/.cache/mihari/history.json`, keyed by the HEAD of each repository. Status,
branches and diffs are never cached: a new file in the worktree does not touch
`.git`, so a cached dirty count would lie.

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

The animation at the top is `demo.gif`, recorded from the real panel with
[vhs](https://github.com/charmbracelet/vhs). It needs `vhs` and `ttyd`, which
drives a terminal in a headless browser and lets `ffmpeg` capture it:

```sh
vhs demo.tape        # writes demo.gif
```

The script walks the panel: it scrolls the list, opens History and Timeline,
renders a README, cycles a palette and opens the command palette. Editing it is
plain text.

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
