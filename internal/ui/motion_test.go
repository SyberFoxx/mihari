package ui

import (
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestMotionOffKeepsThePanelStill(t *testing.T) {
	m := Model{}
	if m.motionTick() != nil {
		t.Error("with motion off there should be no frame clock")
	}

	m.scroll(5)
	if m.diffOffset != 5 {
		t.Errorf("without motion the offset should move at once, got %d", m.diffOffset)
	}
	if m.diffGoal != 0 {
		t.Errorf("without motion no target should be stored, got %d", m.diffGoal)
	}

	// The spinner is the other clock: once nothing is loading it stops.
	m.spinner = spinner.New()
	if _, cmd := m.Update(spinner.TickMsg{}); cmd != nil {
		t.Error("an idle panel should not schedule another spinner frame")
	}

	m.loading = true
	if _, cmd := m.Update(spinner.TickMsg{}); cmd == nil {
		t.Error("a scan should keep the spinner running")
	}
}

func TestMotionEasesTheScroll(t *testing.T) {
	m := Model{motion: true}
	m.scroll(12)
	if m.diffOffset != 0 || m.diffGoal != 12 {
		t.Fatalf("the scroll should become a target first: offset=%d goal=%d", m.diffOffset, m.diffGoal)
	}

	steps := 0
	for m.diffOffset != m.diffGoal && steps < 60 {
		m.stepScroll()
		steps++
	}
	if m.diffOffset != 12 {
		t.Fatalf("the offset stopped at %d, want 12", m.diffOffset)
	}
	if steps < 3 {
		t.Errorf("the scroll was not eased: it arrived in %d frames", steps)
	}

	// The readme has its own offset and its own target.
	readme := Model{motion: true, tab: tabReadme}
	readme.scroll(6)
	if readme.readmeOffset != 0 || readme.readmeGoal != 6 {
		t.Fatalf("readme target = %d/%d, want 0/6", readme.readmeOffset, readme.readmeGoal)
	}
	readme.stepScroll()
	if readme.readmeOffset == 0 || readme.readmeOffset >= 6 {
		t.Errorf("the readme should ease, not jump: %d", readme.readmeOffset)
	}
	for readme.readmeOffset != 6 {
		readme.stepScroll()
	}
}

func TestScrollResetDropsTheTarget(t *testing.T) {
	m := Model{motion: true}
	m.scroll(9)
	m.scrollReset()
	if m.diffOffset != 0 || m.diffGoal != 0 {
		t.Errorf("reset left offset/goal at %d/%d", m.diffOffset, m.diffGoal)
	}
}

func TestGradientDriftWrapsWithoutAJump(t *testing.T) {
	// Without a colour profile lipgloss renders plain text, and two different
	// gradients would compare equal.
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(previous)

	from, to := "#ff79c6", "#2ec4b6"

	if got, want := gradientPhase("mihari", from, to, 0), gradient("mihari", from, to); got != want {
		t.Error("phase zero must be the static gradient")
	}
	if gradientPhase("mihari", from, to, 0.5) == gradient("mihari", from, to) {
		t.Error("a shifted phase should paint different colours")
	}
	if gradientPhase("mihari", from, to, 2) != gradient("mihari", from, to) {
		t.Error("a full cycle should come back to the start")
	}
}
