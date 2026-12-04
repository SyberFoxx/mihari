package cache

import (
	"os"
	"testing"
	"time"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func TestPutAndGetOnlyAnswerForTheSameCommit(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)

	c := New()
	history := gitx.History{
		Head:       "abc123",
		Recent:     []gitx.Commit{{Hash: "abc123", Subject: "one"}},
		WeekCounts: []int{0, 1},
		Daily:      map[string]int{"2026-11-29": 1},
		Hours:      make([]int, 24),
		Tag:        "v1.0.0",
	}
	c.Put("/repo", history)

	got, ok := c.Get("/repo", "abc123")
	if !ok {
		t.Fatal("the same commit must hit")
	}
	if got.Tag != "v1.0.0" || len(got.Recent) != 1 {
		t.Errorf("cached history came back wrong: %+v", got)
	}

	if _, ok := c.Get("/repo", "other"); ok {
		t.Error("a different commit must miss")
	}
	if _, ok := c.Get("/missing", "abc123"); ok {
		t.Error("an unknown repository must miss")
	}
	if _, ok := c.Get("/repo", ""); ok {
		t.Error("an empty head must miss")
	}

	// A cache written before the hourly clock must be recomputed, not shown
	// with a hole in the new tab.
	c.Put("/old", gitx.History{Head: "abc123"})
	if _, ok := c.Get("/old", "abc123"); ok {
		t.Error("a cache without the hourly buckets must miss")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)

	c := New()
	c.Put("/repo", gitx.History{
		Head:  "deadbeef",
		Daily: map[string]int{"2026-11-29": 3},
		Hours: make([]int, 24),
	})
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	back := Load()
	got, ok := back.Get("/repo", "deadbeef")
	if !ok {
		t.Fatal("the cache should survive a round trip")
	}
	if got.Daily["2026-11-29"] != 3 {
		t.Errorf("daily buckets lost: %+v", got.Daily)
	}
	if time.Since(back.At) > time.Minute {
		t.Errorf("timestamp not stored: %v", back.At)
	}
}

func TestLoadSurvivesABrokenFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)

	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir+"/mihari", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{ this is not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := Load()
	if c == nil || c.Entries == nil {
		t.Fatal("a broken cache must come back usable")
	}
	c.Put("/repo", gitx.History{Head: "abc", Hours: make([]int, 24)})
	if _, ok := c.Get("/repo", "abc"); !ok {
		t.Error("a broken cache must still accept writes")
	}
}

func TestSeenWatermarkSurvivesAndNeverLeaksItsMap(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)

	c := New()
	c.MarkSeen("/repo", "abc")
	c.MarkSeen("", "ignored")
	c.MarkSeen("/x", "")

	seen := c.SeenOIDs()
	if seen["/repo"] != "abc" || len(seen) != 1 {
		t.Fatalf("seen = %v, want only /repo", seen)
	}
	seen["/repo"] = "mutated"
	if c.SeenOIDs()["/repo"] != "abc" {
		t.Error("SeenOIDs must hand out a copy")
	}

	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	back := Load()
	if got := back.SeenOIDs()["/repo"]; got != "abc" {
		t.Errorf("watermark after a round trip = %q", got)
	}
}
