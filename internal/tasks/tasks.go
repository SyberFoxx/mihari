// Package tasks reads the pending work a repository declares about itself:
// the checkboxes and the task lines of odd/tasks/*.md.
package tasks

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Item is one piece of declared work.
type Item struct {
	Text   string
	Done   bool
	Source string
}

// List is everything a repository declares.
type List struct {
	Items   []Item
	Sources []string
}

// Pending counts the items still open.
func (l List) Pending() int {
	n := 0
	for _, item := range l.Items {
		if !item.Done {
			n++
		}
	}
	return n
}

// Done counts the finished ones.
func (l List) Done() int { return len(l.Items) - l.Pending() }

// Read collects the tasks of a repository. A missing odd/tasks is not an
// error: it means the repository does not declare work this way.
func Read(repoPath string) List {
	var list List

	for _, dir := range []string{"odd/tasks", "tasks"} {
		full := filepath.Join(repoPath, filepath.FromSlash(dir))
		entries, err := os.ReadDir(full)
		if err != nil {
			continue
		}
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
				names = append(names, entry.Name())
			}
		}
		sort.Strings(names)

		for _, name := range names {
			data, err := os.ReadFile(filepath.Join(full, name))
			if err != nil {
				continue
			}
			list.Sources = append(list.Sources, dir+"/"+name)
			list.Items = append(list.Items, parse(string(data), name)...)
		}
	}
	return list
}

// parse reads the Tasks section, plus any checkbox anywhere in the file.
func parse(document, source string) []Item {
	var (
		items   []Item
		section string
	)

	for _, raw := range strings.Split(document, "\n") {
		line := strings.TrimSpace(raw)

		if strings.HasPrefix(line, "#") {
			section = strings.TrimSpace(strings.TrimLeft(line, "#"))
			continue
		}
		if line == "" {
			continue
		}

		if text, done, ok := checkbox(line); ok {
			items = append(items, Item{Text: text, Done: done, Source: source})
			continue
		}
		if !strings.EqualFold(section, "Tasks") {
			continue
		}
		if text, done, ok := taskLine(line); ok {
			items = append(items, Item{Text: text, Done: done, Source: source})
		}
	}
	return items
}

// checkbox reads "- [ ] text" and "- [x] text".
func checkbox(line string) (string, bool, bool) {
	for _, prefix := range []string{"- [", "* [", "+ ["} {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		rest := line[len(prefix):]
		if len(rest) < 3 || rest[1] != ']' {
			return "", false, false
		}
		mark := rest[0]
		text := strings.TrimSpace(rest[2:])
		if text == "" {
			return "", false, false
		}
		return text, mark == 'x' || mark == 'X', true
	}
	return "", false, false
}

// taskLine reads "- T1 — S1,S2 — description — inline — HECHO".
func taskLine(line string) (string, bool, bool) {
	if !strings.HasPrefix(line, "- ") {
		return "", false, false
	}
	text := strings.TrimPrefix(line, "- ")
	if len(strings.Fields(text)) < 2 {
		return "", false, false
	}

	upper := strings.ToUpper(text)
	done := strings.Contains(upper, "HECHO") ||
		strings.Contains(upper, "SHIPPED") ||
		strings.Contains(upper, "[X]")
	pending := strings.Contains(upper, "PENDIENTE") ||
		strings.Contains(upper, "UNDESIGNED") ||
		strings.Contains(upper, "IN PROGRESS") ||
		strings.Contains(upper, "[ ]")

	if !done && !pending {
		return "", false, false
	}
	return text, done && !pending, true
}
