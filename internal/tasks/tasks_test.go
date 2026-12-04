package tasks

import (
	"os"
	"path/filepath"
	"strings"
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

const wrappedDocument = `# feature

## Tasks

- [ ] T1. the first half of the sentence
  and the second half that used to be lost
- [ ] T2. a bullet with a nested item
  - [ ] nested cannot be absorbed
- T3 — S1 — a task line that wraps here
  — inline — PENDIENTE

A paragraph after the list must not be absorbed.

- [ ] T4. a last checkbox

  an indented paragraph after a blank line
`

func TestReadJoinsWrappedItems(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, "wrapped.md", wrappedDocument)

	list := Read(repo)

	var texts []string
	for _, item := range list.Items {
		texts = append(texts, item.Text)
	}
	joined := strings.Join(texts, "\n")

	if len(list.Items) != 5 {
		t.Fatalf("got %d items, want 5: %v", len(list.Items), texts)
	}
	if !strings.Contains(joined, "the first half of the sentence and the second half that used to be lost") {
		t.Errorf("a wrapped checkbox lost its second line: %v", texts)
	}
	if !strings.Contains(joined, "nested cannot be absorbed") {
		t.Errorf("a nested checkbox never became its own item: %v", texts)
	}
	if strings.Contains(joined, "nested cannot be absorbed\n") &&
		strings.Contains(texts[0], "nested") {
		t.Errorf("the nested checkbox was absorbed by its parent: %q", texts[0])
	}
	if !strings.Contains(joined, "a task line that wraps here — inline — PENDIENTE") {
		t.Errorf("a wrapped task line lost its second line: %v", texts)
	}
	if list.Pending() != 5 {
		t.Errorf("pending = %d, want 5", list.Pending())
	}
	for _, text := range texts {
		if strings.Contains(text, "must not be absorbed") {
			t.Errorf("prose leaked into an item: %q", text)
		}
		if strings.Contains(text, "indented paragraph after a blank line") {
			t.Errorf("a blank line did not end the item: %q", text)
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

func TestReadUnderstandsEnglishMarkers(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, "english.md", `# feature

## Tasks

- T1 — S1 — a finished thing — inline — done
- T2 — S1 — a thing in flight — inline — in progress
- T3 — S1 — a thing not started — inline — pending
- T4 — S1 — an exported task — delegated — shipped 1.2.0
`)

	list := Read(repo)
	if list.Pending() != 2 || list.Done() != 2 {
		t.Fatalf("pending=%d done=%d, want 2 and 2: %+v", list.Pending(), list.Done(), list.Items)
	}
}
