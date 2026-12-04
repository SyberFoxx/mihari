package ui

import (
	"strings"
	"testing"
	"time"
)

func TestFailingScopeKeepsOnlyBrokenPipelines(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	states := twoStates(now)
	states[0].CI = "failure"
	states[1].CI = "success"

	m := Model{states: states, scope: scopeFailing, fetchedAt: now}
	if visible := m.visible(); len(visible) != 1 || visible[0] != 0 {
		t.Errorf("failing scope = %v, want just the first repository", visible)
	}

	states[1].CI = "timed_out"
	if visible := m.visible(); len(visible) != 2 {
		t.Errorf("a timed out run is failing, got %v", visible)
	}

	states[0].CI = ""
	if visible := m.visible(); len(visible) != 1 {
		t.Errorf("a repository without CI must not show up under failing, got %v", visible)
	}

	if failingCI("success") || failingCI("") || !failingCI("cancelled") {
		t.Error("failingCI disagrees with the scope")
	}
}

func TestTheRowCarriesThePipelineMark(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	states := twoStates(now)
	states[0].CI = "failure"
	states[1].CI = "success"

	m := Model{w: 120, h: 30, states: states, fetchedAt: now, sel: 1}
	out := m.leftPane(46, 28)
	if !strings.Contains(out, "✗") {
		t.Errorf("a failed run should show a cross:\n%s", out)
	}
	if !strings.Contains(out, "✓") {
		t.Errorf("a green run should show a tick:\n%s", out)
	}
}
