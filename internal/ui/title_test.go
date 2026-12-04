package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func TestWindowTitleSaysWhatMatters(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	if got := (Model{}).windowTitle(); got != "mihari" {
		t.Errorf("empty title = %q, want mihari", got)
	}
	if got := (Model{loading: true}).windowTitle(); got != "mihari · scanning" {
		t.Errorf("scanning title = %q", got)
	}

	// demoStates is dirty, ahead and therefore needs a decision.
	busy := Model{states: demoStates(now), fetchedAt: now}
	if got := busy.windowTitle(); got != "mihari · 1 need attention" {
		t.Errorf("attention title = %q", got)
	}

	clean := gitx.State{Name: "clean", Branch: "main", Upstream: "origin/main",
		Last: gitx.Commit{When: now}}
	if got := (Model{states: []gitx.State{clean}, fetchedAt: now}).windowTitle(); got != "mihari · 1 repo" {
		t.Errorf("clean title = %q", got)
	}
	if got := (Model{states: []gitx.State{clean, clean}, fetchedAt: now}).windowTitle(); got != "mihari · 2 repos" {
		t.Errorf("clean title = %q", got)
	}
}

func TestNotificationCarriesTheRepository(t *testing.T) {
	var out bytes.Buffer
	previous := notifyOut
	notifyOut = &out
	defer func() {
		notifyOut = previous
		SetNotifications(false)
	}()

	SetNotifications(false)
	if cmd := notifyChange("downlink"); cmd != nil {
		t.Error("notifications are off by default; no command should be produced")
	}

	SetNotifications(true)
	cmd := notifyChange("downlink")
	if cmd == nil {
		t.Fatal("a notification should produce a command")
	}
	cmd()

	got := out.String()
	if !strings.Contains(got, "\x1b]9;mihari: downlink changed\x07") {
		t.Errorf("OSC 9 = %q", got)
	}

	out.Reset()
	notifyChange("")()
	if !strings.Contains(out.String(), "a repository changed") {
		t.Errorf("an unknown repository should still notify, got %q", out.String())
	}
}
