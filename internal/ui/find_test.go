package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/gitx"
	"github.com/SyberFoxx/mihari/internal/tasks"
)

func TestFindCrossesRepositoriesCommitsAndTasks(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	states := demoStates(now)
	states[0].Recent = []gitx.Commit{{
		Hash: "abc1234", Author: "Ramses", Subject: "fix: the auth bug", When: now,
	}}

	m := Model{w: 120, h: 30, states: states, fetchedAt: now}
	next, _ := m.Update(press("ctrl+f"))
	m = next.(Model)
	if m.mode != modeSearch {
		t.Fatalf("ctrl+f should open the search, mode = %d", m.mode)
	}

	m.findTasks = map[int][]tasks.Item{
		0: {{Text: "fix the task reader", Source: "odd/tasks/x.md"}},
	}

	next, _ = m.Update(press("fix"))
	m = next.(Model)

	hits := m.findHits()
	if len(hits) != 2 {
		t.Fatalf("hits = %+v, want the commit and the task", hits)
	}
	if hits[0].kind != findCommit || hits[0].where != "downlink" {
		t.Errorf("first hit = %+v", hits[0])
	}
	if hits[1].kind != findTask || hits[1].where != "downlink" {
		t.Errorf("second hit = %+v", hits[1])
	}

	// Enter opens the commit in History, on the repository that owns it.
	next, _ = m.Update(press("enter"))
	got := next.(Model)
	if got.mode != modeNormal || got.tab != tabHistory || got.commitSel != 0 {
		t.Errorf("after enter: mode=%d tab=%d commit=%d", got.mode, got.tab, got.commitSel)
	}

	// The overlay keeps the exact frame width while it is open.
	open := Model{
		w: 120, h: 30, states: states, fetchedAt: now,
		mode: modeSearch, findQuery: "fix",
		findTasks: map[int][]tasks.Item{0: {{Text: "fix the task reader"}}},
	}
	lines := strings.Split(open.View(), "\n")
	for i, line := range lines[:len(lines)-1] {
		if got := lipgloss.Width(line); got != open.w {
			t.Errorf("find line %d: width %d, want %d", i, got, open.w)
		}
	}
}

func TestFindEscLeavesAndEmptySearchIsQuiet(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	m := Model{w: 120, h: 30, states: demoStates(now), fetchedAt: now, mode: modeSearch}

	if hits := m.findHits(); len(hits) != 0 {
		t.Errorf("an empty query should match nothing, got %+v", hits)
	}

	next, _ := m.Update(press("esc"))
	if next.(Model).mode != modeNormal {
		t.Error("esc should close the search")
	}
}

func TestFindBoxFitsTheScreen(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	st := demoStates(now)[0]
	st.Recent = nil
	for i := 0; i < 40; i++ {
		st.Recent = append(st.Recent, gitx.Commit{
			Hash: "abc1234", Subject: "fix: a matching commit", When: now,
		})
	}

	m := Model{w: 100, h: 24, states: []gitx.State{st}, fetchedAt: now,
		mode: modeSearch, findQuery: "fix"}

	box := m.findBox()
	if len(box) > m.h {
		t.Errorf("the find box is %d rows in a %d-row terminal", len(box), m.h)
	}
	for i, line := range box {
		if got := lipgloss.Width(line); got > m.w {
			t.Errorf("find line %d: width %d, wider than %d", i, got, m.w)
		}
	}
}
