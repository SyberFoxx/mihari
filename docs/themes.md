# Themes

A theme is nine colours and, if it wants one, a frame. Everything else — every
badge, chart, diff colour and the shadow under overlays — is derived from them.

| key | what it paints |
|---|---|
| `accent` | the focused border, the header wordmark, the branch name, the charts |
| `accent2` | the far end of every gradient |
| `dim` | labels, timestamps, separators, the unfocused pane |
| `text` | body text |
| `ok` | clean tree, additions, the gauge fill |
| `warn` | pending changes, unpushed commits |
| `bad` | deletions, conflicts, errors |
| `selbg` / `selfg` | the selected row and the active tab |
| `border` | `rounded`, `heavy`, `double` or `ascii`; the frame this palette wears |

Every colour is a `#rrggbb` string. Colours outside that shape are reported on
stderr, and the palette falls back instead of painting garbage. `border` is
optional: without it the palette keeps the frame of the theme it extends.

With `style.border: auto` in the config (the default) the palette decides the
frame, so `t` previews colours and box drawing together. An explicit
`style.border` wins over the palette.

## Three ways to get one

### 1. Change one thing

You do not have to write nine colours. Name the built-in you want to start from
in `extends` and set only what you want to change:

```json
{
  "name": "mine",
  "extends": "starlight",
  "accent": "#ff79c6",
  "selbg": "#2b1e35"
}
```

Everything not named is inherited, so the palette stays coherent.

### 2. Start from what you are looking at

```sh
mihari --dump-theme > ~/.config/mihari/themes/mine.json
```

That prints the active palette already shaped as a file. Open it, change three
lines, run `mihari`, press `t` and pick it from the list: the panel previews
the file as soon as the picker opens.

### 3. Write one from scratch

Drop the `extends` key and give all nine. The file name does not matter; the
`name` field is what `t` prints and what `theme` in the config selects.

## Where files go

```
~/.config/mihari/themes/*.json     one palette per file
```

They are read on start, next to the ones bundled in the binary. A broken file is
reported and skipped: one bad palette cannot take the panel down.

## Picking a default

`theme` in `~/.config/mihari/config.json` selects the one used on start. The
`t` key cycles every registered palette and saves the choice for you.

## Bundled palettes

`starlight` (blue to teal), `catppuccin`, `tokyonight`, `gruvbox`, `nord`,
`sakura` (pink to violet) and `tinta` (near monochrome, for reading
screenshots and diffs with no colour noise).

## Borrowing a palette

Any published scheme works: take the hex values from the project's page and map
them onto the nine keys. `accent` should be the one colour you want to see
everywhere, and `dim` the one that must disappear.
