// Package watch turns filesystem events into one debounced signal, so the
// panel can refresh when a repository actually changes instead of polling.
package watch

import (
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// quiet is how long to wait after the last event before reporting a change.
const quiet = 400 * time.Millisecond

// Change is one debounced burst of edits and the repository it came from.
type Change struct {
	Repo string // base name of the repository, when it can be resolved
}

// Watcher reports one signal per burst of edits.
type Watcher struct {
	Events <-chan Change
	out    chan Change
	repos  []string

	inner *fsnotify.Watcher
	once  sync.Once
}

// New watches the git directory of every repository given.
func New(repoPaths []string) (*Watcher, error) {
	inner, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	for _, repo := range repoPaths {
		for _, sub := range []string{"", "refs", "refs/heads", "logs"} {
			// A worktree has .git as a file, and Add fails: that repository
			// simply falls back to the manual rescan.
			_ = inner.Add(filepath.Join(repo, ".git", filepath.FromSlash(sub)))
		}
	}

	out := make(chan Change, 1)
	w := &Watcher{Events: out, out: out, repos: repoPaths, inner: inner}
	go w.loop()
	return w, nil
}

func (w *Watcher) loop() {
	var timer *time.Timer
	var fire <-chan time.Time
	var last string

	for {
		select {
		case event, ok := <-w.inner.Events:
			if !ok {
				return
			}
			if event.Name != "" {
				last = event.Name
			}
			if timer == nil {
				timer = time.NewTimer(quiet)
				fire = timer.C
			} else {
				timer.Reset(quiet)
			}

		case <-fire:
			timer = nil
			fire = nil
			select {
			case w.out <- Change{Repo: w.repoName(last)}:
			default:
			}

		case _, ok := <-w.inner.Errors:
			if !ok {
				return
			}
		}
	}
}

// repoName maps a changed path back to the repository that owns it. The
// longest match wins, so a repository nested inside another reports itself.
func (w *Watcher) repoName(path string) string {
	best := ""
	for _, repo := range w.repos {
		if path == repo || strings.HasPrefix(path, repo+string(filepath.Separator)) {
			if len(repo) > len(best) {
				best = repo
			}
		}
	}
	if best == "" {
		return ""
	}
	return filepath.Base(best)
}

// Close stops watching.
func (w *Watcher) Close() {
	if w == nil {
		return
	}
	w.once.Do(func() {
		close(w.out)
		_ = w.inner.Close()
	})
}
