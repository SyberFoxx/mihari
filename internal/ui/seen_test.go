package ui

import (
	"strings"
	"testing"
	"time"
)

func TestNewMarkerFollowsTheWatermark(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	states := twoStates(now)
	states[0].OID = "aaa"
	states[1].OID = "bbb"

	m := Model{w: 120, h: 30, states: states, fetchedAt: now,
		seen: map[string]string{states[0].Path: "aaa"}}

	if m.isNew(m.states[0]) {
		t.Error("a repository at the commit that was seen is not new")
	}
	if m.isNew(m.states[1]) {
		t.Error("a repository that was never opened has no visit to be newer than")
	}

	m.states[0].OID = "aab"
	if !m.isNew(m.states[0]) {
		t.Error("a moved repository should be new")
	}

	// The dot is drawn for unselected rows, not for the one under the cursor.
	m.sel = 1
	if out := m.View(); !strings.Contains(out, "● downlink") {
		t.Errorf("a moved repository should carry the new dot:\n%s", out)
	}

	// Selecting it clears the dot and persists the new watermark.
	persisted := ""
	m.onSeen = func(path, oid string) { persisted = path + "@" + oid }
	model, _ := m.selectRepo(0)
	m = model.(Model)
	if m.isNew(m.states[0]) {
		t.Error("selecting a repository should consume its new marker")
	}
	if persisted != m.states[0].Path+"@aab" {
		t.Errorf("persisted = %q", persisted)
	}
}
