#!/usr/bin/env python3
"""Turn an ANSI frame into an SVG, so the README can show a real screenshot.

    mihari --snapshot --size 118x34 > frame.ansi
    python3 scripts/ansi2svg.py frame.ansi docs/screenshot.svg

Only the SGR codes the panel emits are handled: bold, reset, 16/256 colour and
truecolor for both foreground and background.
"""

import re
import sys

CELL_W = 7.8
CELL_H = 18.0
FONT_SIZE = 13.0
PAD = 14.0
DEFAULT_FG = "#c9d1d9"
PAGE_BG = "#0d1117"

ANSI16 = [
    "#000000", "#cd3131", "#0dbc79", "#e5e510",
    "#2472c8", "#bc3fbc", "#11a8cd", "#e5e5e5",
    "#666666", "#f14c4c", "#23d18b", "#f5f543",
    "#3b8eea", "#d670d6", "#29b8db", "#ffffff",
]

SGR = re.compile(r"\x1b\[([0-9;]*)m")


def xterm256(n):
    if n < 16:
        return ANSI16[n]
    if n < 232:
        n -= 16
        steps = [0, 95, 135, 175, 215, 255]
        r, g, b = steps[n // 36], steps[(n % 36) // 6], steps[n % 6]
        return f"#{r:02x}{g:02x}{b:02x}"
    level = 8 + (n - 232) * 10
    return f"#{level:02x}{level:02x}{level:02x}"


def parse_line(line):
    """Yield (text, fg, bg, bold) runs for one line."""
    runs = []
    fg, bg, bold = None, None, False
    pos = 0

    for match in SGR.finditer(line):
        if match.start() > pos:
            runs.append((line[pos:match.start()], fg, bg, bold))

        params = [int(p) if p else 0 for p in match.group(1).split(";")] or [0]
        i = 0
        while i < len(params):
            code = params[i]
            if code == 0:
                fg, bg, bold = None, None, False
            elif code == 1:
                bold = True
            elif code == 22:
                bold = False
            elif code == 39:
                fg = None
            elif code == 49:
                bg = None
            elif 30 <= code <= 37:
                fg = ANSI16[code - 30]
            elif 90 <= code <= 97:
                fg = ANSI16[code - 90 + 8]
            elif 40 <= code <= 47:
                bg = ANSI16[code - 40]
            elif 100 <= code <= 107:
                bg = ANSI16[code - 100 + 8]
            elif code in (38, 48) and i + 1 < len(params):
                target = "fg" if code == 38 else "bg"
                mode = params[i + 1]
                if mode == 5 and i + 2 < len(params):
                    colour = xterm256(params[i + 2])
                    if target == "fg":
                        fg = colour
                    else:
                        bg = colour
                    i += 2
                elif mode == 2 and i + 4 < len(params):
                    colour = "#%02x%02x%02x" % tuple(params[i + 2:i + 5])
                    if target == "fg":
                        fg = colour
                    else:
                        bg = colour
                    i += 4
            i += 1
        pos = match.end()

    if pos < len(line):
        runs.append((line[pos:], fg, bg, bold))
    return runs


def escape(text):
    text = text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
    return text.replace(" ", "\u00a0")


def convert(source, target):
    with open(source, encoding="utf-8") as handle:
        raw = handle.read()

    lines = raw.split("\n")
    if lines and lines[-1] == "":
        lines.pop()

    width = max((len(SGR.sub("", line)) for line in lines), default=80)
    cols = max(1, width)
    rows = max(1, len(lines))

    page_w = PAD * 2 + cols * CELL_W
    page_h = PAD * 2 + rows * CELL_H

    out = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{page_w:.0f}" height="{page_h:.0f}" '
        f'viewBox="0 0 {page_w:.0f} {page_h:.0f}" role="img" '
        f'aria-label="mihari, the repository panel">',
        f'  <rect width="100%" height="100%" rx="10" fill="{PAGE_BG}"/>',
        f'  <g font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" '
        f'font-size="{FONT_SIZE}" xml:space="preserve">',
    ]

    for row, line in enumerate(lines):
        baseline = PAD + row * CELL_H + CELL_H * 0.72
        column = 0
        spans = []

        for text, fg, bg, bold in parse_line(line):
            cells = len(text)
            if cells == 0:
                continue
            if bg:
                x = PAD + column * CELL_W
                out.append(
                    f'    <rect x="{x:.1f}" y="{PAD + row * CELL_H:.1f}" '
                    f'width="{cells * CELL_W:.1f}" height="{CELL_H:.1f}" fill="{bg}"/>'
                )
            attrs = f' fill="{fg or DEFAULT_FG}"'
            if bold:
                attrs += ' font-weight="600"'
            spans.append(f"<tspan{attrs}>{escape(text)}</tspan>")
            column += cells

        if spans:
            out.append(f'    <text x="{PAD:.1f}" y="{baseline:.1f}">{"".join(spans)}</text>')

    out.append("  </g>")
    out.append("</svg>")

    with open(target, "w", encoding="utf-8") as handle:
        handle.write("\n".join(out) + "\n")
    print(f"{target}: {cols}x{rows} cells, {page_w:.0f}x{page_h:.0f}px")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        print(__doc__)
        raise SystemExit(2)
    convert(sys.argv[1], sys.argv[2])
