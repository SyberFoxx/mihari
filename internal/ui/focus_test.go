package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func press(s string) tea.KeyMsg {
	switch s {
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "ctrl+f":
		return tea.KeyMsg{Type: tea.KeyCtrlF}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func twoStates(now time.Time) []gitx.State {
	states := demoStates(now)
	return append(states, gitx.State{
		Path: "/home/ramses/Proyectos/other", Name: "other", Group: "Proyectos",
		Branch: "main", Recent: states[0].Recent, Last: states[0].Last,
	})
}

func TestArrowsFollowTheFocus(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	states := twoStates(now)

	// The list owns the arrows by default.
	m := Model{w: 120, h: 30, states: states, fetchedAt: now}
	next, _ := m.Update(press("down"))
	m = next.(Model)
	if m.sel != 1 {
		t.Fatalf("with the list focused, down should move the selection: sel=%d", m.sel)
	}

	// Once the pane is focused, the same key scrolls instead of selecting.
	m.focus = focusDetail
	m.sel = 0
	m.diffOffset = 0
	next, _ = m.Update(press("down"))
	m = next.(Model)
	if m.sel != 0 {
		t.Errorf("with the pane focused, down must not move the repository: sel=%d", m.sel)
	}
	if m.diffOffset != 1 {
		t.Errorf("down should scroll the pane one line: offset=%d", m.diffOffset)
	}

	next, _ = m.Update(press("up"))
	m = next.(Model)
	if m.diffOffset != 0 {
		t.Errorf("up should scroll back: offset=%d", m.diffOffset)
	}
	if m.diffOffset < 0 {
		t.Errorf("the pane must not scroll above its first line: offset=%d", m.diffOffset)
	}
}

func TestFocusEntersAndLeavesThePane(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	base := Model{w: 120, h: 30, states: twoStates(now), fetchedAt: now}

	for _, key := range []string{"right", "l", "enter"} {
		m := base
		next, _ := m.Update(press(key))
		if got := next.(Model).focus; got != focusDetail {
			t.Errorf("%q should focus the pane, got %d", key, got)
		}
	}

	for _, key := range []string{"left", "h", "esc"} {
		m := base
		m.focus = focusDetail
		next, _ := m.Update(press(key))
		if got := next.(Model).focus; got != focusList {
			t.Errorf("%q should return to the list, got %d", key, got)
		}
	}

	// esc closes the help first, without stealing the focus.
	m := base
	m.help = true
	next, _ := m.Update(press("esc"))
	if next.(Model).help {
		t.Error("esc should close the help")
	}
}

func TestEveryTabHasANumberAndASeatInTheBar(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	base := Model{w: 140, h: 30, states: demoStates(now), fetchedAt: now}

	for i := 0; i < int(tabCount); i++ {
		m := base
		next, _ := m.Update(press(string(rune('1' + i))))
		if got := next.(Model).tab; int(got) != i {
			t.Errorf("key %d reached tab %d, want %d", i+1, got, i)
		}
	}

	// The bar has four shapes; every one of them must name every tab.
	var styles []tabStyle
	for _, counts := range []bool{true, false} {
		for _, numbers := range []bool{true, false} {
			styles = append(styles, tabStyle{counts: counts, numbers: numbers})
		}
	}
	for _, style := range styles {
		rows := append([]string{base.tabRow(style)}, base.tabRowsTwo(style)...)
		bar := strings.Join(rows, "\n")
		for _, name := range tabNames {
			if !strings.Contains(bar, name) {
				t.Errorf("style %+v hides the %s tab", style, name)
			}
		}
	}
}

func TestWindowKeepsTheScrollInsideTheBody(t *testing.T) {
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = strings.Repeat("x", 3)
	}

	top := windowLines(lines, 0, 5)
	if len(top) != 5 {
		t.Fatalf("window lines = %d, want 5", len(top))
	}
	if !strings.Contains(top[4], "1–4 of 20") {
		t.Errorf("the hint should say where we are, got %q", top[4])
	}

	end := windowLines(lines, 1<<20, 5)
	if !strings.Contains(end[4], "17–20 of 20") {
		t.Errorf("a huge offset must clamp to the end, got %q", end[4])
	}

	short := []string{"a", "b"}
	if got := windowLines(short, 3, 10); len(got) != 2 {
		t.Errorf("a body that fits must be returned untouched, got %d lines", len(got))
	}
}

func TestWheelScrollsThePaneUnderTheMouse(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 120, h: 30, states: twoStates(now), fetchedAt: now, focus: focusDetail}

	next, _ := m.Update(tea.MouseMsg{X: 100, Y: 10, Button: tea.MouseButtonWheelDown})
	got := next.(Model)
	if got.diffOffset != 3 {
		t.Errorf("wheel over the pane should scroll it: offset=%d", got.diffOffset)
	}
	if got.sel != 0 {
		t.Errorf("wheel over the pane must not move the selection: sel=%d", got.sel)
	}

	next, _ = m.Update(tea.MouseMsg{X: 5, Y: 10, Button: tea.MouseButtonWheelDown})
	got = next.(Model)
	if got.sel != 1 {
		t.Errorf("wheel over the list should move the selection: sel=%d", got.sel)
	}
}
