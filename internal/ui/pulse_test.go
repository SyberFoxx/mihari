package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func TestPulseTabShowsTheThreeCharts(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	st := demoStates(now)[0]
	st.Hours = make([]int, 24)
	st.Hours[22] = 5
	st.Hours[9] = 2
	st.Daily = map[string]int{
		now.Format("2006-01-02"):                   3,
		now.AddDate(0, 0, -1).Format("2006-01-02"): 1,
	}

	m := Model{
		w: 120, h: 40,
		states:    []gitx.State{st},
		fetchedAt: now,
		tab:       tabPulse,
		langs:     []gitx.Language{{Name: "Go", Files: 10}, {Name: "Markdown", Files: 3}},
		langFor:   st.Path,
	}

	out := m.View()
	for _, want := range []string{"commits by hour", "peak 22h", "languages · by tracked file", "Go", "pulse · 4 commits"} {
		if !strings.Contains(out, want) {
			t.Errorf("the pulse tab should say %q:\n%s", want, out)
		}
	}

	lines := strings.Split(out, "\n")
	if len(lines) != m.h {
		t.Fatalf("%d lines, want %d", len(lines), m.h)
	}
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("line %d: width %d, want %d", i, got, m.w)
		}
	}
}

func TestPulseTabWaitsForTheLanguages(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	st := demoStates(now)[0]
	st.Hours = make([]int, 24)
	st.Hours[9] = 1

	m := Model{w: 120, h: 40, states: []gitx.State{st}, fetchedAt: now, tab: tabPulse}
	if out := m.View(); !strings.Contains(out, "counting tracked files") {
		t.Errorf("before the git call lands it should say what it is doing:\n%s", out)
	}
}
