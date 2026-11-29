package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func TestFuzzyMatchFindsSubsequencesAndRejectsMisses(t *testing.T) {
	for _, tc := range []struct {
		query, target string
		want          bool
	}{
		{"nre", "nerea", true},
		{"mh", "mh-overlay", true},
		{"game", "gamehost", true},
		{"xyz", "downlink", false},
		{"", "anything", true},
		{"Proyectos", "downlink", false},
	} {
		got := fuzzyMatch(tc.query, tc.target) > 0
		if got != tc.want {
			t.Errorf("fuzzyMatch(%q, %q) = %v, want %v", tc.query, tc.target, got, tc.want)
		}
	}

	tighter := fuzzyMatch("ner", "nerea")
	loose := fuzzyMatch("ner", "n-xx-e-xx-r")
	if tighter <= loose {
		t.Errorf("a contiguous prefix match should outrank a scattered one: %d vs %d", tighter, loose)
	}
}

func TestFilterNarrowsTheListAndKeepsGeometry(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 100, h: 26, states: demoStates(now), fetchedAt: now, query: "zzz"}

	if visible := m.visible(); len(visible) != 0 {
		t.Fatalf("query should match nothing, got %v", visible)
	}
	m.query = "dwnl"
	if visible := m.visible(); len(visible) != 1 {
		t.Fatalf("query should match downlink, got %v", visible)
	}

	lines := strings.Split(m.View(), "\n")
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("line %d width %d, want %d", i, got, m.w)
		}
	}
}

func TestPaletteAndToastOverlaysKeepEveryLineWidth(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	m := Model{w: 110, h: 30, states: demoStates(now), fetchedAt: now, mode: modePalette}
	lines := strings.Split(m.View(), "\n")
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("palette line %d width %d, want %d", i, got, m.w)
		}
	}
	if len(m.paletteMatches()) == 0 {
		t.Error("the palette should offer commands")
	}

	m.mode = modeNormal
	m.toast = "branch copied"
	lines = strings.Split(m.View(), "\n")
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("toast line %d width %d, want %d", i, got, m.w)
		}
	}
}

func TestPaletteFiltersCommands(t *testing.T) {
	m := Model{palQuery: "res"}
	if got := m.paletteMatches(); len(got) == 0 || got[0] != "Rescan repositories" {
		t.Errorf("got %v, want the rescan command ranked first", got)
	}

	m.palQuery = "readme"
	if got := m.paletteMatches(); len(got) != 1 || got[0] != "Go to Readme" {
		t.Errorf("got %v, want the readme command", got)
	}
}

func TestSideBySidePairsEveryLineAtAnExactWidth(t *testing.T) {
	diff := "diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1,3 +1,3 @@\n package main\n-println(\"hola\")\n+fmt.Println(\"hola\")\n }\n"
	rows := sideBySide(diff, 90)
	if len(rows) == 0 {
		t.Fatal("side-by-side produced nothing")
	}
	for i, row := range rows {
		if got := lipgloss.Width(row); got != 90 {
			t.Errorf("row %d width %d, want 90", i, got)
		}
	}

	// Too narrow: the caller must fall back to the unified view.
	if rows := sideBySide(diff, 30); rows != nil {
		t.Error("a narrow pane should not attempt two columns")
	}
}

func TestCommonEdgesFindsTheRealEdit(t *testing.T) {
	pre, midA, midB, suf := commonEdges(`println("hola")`, `fmt.Println("hola")`)
	// The split keeps the shared tail, so the marked parts are the real edit.
	if pre != "" || suf != `rintln("hola")` {
		t.Errorf("pre=%q suf=%q", pre, suf)
	}
	if midA != "p" || midB != "fmt.P" {
		t.Errorf("midA=%q midB=%q", midA, midB)
	}
	if pre+midA+suf != `println("hola")` {
		t.Errorf("the split must rebuild the original line, got %q", pre+midA+suf)
	}
}

func TestReadmeTabRendersInsideTheFrame(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{
		w: 110, h: 30, tab: tabReadme, states: demoStates(now), fetchedAt: now,
		readmeText: renderReadme("# Title\n\nSome **bold** text and `code`.\n\n- one\n- two\n", 80),
	}

	lines := strings.Split(m.View(), "\n")
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("readme line %d width %d, want %d", i, got, m.w)
		}
	}
	if !strings.Contains(m.View(), "Title") {
		t.Error("the rendered readme should reach the panel")
	}
}

func TestSliceStyledKeepsVisibleColumns(t *testing.T) {
	s := stAccent.Render("abcdefghij")
	if got := visibleWidth(sliceStyled(s, 2, 6)); got != 4 {
		t.Errorf("width = %d, want 4", got)
	}
	if got := sliceStyled(s, 20, 24); visibleWidth(got) != 4 {
		t.Errorf("past the end should pad, width = %d", visibleWidth(got))
	}
}

func TestScopeNarrowsTheWorld(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	states := demoStates(now)
	states = append(states, gitx.State{Name: "osrs_exchange", Group: "github", Remote: true})

	for _, tc := range []struct {
		scope int
		want  int
	}{
		{scopeAll, 2},
		{scopeLocal, 1},
		{scopeGithub, 1},
	} {
		m := Model{states: states, scope: tc.scope, fetchedAt: now}
		if got := len(m.visible()); got != tc.want {
			t.Errorf("scope %d: %d visible, want %d", tc.scope, got, tc.want)
		}
	}

	// A scope and the attention filter compose.
	m := Model{states: states, scope: scopeGithub, attention: true, fetchedAt: now}
	if got := len(m.visible()); got != 0 {
		t.Errorf("a remote repository is never 'attention': got %d", got)
	}
}

func TestEmptyListExplainsItself(t *testing.T) {
	for _, tc := range []struct {
		m    Model
		want string
	}{
		{Model{scope: scopeGithub}, "ctrl+g"},
		{Model{scope: scopeGithub, github: true, loading: true}, "asking github"},
		{Model{scope: scopeLocal, attention: true}, "nothing needs a decision"},
		{Model{query: "zzz"}, "no repository matches"},
	} {
		if got := tc.m.emptyListHint(); !strings.Contains(got, tc.want) {
			t.Errorf("hint = %q, want it to mention %q", got, tc.want)
		}
	}
}
