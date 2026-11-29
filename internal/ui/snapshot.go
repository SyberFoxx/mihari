package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

// Snapshot renders one frame as ANSI text, for docs and screenshots. It loads
// the details the panel would load lazily, so the frame is complete.
func Snapshot(states []gitx.State, cfgPath string, w, h int) string {
	// A screenshot must not depend on the terminal it was taken from.
	lipgloss.SetColorProfile(termenv.TrueColor)

	for i := range states {
		states[i].LoadBranches()
		states[i].LoadNumstat()
	}

	return snapshotText(states, cfgPath, w, h, time.Now())
}

// snapshotText renders a deterministic frame: no git calls, no clock.
func snapshotText(states []gitx.State, cfgPath string, w, h int, now time.Time) string {
	m := Model{
		w: w, h: h,
		states:    states,
		fetchedAt: now,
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
	if len(m.states) > 0 {
		m.sel = busiest
	}

	return m.View()
}

// stripANSI drops the escapes so a frame can be compared or read.
func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			i = ansiEnd(s, i)
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func splitLines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}
