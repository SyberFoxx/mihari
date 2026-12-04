package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/theme"
)

// sliceStyled returns visible columns [from, to) of s, padding when the line
// is shorter. ANSI escapes are copied without counting as columns.
func sliceStyled(s string, from, to int) string {
	width := to - from
	if width <= 0 {
		return ""
	}

	var b strings.Builder
	visible, i := 0, 0
	for i < len(s) && visible < to {
		if s[i] == 0x1b {
			end := ansiEnd(s, i)
			if visible >= from {
				b.WriteString(s[i:end])
			}
			i = end
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		if visible >= from {
			b.WriteString(s[i : i+size])
		}
		visible++
		i += size
	}

	got := visible - from
	if got < 0 {
		got = 0
	}
	if got > width {
		got = width
	}
	if got < width {
		b.WriteString(strings.Repeat(" ", width-got))
	}
	b.WriteString("\x1b[0m")
	return b.String()
}

// composeAt draws box over body starting at column x and row y, slicing the
// rows around it so every line keeps its exact width.
func composeAt(body, box []string, x, y, width int) []string {
	for i, line := range box {
		row := y + i
		if row < 0 || row >= len(body) {
			continue
		}
		boxWidth := visibleWidth(line)
		left := sliceStyled(body[row], 0, max(0, x))
		right := sliceStyled(body[row], x+boxWidth, width)
		body[row] = left + line + right
	}
	return body
}

// paletteBox renders the command palette, filtered by the query.
func (m Model) paletteBox() []string {
	items := m.paletteMatches()
	innerW := 0
	for _, item := range items {
		innerW = max(innerW, visibleWidth(item))
	}
	innerW = max(innerW, visibleWidth(m.palQuery)+4, 24)
	innerW = min(innerW, max(20, m.w-8))

	lines := []string{stDim.Render(" " + truncatePlain("type to filter · enter runs · esc closes", innerW-1))}
	if len(items) == 0 {
		lines = append(lines, stBad.Render(" no matching command"))
	}

	sel := clamp(m.palette, 0, max(0, len(items)-1))
	for i, item := range items {
		label := " " + truncatePlain(item, innerW-1)
		if i == sel {
			lines = append(lines, stSel.Render(fitPlain(label, innerW)))
			continue
		}
		lines = append(lines, stText.Render(fitPlain(label, innerW)))
	}

	title := "command"
	if m.palQuery != "" {
		title = "command · " + m.palQuery
	}
	height := len(lines) + 2
	box := frame(title, lines, innerW+2, height, true)
	return shadowLines(strings.Split(box, "\n"))
}

// toastBox renders the transient message as a single floating line.
func (m Model) toastBox() []string {
	style := lipgloss.NewStyle().Background(colSelBg).Foreground(colOk).Bold(true)
	if m.toastWarn {
		style = lipgloss.NewStyle().Background(colSelBg).Foreground(colBad).Bold(true)
	}
	label := " " + truncatePlain(m.toast, max(10, m.w/2)) + " "
	return shadowLines([]string{style.Render(label)})
}

// findBox is the global search: repositories, commit subjects and task lines
// in one list, each row saying which one it is.
func (m Model) findBox() []string {
	hits := m.findHits()
	hint := "↑↓ move · enter opens · esc closes"

	innerW := min(max(34, m.w-16), 84)
	lines := []string{stDim.Render(" " + truncatePlain(hint, innerW-1))}
	if len(hits) == 0 {
		lines = append(lines, stDim.Render("  type to search repositories, commits and tasks"))
	}

	sel := clamp(m.findSel, 0, max(0, len(hits)-1))

	// The list is windowed like the palette picker: forty results must not
	// push the box past the bottom of the terminal.
	start, end := 0, len(hits)
	if rows := max(3, m.h-8); len(hits) > rows {
		start = clamp(sel-rows/2, 0, len(hits)-rows)
		end = start + rows
	}
	for i, hit := range hits[start:end] {
		tag := "repo  "
		switch hit.kind {
		case findCommit:
			tag = "commit"
		case findTask:
			tag = "task  "
		}

		text := truncatePlain(hit.text, max(8, innerW-26))
		where := ""
		if hit.where != "" {
			where = " · " + hit.where
		}

		if start+i == sel {
			plain := " " + tag + " " + text + where
			lines = append(lines, stSel.Render(fitPlain(plain, innerW)))
			continue
		}
		lines = append(lines, " "+stDim.Render(tag)+" "+stText.Render(text)+stDim.Render(where))
	}

	title := "find"
	if m.findQuery != "" {
		title = "find · " + m.findQuery
	}
	if len(hits) > 0 {
		title += fmt.Sprintf(" · %d", len(hits))
	}
	box := frame(title, lines, innerW+2, len(lines)+2, true)
	return shadowLines(strings.Split(box, "\n"))
}

// themeBox renders the palette picker: the swatches of every registered
// palette, with the previewed one marked. The panel behind it already wears
// the palette being previewed, so this box only names and compares them.
func (m Model) themeBox() []string {
	all := theme.All()
	if len(all) == 0 {
		return nil
	}

	hint := "↑↓ preview · enter keeps · esc cancels"
	innerW := visibleWidth(hint) + 2
	for _, t := range all {
		name := t.Name
		if t.Extends != "" {
			name += " extends " + t.Extends
		}
		innerW = max(innerW, visibleWidth(name)+24)
	}
	innerW = min(innerW, max(24, m.w-8))

	lines := []string{stDim.Render(" " + truncatePlain(hint, innerW-1))}
	sel := clamp(m.themeSel, 0, len(all)-1)

	// A config with many palettes must not push the box off the screen.
	start, end := 0, len(all)
	if limit := max(3, m.h-10); len(all) > limit {
		start = clamp(sel-limit/2, 0, len(all)-limit)
		end = start + limit
	}
	for i, t := range all[start:end] {
		swatch := swatch(t)
		name := t.Name
		if t.Extends != "" {
			name += " extends " + t.Extends
		}

		if start+i == sel {
			lines = append(lines, "▸ "+swatch+" "+stSel.Render(name))
			continue
		}
		lines = append(lines, "  "+swatch+" "+stText.Render(name))
	}

	title := fmt.Sprintf("palette · %d/%d", sel+1, len(all))
	height := len(lines) + 2
	box := frame(title, lines, innerW+2, height, true)
	return shadowLines(strings.Split(box, "\n"))
}

// swatch paints the roles a palette fills: accent, second accent, ok, warn
// and bad. Five blocks are enough to tell two palettes apart at a glance.
func swatch(t theme.Theme) string {
	block := func(hex string) string {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render("███")
	}
	return block(t.Accent) + " " + block(t.Accent2) + " " + block(t.Ok) + " " +
		block(t.Warn) + " " + block(t.Bad)
}
