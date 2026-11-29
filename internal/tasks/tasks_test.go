package tasks

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, repo, name, body string) {
	t.Helper()
	dir := filepath.Join(repo, "odd", "tasks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const document = `# feature

## Specs

S1. something

## Tasks

- T1 — S1 — Reorder the sections — inline — HECHO
- T2 — S1 — Write the missing chapter — inline — PENDIENTE
- T3 — S1 — Ship the installer — delegated — shipped 0.9.0
- [ ] a bare checkbox anywhere
- [x] a finished checkbox

## Log

- L1: this is a log line and must not become a task
`

func TestReadCollectsCheckboxesAndTaskLines(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, "feature.md", document)

	list := Read(repo)
	if len(list.Items) != 5 {
		t.Fatalf("got %d items, want 5: %+v", len(list.Items), list.Items)
	}
	if list.Pending() != 2 {
		t.Errorf("pending = %d, want 2 (T2 and the open checkbox)", list.Pending())
	}
	if list.Done() != 3 {
		t.Errorf("done = %d, want 3", list.Done())
	}
	if len(list.Sources) != 1 || list.Sources[0] != "odd/tasks/feature.md" {
		t.Errorf("sources = %v", list.Sources)
	}
	for _, item := range list.Items {
		if item.Text == "" {
			t.Error("an item came back with no text")
		}
		if len(item.Text) > 3 && item.Text[:3] == "L1:" {
			t.Errorf("the log leaked into the tasks: %q", item.Text)
		}
	}
}

func TestReadSurvivesAMissingDirectory(t *testing.T) {
	list := Read(t.TempDir())
	if len(list.Items) != 0 {
		t.Errorf("got %d items, want none", len(list.Items))
	}
	if list.Pending() != 0 || list.Done() != 0 {
		t.Error("empty counts should be zero")
	}
}

func TestCheckboxHandlesEveryBullet(t *testing.T) {
	for _, tc := range []struct {
		line string
		done bool
		ok   bool
	}{
		{"- [ ] one", false, true},
		{"* [x] two", true, true},
		{"+ [X] three", true, true},
		{"- [ ] ", false, false},
		{"- not a checkbox", false, false},
	} {
		text, done, ok := checkbox(tc.line)
		if ok != tc.ok {
			t.Errorf("%q: ok = %v, want %v", tc.line, ok, tc.ok)
			continue
		}
		if ok && done != tc.done {
			t.Errorf("%q: done = %v, want %v", tc.line, done, tc.done)
		}
		if ok && text == "" {
			t.Errorf("%q: empty text", tc.line)
		}
	}
}
