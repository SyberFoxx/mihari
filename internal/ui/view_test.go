package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func demoStates(now time.Time) []gitx.State {
	weeks := make([]int, gitx.Weeks)
	for i := range weeks {
		weeks[i] = i % 7
	}
	daily := make(map[string]int, 365)
	for i := 0; i < 60; i++ {
		daily[now.AddDate(0, 0, -i).Format("2006-01-02")] = i % 4
	}

	files := []gitx.FileChange{
		{Path: "src/lib/download.svelte", Kind: 'M', X: '.', Y: 'M', Add: 84, Del: 12},
		{Path: "README.md", Kind: 'M', X: 'M', Y: '.', Add: 6, Del: 2},
		{Path: "docs/android-v1.md", Kind: 'A', X: 'A', Y: '.', Add: 120},
		{Path: "notas.md", Kind: '?', Untracked: true},
	}

	recent := []gitx.Commit{
		{Hash: "9f8766faa", Author: "Ramses", Subject: "feat(diseno): el sistema visual en Historial", When: now.Add(-20 * time.Hour)},
		{Hash: "342ae5fbb", Author: "Ramses", Subject: "docs: document DST mods", When: now.Add(-48 * time.Hour)},
	}

	branches := []gitx.Branch{
		{Name: "main", Upstream: "origin/main", Current: true, Subject: "feat: latest", When: now.Add(-time.Hour)},
		{Name: "feat/dst-mods", Subject: "wip", When: now.Add(-72 * time.Hour)},
	}

	return []gitx.State{{
		Path: "/home/ramses/Proyectos/downlink", Name: "downlink", Group: "Proyectos",
		Branch: "main", Upstream: "origin/main", Ahead: 3,
		Files: files, Dirty: len(files), Modified: 2, Added: 1, Untracked: 1,
		Recent: recent, Last: recent[0], WeekCounts: weeks, Daily: daily, Branches: branches,
	}}
}

func TestViewKeepsAFixedWidthOnEveryTab(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	for _, width := range []int{140, 120, 100, 80} {
		for tab := tabID(0); tab < tabCount; tab++ {
			m := Model{
				w: width, h: 30, tab: tab, states: demoStates(now), fetchedAt: now,
				diffFor:  "README.md",
				diffBody: "@@ -1,3 +1,4 @@\n-old line\n+new line\n context",
			}

			lines := strings.Split(m.View(), "\n")
			if len(lines) != m.h {
				t.Fatalf("w=%d tab=%d: %d lines, want %d", width, tab, len(lines), m.h)
			}
			for i, line := range lines[:len(lines)-1] {
				if got := lipgloss.Width(line); got != width {
					t.Errorf("w=%d tab=%d line %d: width %d, want %d", width, tab, i, got, width)
				}
			}
		}
	}
}

func TestHelpPanelKeepsTheSameGeometry(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 100, h: 24, help: true, states: demoStates(now), fetchedAt: now}

	lines := strings.Split(m.View(), "\n")
	if len(lines) != m.h {
		t.Fatalf("%d lines, want %d", len(lines), m.h)
	}
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("help line %d: width %d, want %d", i, got, m.w)
		}
	}
	if !strings.Contains(m.View(), "read-only by design") {
		t.Error("help panel should state the read-only contract")
	}
}

func TestTooSmallTerminalSaysSoInsteadOfBreaking(t *testing.T) {
	m := Model{w: 40, h: 8}
	out := m.View()
	if !strings.Contains(out, "too small") {
		t.Errorf("tiny terminal should explain itself, got %q", out)
	}
}

func TestViewOnAnEmptyMachinePointsAtTheConfig(t *testing.T) {
	m := Model{w: 100, h: 20, cfgPath: "/home/x/.config/repos/config.json"}

	out := m.View()
	if !strings.Contains(out, "no repositories found") {
		t.Errorf("empty state should say so:\n%s", out)
	}
	if !strings.Contains(out, "config.json") {
		t.Errorf("empty state should point at the config:\n%s", out)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != m.h {
		t.Fatalf("%d lines, want %d", len(lines), m.h)
	}
}

func TestChangeRowsNeverOverflowThePane(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	for _, tab := range []tabID{tabSummary, tabChanges, tabHistory, tabBranches} {
		m := Model{w: 90, h: 24, tab: tab, states: demoStates(now), fetchedAt: now}
		st := m.states[0]
		var body []string
		switch tab {
		case tabSummary:
			body = m.summaryLines(st, 88, 19)
		case tabChanges:
			body = m.changesLines(st, 88, 19)
		case tabHistory:
			body = m.historyLines(st)
		case tabBranches:
			body = m.branchesLines(st)
		}
		if len(body) == 0 {
			t.Fatalf("tab %d rendered nothing", tab)
		}
	}

	// A long path must be clipped, not wrap.
	long := gitx.State{
		Name: "big", Group: "Proyectos", Branch: "main", Dirty: 1,
		Files: []gitx.FileChange{{
			Path: strings.Repeat("nested/", 20) + "file-with-a-very-long-name.go",
			Kind: 'M',
			Add:  1,
			Del:  2,
		}},
	}
	m := Model{w: 80, h: 20}
	for _, line := range m.changesLines(long, 78, 15) {
		if got := lipgloss.Width(line); got > 78 {
			t.Errorf("change row width %d, want <= 78: %q", got, line)
		}
	}
}
