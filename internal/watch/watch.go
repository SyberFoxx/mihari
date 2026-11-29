// Package watch turns filesystem events into one debounced signal, so the
// panel can refresh when a repository actually changes instead of polling.
package watch

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// quiet is how long to wait after the last event before reporting a change.
const quiet = 400 * time.Millisecond

// Watcher reports one signal per burst of edits.
type Watcher struct {
	Events <-chan struct{}
	out    chan struct{}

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

	out := make(chan struct{}, 1)
	w := &Watcher{Events: out, out: out, inner: inner}
	go w.loop()
	return w, nil
}

func (w *Watcher) loop() {
	var timer *time.Timer
	var fire <-chan time.Time

	for {
		select {
		case _, ok := <-w.inner.Events:
			if !ok {
				return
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
			case w.out <- struct{}{}:
			default:
			}

		case _, ok := <-w.inner.Errors:
			if !ok {
				return
			}
		}
	}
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
