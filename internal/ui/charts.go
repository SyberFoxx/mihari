package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// blockRunes are the eight vertical levels a bar is drawn with, and heatRunes
// the five intensity levels of the calendar. SetStyle swaps them for ASCII on
// terminals without the block characters.
var (
	blockRunes = []rune(" ▁▂▃▄▅▆▇█")
	heatRunes  = []rune("·░▒▓█")
	gaugeFull  = "▰"
	gaugeEmpty = "▱"
)

var (
	blockRunesASCII = []rune(" .:-=+*#%")
	heatRunesASCII  = []rune(".oO@#")
)

// SetGlyphs selects the character set for the charts.
func SetGlyphs(kind string) {
	if strings.EqualFold(kind, "ascii") {
		blockRunes, heatRunes = blockRunesASCII, heatRunesASCII
		gaugeFull, gaugeEmpty = "#", "-"
		return
	}
	blockRunes = []rune(" ▁▂▃▄▅▆▇█")
	heatRunes = []rune("·░▒▓█")
	gaugeFull, gaugeEmpty = "▰", "▱"
}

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

func sumOf(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

// brailleDots maps a dot position inside a cell to its code point bit.
// A braille cell holds 2 columns x 4 rows: left column top to bottom is
// 0x01, 0x02, 0x04, 0x40 and the right column is 0x08, 0x10, 0x20, 0x80.
var brailleDots = [2][4]rune{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

// brailleChart draws a filled area chart: 2x4 sub-cells per character, so a
// 40 column chart resolves 80 horizontal and 4*height vertical steps.
func brailleChart(values []int, width, height int) []string {
	if len(values) == 0 || width < 2 || height < 1 {
		return nil
	}

	pxW, pxH := width*2, height*4
	peak := maxOf(values)

	// A zero bucket draws nothing: pxH is below the grid.
	level := func(v int) int {
		if v <= 0 || peak == 0 {
			return pxH
		}
		lv := int(float64(v)/float64(peak)*float64(pxH-1) + 0.5)
		if lv < 0 {
			lv = 0
		}
		if lv > pxH-1 {
			lv = pxH - 1
		}
		return lv
	}

	grid := make([][]bool, pxH)
	for y := range grid {
		grid[y] = make([]bool, pxW)
	}

	for x := 0; x < pxW; x++ {
		pos := 0.0
		if pxW > 1 {
			pos = float64(x) / float64(pxW-1) * float64(len(values)-1)
		}
		left := int(pos)
		right := min(left+1, len(values)-1)
		frac := pos - float64(left)

		value := float64(values[left])*(1-frac) + float64(values[right])*frac
		top := level(int(value + 0.5))

		for y := pxH - 1; y >= top; y-- {
			grid[y][x] = true
		}
	}

	return brailleRows(grid, width, height)
}

// brailleRows turns a pixel grid into cells of eight dots.
func brailleRows(grid [][]bool, width, height int) []string {
	out := make([]string, height)
	for row := 0; row < height; row++ {
		var b strings.Builder
		for col := 0; col < width; col++ {
			var bits rune
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					if grid[row*4+dy][col*2+dx] {
						bits |= brailleDots[dx][dy]
					}
				}
			}
			if bits == 0 {
				b.WriteRune(' ')
				continue
			}
			b.WriteRune(0x2800 + bits)
		}
		out[row] = b.String()
	}
	return out
}

// radial draws a 24-hour clock: one ray per hour, its length proportional to
// the commits at that hour. Midnight sits at the top and time runs clockwise,
// so the shape reads like a day.
func radial(hours []int, width, height int) []string {
	if len(hours) != 24 || width < 8 || height < 4 {
		return nil
	}

	pxW, pxH := width*2, height*4
	grid := make([][]bool, pxH)
	for y := range grid {
		grid[y] = make([]bool, pxW)
	}

	peak := maxOf(hours)
	if peak == 0 {
		return brailleRows(grid, width, height)
	}

	cx := float64(pxW-1) / 2
	cy := float64(pxH-1) / 2
	maxR := math.Min(cx, cy) - 1

	// A dotted rim gives the rays a clock face to sit on.
	for step := 0; step < 360; step += 4 {
		a := float64(step)/360*2*math.Pi - math.Pi/2
		x := int(math.Round(cx + maxR*math.Cos(a)))
		y := int(math.Round(cy + maxR*math.Sin(a)))
		if x >= 0 && x < pxW && y >= 0 && y < pxH {
			grid[y][x] = true
		}
	}

	for hour, count := range hours {
		if count <= 0 {
			continue
		}
		angle := float64(hour)/24*2*math.Pi - math.Pi/2
		r := float64(count) / float64(peak) * maxR
		steps := int(r*3) + 2
		for step := 0; step <= steps; step++ {
			rr := r * float64(step) / float64(steps)
			x := int(math.Round(cx + rr*math.Cos(angle)))
			y := int(math.Round(cy + rr*math.Sin(angle)))
			if x >= 0 && x < pxW && y >= 0 && y < pxH {
				grid[y][x] = true
			}
		}
	}
	grid[int(cy)][int(cx)] = true
	return brailleRows(grid, width, height)
}

