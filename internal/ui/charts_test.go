package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func TestBrailleChartKeepsItsBox(t *testing.T) {
	values := []int{1, 3, 9, 4, 2, 5, 7, 2}

	out := brailleChart(values, 30, 4)
	if len(out) != 4 {
		t.Fatalf("lines = %d, want 4", len(out))
	}
	for i, line := range out {
		if got := lipgloss.Width(line); got != 30 {
			t.Errorf("line %d width = %d, want 30", i, got)
		}
	}

	// A series with a peak must fill the bottom row completely.
	bottom := out[len(out)-1]
	if strings.Count(bottom, " ") > 0 {
		t.Errorf("bottom row should be filled, got %q", bottom)
	}

	// An all-zero series renders nothing at all.
	for i, line := range brailleChart(make([]int, 10), 20, 3) {
		if strings.TrimSpace(line) != "" {
			t.Errorf("flat series line %d should be blank, got %q", i, line)
		}
	}

	// A single zero bucket leaves a gap instead of a full column.
	withZero := brailleChart([]int{0, 5, 5}, 12, 2)
	if !strings.HasPrefix(withZero[len(withZero)-1], " ") {
		t.Errorf("a zero bucket should be empty, got %q", withZero[len(withZero)-1])
	}
}

func TestCalendarGridPutsTodayAtTheTopRight(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local) // a Sunday
	daily := map[string]int{"2026-11-29": 5}

	grid, months := calendarGrid(daily, now, 20)
	if len(grid) != 7 {
		t.Fatalf("rows = %d, want 7", len(grid))
	}
	for row := range grid {
		if len(grid[row]) != 20 {
			t.Fatalf("cols = %d, want 20", len(grid[row]))
		}
	}

	if got := grid[int(now.Weekday())][19]; got != 4 {
		t.Errorf("today should be the brightest cell, got %d", got)
	}
	for row := 1; row < 7; row++ {
		if grid[row][19] != -1 {
			t.Errorf("row %d of the current week is in the future, want -1", row)
		}
	}
	if got := lipgloss.Width(months); got != 20 {
		t.Errorf("month labels width = %d, want 20", got)
	}
}

func TestStackedBarFillsExactlyItsWidth(t *testing.T) {
	segs := []segment{
		{3, stWarn},
		{1, stOk},
		{6, stDim},
	}
	bar := stackedBar(segs, 40)
	if got := lipgloss.Width(bar); got != 40 {
		t.Errorf("width = %d, want 40", got)
	}
	if got := stackedBar(segs, 3); lipgloss.Width(got) != 3 {
		t.Errorf("narrow width = %d, want 3", lipgloss.Width(got))
	}
	if stackedBar([]segment{{0, stDim}}, 10) != "" {
		t.Error("an empty bar should render nothing")
	}
}

func TestProgressBarIsAlwaysItsWidth(t *testing.T) {
	for _, tc := range []struct{ filled, total, want int }{
		{0, 10, 12},
		{10, 10, 12},
		{5, 10, 12},
		{99, 10, 12},
	} {
		bar := progressBar(tc.filled, tc.total, 12, stOk)
		if got := lipgloss.Width(bar); got != tc.want {
			t.Errorf("filled=%d total=%d width = %d, want %d", tc.filled, tc.total, got, tc.want)
		}
	}
}

func TestEveryThemeRendersTheSameGeometry(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	original := Current
	defer setTheme(original)

	for _, palette := range []string{"starlight", "catppuccin", "tokyonight", "gruvbox", "nord"} {
		SetTheme(palette)
		for tab := tabID(0); tab < tabCount; tab++ {
			m := Model{w: 110, h: 30, tab: tab, states: demoStates(now), fetchedAt: now}
			lines := strings.Split(m.View(), "\n")
			for i, line := range lines[:len(lines)-1] {
				if got := lipgloss.Width(line); got != m.w {
					t.Errorf("%s tab=%d line %d: width %d, want %d", palette, tab, i, got, m.w)
				}
			}
		}
	}
}

func TestIconsDoNotBreakTheLayout(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	SetIcons(true)
	defer SetIcons(false)

	if iFile == "" {
		t.Fatal("icons should be on")
	}

	for _, width := range []int{120, 90} {
		m := Model{w: width, h: 30, tab: tabSummary, states: demoStates(now), fetchedAt: now}
		lines := strings.Split(m.View(), "\n")
		for i, line := range lines[:len(lines)-1] {
			if got := lipgloss.Width(line); got != width {
				t.Errorf("w=%d line %d: width %d, want %d", width, i, got, width)
			}
		}
	}
}

func TestRadialKeepsItsBoxAndDrawsThePeak(t *testing.T) {
	hours := make([]int, 24)
	hours[6] = 10

	out := radial(hours, 20, 10)
	if len(out) != 10 {
		t.Fatalf("rows = %d, want 10", len(out))
	}
	for i, row := range out {
		if got := lipgloss.Width(row); got != 20 {
			t.Errorf("row %d width = %d, want 20", i, got)
		}
	}
	if strings.TrimSpace(strings.Join(out, "")) == "" {
		t.Error("a hour with commits should draw a ray")
	}

	// Nothing to draw stays empty rather than inventing a shape.
	for _, row := range radial(make([]int, 24), 20, 10) {
		if strings.TrimSpace(row) != "" {
			t.Errorf("an empty day should be blank, got %q", row)
		}
	}

	if radial([]int{1, 2}, 20, 10) != nil {
		t.Error("a series that is not 24 hours should be rejected")
	}
}

func TestLastDaysEndsToday(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	daily := map[string]int{
		"2026-11-29": 2,
		"2026-11-01": 7, // 28 days back
		"2026-10-30": 9, // outside the window
	}

	got := lastDays(daily, now, 30)
	if len(got) != 30 {
		t.Fatalf("series = %d, want 30", len(got))
	}
	if got[29] != 2 {
		t.Errorf("today = %d, want 2", got[29])
	}
	if got[1] != 7 {
		t.Errorf("28 days ago = %d, want 7", got[1])
	}
	sum := 0
	for _, n := range got {
		sum += n
	}
	if sum != 9 {
		t.Errorf("sum = %d, want 9 (the bucket outside the window is ignored)", sum)
	}
}
