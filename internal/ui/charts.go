package ui

import "strings"

// blockRunes are the eight vertical levels a bar is drawn with.
var blockRunes = []rune(" ▁▂▃▄▅▆▇█")

// heatRunes are the five intensity levels of the heatmap.
var heatRunes = []rune("·░▒▓█")

func maxOf(values []int) int {
	best := 0
	for _, v := range values {
		if v > best {
			best = v
		}
	}
	return best
}

// spark draws one line of block glyphs, oldest bucket first. The height is an
// absolute scale, not relative to the repository, so repositories can be
// compared at a glance: a single commit is a small bump, not a full column.
func spark(counts []int) string {
	var b strings.Builder
	for _, c := range counts {
		b.WriteRune(blockRunes[sparkLevel(c)])
	}
	return b.String()
}

func sparkLevel(commits int) int {
	switch {
	case commits <= 0:
		return 1
	case commits <= 2:
		return 2
	case commits <= 5:
		return 3
	case commits <= 9:
		return 4
	case commits <= 19:
		return 5
	case commits <= 39:
		return 6
	case commits <= 79:
		return 7
	default:
		return 8
	}
}

// sparkTail keeps the newest buckets when the row is narrower than the window.
func sparkTail(counts []int, width int) string {
	s := spark(counts)
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	return string(r[len(r)-width:])
}

// bars draws a vertical bar chart with eighth-of-a-block resolution.
// The result holds exactly height lines, top first.
func bars(counts []int, height int) []string {
	if height < 1 {
		height = 1
	}
	peak := maxOf(counts)
	levels := make([]int, len(counts))
	for i, c := range counts {
		if peak > 0 {
			levels[i] = int(float64(c)/float64(peak)*float64(height*8) + 0.5)
		}
	}

	out := make([]string, height)
	for row := 0; row < height; row++ {
		floor := (height - 1 - row) * 8
		var b strings.Builder
		for _, level := range levels {
			cell := level - floor
			if cell < 0 {
				cell = 0
			}
			if cell > 8 {
				cell = 8
			}
			b.WriteRune(blockRunes[cell])
		}
		out[row] = b.String()
	}
	return out
}

// heat draws weeks columns and seven rows, oldest week first.
func heat(days []int, weeks int) []string {
	peak := maxOf(days)
	out := make([]string, 7)
	for row := 0; row < 7; row++ {
		var b strings.Builder
		for week := 0; week < weeks; week++ {
			idx := week*7 + row
			if idx >= len(days) {
				b.WriteRune(' ')
				continue
			}
			level := 0
			if days[idx] > 0 && peak > 0 {
				level = int(float64(days[idx])/float64(peak)*4 + 0.999)
			}
			if level < 1 {
				level = 0
			}
			if level > 4 {
				level = 4
			}
			b.WriteRune(heatRunes[level])
		}
		out[row] = b.String()
	}
	return out
}

func sumOf(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}
