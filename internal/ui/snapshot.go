package ui

import (
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

// Snapshot renders one frame as plain ANSI text, for docs and screenshots.
// It loads the details the panel would load lazily, so the frame is complete.
func Snapshot(states []gitx.State, cfgPath string, w, h int) string {
	// A screenshot must not depend on the terminal it was taken from.
	lipgloss.SetColorProfile(termenv.TrueColor)

	for i := range states {
		states[i].LoadBranches()
		states[i].LoadNumstat()
	}

	m := Model{
		w: w, h: h,
		states:    states,
		fetchedAt: time.Now(),
		cfgPath:   cfgPath,
		sortMode:  sortActivity,
	}
	m.sortStates()

	// A screenshot is worth most on the busiest repository.
	busiest, best := 0, -1
	for i, st := range m.states {
		if total := sumDaily(st.Daily); total > best {
			busiest, best = i, total
		}
	}
	m.sel = busiest

	if len(states) > 0 {
		m.readmeFor = states[0].Path
		if len(states[0].Files) > 0 {
			m.diffFor = states[0].Files[0].Path
			m.diffBody = gitx.Diff(states[0].Path, states[0].Files[0].Path, states[0].Files[0].Untracked)
		}
	}
	return m.View()
}