// lastDays turns the daily map into a dense series ending today, oldest
// first, so a sparkline has one bucket per day.
func lastDays(daily map[string]int, now time.Time, days int) []int {
	out := make([]int, days)
	for i := 0; i < days; i++ {
		key := now.AddDate(0, 0, -(days - 1 - i)).Format("2006-01-02")
		out[i] = daily[key]
	}
	return out
}

// calendarGrid lays out the last 365 days as columns of weeks, Sunday first.
// It returns one level 0..4 per cell, seven rows, and a month label line.
func calendarGrid(daily map[string]int, now time.Time, cols int) ([][]int, string) {
	if cols < 4 {
		return nil, ""
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	todayDow := int(today.Weekday())

	peak := 0
	for _, v := range daily {
		if v > peak {
			peak = v
		}
	}

	level := func(v int) int {
		if v <= 0 || peak == 0 {
			return 0
		}
		lv := int(float64(v)/float64(peak)*4 + 0.999)
		if lv < 1 {
			lv = 1
		}
		if lv > 4 {
			lv = 4
		}
		return lv
	}

	grid := make([][]int, 7)
	for row := range grid {
		grid[row] = make([]int, cols)
		for col := range grid[row] {
			grid[row][col] = -1
		}
	}

	colMonths := make([]time.Month, cols)
	for col := 0; col < cols; col++ {
		x := cols - 1 - col
		for row := 0; row < 7; row++ {
			daysAgo := col*7 + (todayDow - row)
			if daysAgo < 0 || daysAgo >= 365 {
				continue
			}
			day := today.AddDate(0, 0, -daysAgo)
			grid[row][x] = level(daily[day.Format("2006-01-02")])
			if row == 0 {
				colMonths[x] = day.Month()
			}
		}
	}

	// Month labels on the first column that belongs to a new month.
	labels := []rune(strings.Repeat(" ", cols))
	lastEnd := 0
	var lastMonth time.Month
	for x := 0; x < cols; x++ {
		m := colMonths[x]
		if m == 0 || m == lastMonth {
			continue
		}
		lastMonth = m
		name := m.String()[:3]
		if x < lastEnd {
			continue
		}
		for i, r := range name {
			if x+i >= cols {
				break
			}
			labels[x+i] = r
		}
		lastEnd = x + len(name) + 1
	}
	return grid, string(labels)
}

// segment is one slice of a stacked bar.
type segment struct {
	count int
	style lipgloss.Style
}

// stackedBar splits width between segments proportionally, filling any
// rounding remainder with the largest slice so the bar keeps an exact width.
func stackedBar(segs []segment, width int) string {
	total := 0
	for _, s := range segs {
		total += s.count
	}
	if total == 0 || width <= 0 {
		return ""
	}

	sizes := make([]int, len(segs))
	assigned := 0
	for i, s := range segs {
		sizes[i] = s.count * width / total
		assigned += sizes[i]
	}
	for i := 0; assigned < width; i = (i + 1) % len(segs) {
		sizes[i]++
		assigned++
	}

	var b strings.Builder
	for i, s := range segs {
		if sizes[i] <= 0 {
			continue
		}
		b.WriteString(s.style.Render(strings.Repeat("█", sizes[i])))
	}
	return b.String()
}

// progressBar draws a filled/empty gauge of an exact width.
func progressBar(filled, total, width int, style lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	ratio := 0.0
	if total > 0 {
		ratio = float64(filled) / float64(total)
	}
	if ratio > 1 {
		ratio = 1
	}
	n := int(ratio*float64(width) + 0.5)
	return style.Render(strings.Repeat(gaugeFull, n)) + stDim.Render(strings.Repeat(gaugeEmpty, width-n))
}

// calStyle paints one calendar cell by intensity.
func calStyle(level int) lipgloss.Style {
	switch level {
	case 1:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#22405c"))
	case 2:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#2f6f8f"))
	case 3:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#2ea3a8"))
	case 4:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#8ee06a"))
	}
	return stDim
}

var _ = fmt.Sprintf
