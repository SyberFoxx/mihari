package gitx

import (
	"testing"
	"time"
)

func TestParseStatus(t *testing.T) {
	data := []byte(
		"# branch.oid abc123\x00" +
			"# branch.head main\x00" +
			"# branch.upstream origin/main\x00" +
			"# branch.ab +3 -2\x00" +
			"1 .M N... 100644 100644 100644 aaa bbb src/x.go\x00" +
			"2 R. N... 100644 100644 100644 aaa bbb R100 new.go\x00old.go\x00" +
			"? notas.md\x00" +
			"1 D. N... 100644 100644 100644 aaa bbb gone.md\x00" +
			"u UU N... 100644 100644 100644 100644 a b c conflicted.md\x00")

	si, err := parseStatus(data)
	if err != nil {
		t.Fatalf("parseStatus: %v", err)
	}
	if si.Branch != "main" || si.Detached {
		t.Errorf("branch = %q detached = %v", si.Branch, si.Detached)
	}
	if si.Upstream != "origin/main" {
		t.Errorf("upstream = %q", si.Upstream)
	}
	if si.Ahead != 3 || si.Behind != 2 {
		t.Errorf("ahead/behind = %d/%d", si.Ahead, si.Behind)
	}
	if si.Dirty != 5 {
		t.Errorf("dirty = %d, want 5", si.Dirty)
	}

	kinds := map[string]byte{}
	for _, f := range si.Files {
		kinds[f.Path] = f.Kind
	}
	want := map[string]byte{
		"src/x.go":      'M',
		"new.go":        'R',
		"notas.md":      '?',
		"gone.md":       'D',
		"conflicted.md": 'U',
	}
	for path, kind := range want {
		if kinds[path] != kind {
			t.Errorf("%s kind = %q, want %q", path, kinds[path], kind)
		}
	}
	for _, f := range si.Files {
		if f.Path == "new.go" && f.Orig != "old.go" {
			t.Errorf("rename source = %q, want old.go", f.Orig)
		}
	}
	if si.Conflicts != 1 {
		t.Errorf("conflicts = %d, want 1", si.Conflicts)
	}
}

func TestParseStatusDetachedHead(t *testing.T) {
	data := []byte("# branch.head (detached)\x00# branch.oid deadbeef\x00")
	si, err := parseStatus(data)
	if err != nil {
		t.Fatalf("parseStatus: %v", err)
	}
	if !si.Detached {
		t.Error("expected detached head")
	}
	if si.OID != "deadbeef" {
		t.Errorf("oid = %q", si.OID)
	}
}

func TestBucketWeeksPutsRecentWorkLastAndIgnoresOld(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	week := int64(7 * 24 * 3600)
	stamps := []int64{
		now.Unix(),
		now.Unix() - week,
		now.Unix() - 11*week,
		now.Unix() - 20*week, // outside the window
	}
	got := bucketWeeks(stamps, now, 12)
	if len(got) != 12 {
		t.Fatalf("len = %d, want 12", len(got))
	}
	if got[11] != 1 || got[10] != 1 || got[0] != 1 {
		t.Errorf("buckets = %v", got)
	}
	sum := 0
	for _, v := range got {
		sum += v
	}
	if sum != 3 {
		t.Errorf("sum = %d, want 3 (old stamp must be dropped)", sum)
	}
}

func TestBucketDailyKeepsLocalDatesAndDropsOldOnes(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	today := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local).Unix()
	threeAgo := time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local).Unix()
	tooOld := time.Date(2025, 1, 2, 9, 0, 0, 0, time.Local).Unix()

	got := bucketDaily([]int64{today, today, threeAgo, tooOld}, now, 365)
	if got["2026-11-29"] != 2 {
		t.Errorf("today = %d, want 2", got["2026-11-29"])
	}
	if got["2026-11-26"] != 1 {
		t.Errorf("three days ago = %d, want 1", got["2026-11-26"])
	}
	if _, ok := got["2025-01-02"]; ok {
		t.Error("a day outside the window must be dropped")
	}
}

func TestWeeklyCountsMatchesTheCalendarColumns(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local) // a Sunday
	daily := map[string]int{
		"2026-11-29": 2, // this week
		"2026-11-22": 1, // one week back
		"2026-11-01": 4, // four weeks back
	}

	got := WeeklyCounts(daily, now, 52)
	if len(got) != 52 {
		t.Fatalf("len = %d, want 52", len(got))
	}
	if got[51] != 2 {
		t.Errorf("current week = %d, want 2", got[51])
	}
	if got[50] != 1 {
		t.Errorf("last week = %d, want 1", got[50])
	}
	if got[47] != 4 {
		t.Errorf("four weeks back = %d, want 4", got[47])
	}
}
