package ui

import "strings"

// sideBySide renders a unified diff in two columns, pairing each run of
// removed lines with the run of added lines that follows it. The changed
// middle of a pair is underlined so the eye lands on the actual edit.
func sideBySide(diff string, width int) []string {
	const gutter = " │ "
	colW := (width - len([]rune(gutter))) / 2
	if colW < 18 {
		return nil
	}

	lines := strings.Split(diff, "\n")
	out := make([]string, 0, len(lines))

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			del, next := runOf(lines, i, "-")
			add, after := runOf(lines, next, "+")
			out = append(out, pairRuns(del, add, colW, gutter)...)
			i = after - 1
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			add, after := runOf(lines, i, "+")
			out = append(out, pairRuns(nil, add, colW, gutter)...)
			i = after - 1
		case strings.HasPrefix(line, "@@"):
			out = append(out, padStyled(stAccent.Render(truncatePlain(line, width)), width))
		default:
			out = append(out, padStyled(stDim.Render(truncatePlain(line, width)), width))
		}
	}

	for i := range out {
		out[i] = padStyled(out[i], width)
	}
	return out
}

// runOf collects consecutive lines with the given prefix, without it.
func runOf(lines []string, start int, prefix string) ([]string, int) {
	i := start
	var out []string
	for i < len(lines) && strings.HasPrefix(lines[i], prefix) &&
		!strings.HasPrefix(lines[i], prefix+prefix+prefix) {
		out = append(out, lines[i][1:])
		i++
	}
	return out, i
}

func pairRuns(del, add []string, colW int, gutter string) []string {
	n := max(len(del), len(add))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		var left, right string
		if i < len(del) {
			left = del[i]
		}
		if i < len(add) {
			right = add[i]
		}
		out = append(out, diffCell(left, right, colW, gutter))
	}
	return out
}

func diffCell(del, add string, colW int, gutter string) string {
	var left, right string

	switch {
	case del != "" && add != "":
		pre, midDel, midAdd, suf := commonEdges(del, add)
		left = "−" + stBad.Render(pre) + stBad.Underline(true).Render(midDel) + stBad.Render(suf)
		right = "+" + stOk.Render(pre) + stOk.Underline(true).Render(midAdd) + stOk.Render(suf)
	case del != "":
		left = "−" + stBad.Render(del)
	case add != "":
		right = "+" + stOk.Render(add)
	}

	return padStyled(left, colW) + stDim.Render(gutter) + padStyled(right, colW)
}

// commonEdges splits two lines into their shared prefix, the two differing
// middles and the shared suffix.
func commonEdges(a, b string) (pre, midA, midB, suf string) {
	ra, rb := []rune(a), []rune(b)

	n := 0
	for n < len(ra) && n < len(rb) && ra[n] == rb[n] {
		n++
	}
	pre = string(ra[:n])
	ra, rb = ra[n:], rb[n:]

	m := 0
	for m < len(ra) && m < len(rb) && ra[len(ra)-1-m] == rb[len(rb)-1-m] {
		m++
	}
	suf = string(ra[len(ra)-m:])
	return pre, string(ra[:len(ra)-m]), string(rb[:len(rb)-m]), suf
}

func padStyled(s string, width int) string {
	if visible := visibleWidth(s); visible > width {
		return clipStyled(s, width)
	} else if visible < width {
		return s + strings.Repeat(" ", width-visible)
	}
	return s
}
