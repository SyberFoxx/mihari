package ui

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

var update = flag.Bool("update", false, "rewrite the golden frame")

// TestFrameGolden pins the whole panel: any border, column or section that
// drifts fails here instead of shipping.
func TestFrameGolden(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	// The frame must not depend on the palette another test left behind.
	SetBorder("auto")
	SetTheme("starlight")

	states := demoStates(now)
	states = append(states, gitx.State{
		Path: "/home/ramses/Proyectos/nerea", Name: "nerea", Group: "Proyectos",
		Branch: "main", Upstream: "origin/main", Ahead: 2, Dirty: 3, Modified: 2, Untracked: 1,
		WeekCounts: []int{0, 1, 0, 2, 5, 3, 0, 0, 1, 0, 0, 4},
		Daily:      map[string]int{"2026-11-28": 2, "2026-11-20": 1},
	})

	got := stripANSI(snapshotText(states, "/home/ramses/.config/mihari/config.json", 110, 26, now))

	golden := filepath.Join("testdata", "frame.golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Log("golden frame rewritten")
		return
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("missing golden file, run: go test ./internal/ui -update  (%v)", err)
	}
	if got != string(want) {
		t.Errorf("the frame changed.\nrun: go test ./internal/ui -update\nthen review the diff.\n\n--- got ---\n%s", got)
	}
}
