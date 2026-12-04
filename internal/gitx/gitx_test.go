package gitx

import (
	"fmt"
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

func TestBucketHoursCountsTheLocalClock(t *testing.T) {
	stamps := []int64{
		time.Date(2026, 12, 4, 22, 15, 0, 0, time.Local).Unix(),
		time.Date(2026, 12, 4, 22, 45, 0, 0, time.Local).Unix(),
		time.Date(2026, 12, 4, 9, 5, 0, 0, time.Local).Unix(),
	}

	hours := bucketHours(stamps)
	if len(hours) != 24 {
		t.Fatalf("hours = %d, want 24", len(hours))
	}
	if hours[22] != 2 || hours[9] != 1 {
		t.Errorf("hours[22]=%d hours[9]=%d, want 2 and 1", hours[22], hours[9])
	}
}

func TestParseLanguagesKeepsTheBiggestAndFoldsTheRest(t *testing.T) {
	langs := ParseLanguages([]string{
		"main.go", "ui/model.go", "ui/view.go",
		"README.md", "docs/themes.md",
		"app.ts", "Dockerfile", "script.py", "lib.rs", "weird.zzz",
	})

	want := []Language{
		{Name: "Go", Files: 3},
		{Name: "Markdown", Files: 2},
		{Name: "Docker", Files: 1},
		{Name: "Python", Files: 1},
		{Name: "Rust", Files: 1},
		{Name: "other", Files: 2},
	}
	if len(langs) != len(want) {
		t.Fatalf("got %d languages, want %d: %+v", len(langs), len(want), langs)
	}
	for i := range want {
		if langs[i] != want[i] {
			t.Errorf("language %d = %+v, want %+v", i, langs[i], want[i])
		}
	}

	// "other" already in the top five absorbs the tail instead of appearing
	// twice.
	paths := make([]string, 0, 20)
	for i := 0; i < 10; i++ {
		paths = append(paths, fmt.Sprintf("x%d.zzz", i))
	}
	for i := 0; i < 3; i++ {
		paths = append(paths, fmt.Sprintf("m%d.md", i))
	}
	paths = append(paths, "main.go")
	withOther := ParseLanguages(paths)
	others := 0
	for _, lang := range withOther {
		if lang.Name == "other" {
			others++
		}
	}
	if others != 1 {
		t.Errorf("other appeared %d times: %+v", others, withOther)
	}

	// Name-only files are named, not left to their extension.
	if got := languageOf("Makefile"); got != "Make" {
		t.Errorf("Makefile = %q", got)
	}
	if got := languageOf("Dockerfile"); got != "Docker" {
		t.Errorf("Dockerfile = %q", got)
	}
}
