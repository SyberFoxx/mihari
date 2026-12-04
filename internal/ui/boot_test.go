package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func TestBootRevealHoldsTheScreenAndSkipsOnAKey(t *testing.T) {
	m := Model{
		w: 100, h: 24,
		roots:     []string{"/home/ramses", "/mnt/backup"},
		loading:   true,
		bootStart: time.Now(),
	}
	if !m.booting() {
		t.Fatal("a fresh model should be booting")
	}

	out := m.View()
	if !strings.Contains(out, "mihari") {
		t.Error("the reveal should draw the wordmark")
	}
	if !strings.Contains(out, "/home/ramses") || !strings.Contains(out, "/mnt/backup") {
		t.Errorf("the reveal should count the roots:\n%s", out)
	}
	if !strings.Contains(out, "scanning 2 roots") {
		t.Errorf("the reveal should say what it is scanning:\n%s", out)
	}

	lines := strings.Split(out, "\n")
	if len(lines) != m.h {
		t.Fatalf("%d lines, want %d", len(lines), m.h)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("boot line %d: width %d, want %d", i, got, m.w)
		}
	}

	// Any key gets out of the way; q still quits.
	next, _ := m.Update(press("x"))
	if next.(Model).booting() {
		t.Error("a key should skip the reveal")
	}
}

func TestBootGivesUpTheScreenWhenTheScanEnds(t *testing.T) {
	old := Model{bootStart: time.Now().Add(-2 * time.Second), loading: true}
	if !old.booting() {
		t.Error("a scan that is still running keeps the reveal up past the minimum")
	}

	done := Model{bootStart: time.Now().Add(-2 * time.Second), loading: false}
	if done.booting() {
		t.Error("a finished scan should hand the screen to the panel")
	}

	if (Model{}).booting() {
		t.Error("a model without a start time never boots (tests and snapshots)")
	}
}

func TestEmptyMachineShowsTheRadar(t *testing.T) {
	m := Model{w: 100, h: 24, cfgPath: "/home/x/.config/mihari/config.json"}

	out := m.View()
	if len(strings.Split(out, "\n")) != m.h {
		t.Fatalf("empty state should fill the screen")
	}
	if !strings.Contains(out, "◉") {
		t.Errorf("the empty state should draw the radar:\n%s", out)
	}
	if !strings.Contains(out, "no repositories found") || !strings.Contains(out, "config.json") {
		t.Errorf("the empty state should name the problem and the fix:\n%s", out)
	}
	for i, line := range strings.Split(out, "\n") {
		if got := lipgloss.Width(line); got != m.w {
			t.Errorf("empty line %d: width %d, want %d", i, got, m.w)
		}
	}
}
