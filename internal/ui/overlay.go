package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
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
	return strings.Split(box, "\n")
}

// toastBox renders the transient message as a single floating line.
func (m Model) toastBox() []string {
	style := lipgloss.NewStyle().Background(colSelBg).Foreground(colOk).Bold(true)
	if m.toastWarn {
		style = lipgloss.NewStyle().Background(colSelBg).Foreground(colBad).Bold(true)
	}
	label := " " + truncatePlain(m.toast, max(10, m.w/2)) + " "
	return []string{style.Render(label)}
}
