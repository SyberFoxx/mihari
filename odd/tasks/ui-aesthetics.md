# ui-aesthetics — the visual layer of the panel

Branch: main · Delivery: work-unit commits · Runner: `go test ./...`

## Specs

S1. Every repository wears a stable accent colour derived from its name, inside
the current palette's range. The same name is the same hue across runs and
themes, and the name never loses that hue when it is dirty; the dirty count
keeps carrying the warning colour.

S2. `t` opens a palette picker instead of cycling blindly. `↑ ↓` move and
preview the whole panel live, `enter` keeps the palette and saves it to the
config, `esc` restores the one that was active when the picker opened. The
picker re-reads `~/.config/mihari/themes/*.json` first, so a palette saved on
disk appears without restarting.

S3. Box drawing is part of the theme: rounded, heavy, double and ASCII frames,
with a one-cell shadow under overlays and toasts.

S4. The first frame is a reveal: the wordmark draws itself while the scan
counts roots, and the empty state shows ASCII art instead of a bare sentence.

S5. The terminal title carries `mihari · N piden atención` through OSC, and a
repository that changes under the watcher emits an OSC 9 notification.

S6. Motion is opt-in (`motion: true` in the config): a slow drift of the header
gradient, a spinner tinted with the palette, and eased scrolling. With motion
off nothing repaints between events.

S7. Extra charts that answer questions the panel cannot answer yet: a 24-hour
radial clock of when commits happen, a language breakdown, and a pulse line of
the last month.

## Tasks

- A1 — S1 — per-repository accent colour — inline — done
- A2 — S2 — palette picker with live preview and theme reload — inline — done
- A3 — S3 — borders and shadows as part of the theme — done
- A4 — S4 — boot reveal and ASCII empty state — done
- A5 — S5 — terminal title and notifications — done
- A6 — S6 — optional motion — done
- A7 — S7 — commit clock, languages and pulse — done

## Log

- L1: "agregemos estas esteticas como tareas para el repo, que los lea mihari y
  vamos a ir agregando las 2 primeras que son el color propio y el selector
  para luego ir por los demas poco a poco"
- L2: `t` already cycled palettes before this feature; S2 replaces that blind
  cycle with a picker and keeps the saved-name contract of the config.
- L3: A1 verified with `go test ./...`, `go test -race ./...`, `go vet ./...` and
  a regenerated golden frame; the accent is covered by the theme rotation test
  and by the stability test in the UI package.
- L4: A2 verified the same way. The picker previews on the arrows, `enter`
  writes the config once, `esc` restores the palette that was active when it
  opened, and the reload hook is installed by main so a theme file saved while
  the panel runs appears without restarting.
- L9: A7 adds a Pulse tab. The hourly clock reuses the activity log the scan
  already runs (one extra bucket, no extra git call) and draws 24 braille rays
  inside a dotted face; languages come from one `git ls-files` for the selected
  repository, counted by tracked file and folded to five plus "other"; the
  pulse is the last 30 days of the daily map as a sparkline. The history cache
  now ignores entries without the hourly buckets so the new tab never opens on
  a hole. With nine tabs the bar still fits at 118 columns.
- L8: A6 adds `motion` to the config (off by default). With it on, a 110ms
  clock drifts the header wordmark along a triangle wave, tints the spinner
  between the two accents and eases the scroll towards a target instead of
  jumping; every offset reset clears its goal too. With it off no timer runs:
  the spinner also stops once the scan and the reveal are over, so the panel
  only repaints on events. The static gradient is phase zero, so the golden
  frame cannot move.
- L7: A5 sets the terminal title through tea.SetWindowTitle on every scan
  (`mihari · N need attention`, or the repo count), and the watcher now maps a
  changed path back to its repository so a live change raises an OSC 9 naming
  it. Notifications are off unless main enables them for a local run; an SSH
  session must not touch the server's desktop. `notifyOut` is swappable so the
  sequence is tested without a terminal.
- L6: A4 adds an 850ms reveal (the wordmark draws itself letter by letter, an
  indeterminate bar crosses the line while the roots are counted) that any key
  or click skips, and a full-screen radar for an empty machine with the config
  path and the rescan key. Both are centered with `centerBlock`, checked for
  exact width and height in boot_test.go. CJK must stay out of these scenes:
  `clipStyled` counts runes, not terminal cells, so a wide glyph would break the
  frame by its extra column.
- L5: A3 gives each built-in palette a frame (tokyonight and gruvbox heavy,
  sakura double, tinta ascii, the rest rounded) and adds `style.border: auto`
  so the palette decides unless the config says otherwise. Overlays and toasts
  sit on a one-cell shadow derived from the palette's selection colour. The
  golden frame now pins its own border so test order cannot move it.
