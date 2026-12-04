// Package cache remembers the expensive history of a repository, keyed by the
// commit it was read at. Status is never cached: a new file in the worktree
// does not touch .git, so a cached dirty count would lie.
package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

// File is the on-disk cache.
type File struct {
	mu      sync.Mutex
	Entries map[string]gitx.History `json:"entries"`
	Seen    map[string]string       `json:"seen,omitempty"`
	At      time.Time               `json:"at"`
}

// Path is ~/.cache/mihari/history.json.
func Path() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mihari", "history.json"), nil
}

// New returns an empty cache, ready to use.
func New() *File {
	return &File{Entries: map[string]gitx.History{}, Seen: map[string]string{}}
}

// Load reads the cache, returning an empty one when it is missing or broken.
func Load() *File {
	c := &File{Entries: map[string]gitx.History{}, Seen: map[string]string{}}

	path, err := Path()
	if err != nil {
		return c
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c
	}
	if err := json.Unmarshal(data, c); err != nil || c.Entries == nil {
		return &File{Entries: map[string]gitx.History{}, Seen: map[string]string{}}
	}
	if c.Seen == nil {
		c.Seen = map[string]string{}
	}
	return c
}

// Get returns the cached history for a repository when it matches the commit.
func (c *File) Get(repoPath, head string) (gitx.History, bool) {
	if c == nil || head == "" {
		return gitx.History{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.Entries[repoPath]
	if !ok || entry.Head != head {
		return gitx.History{}, false
	}
	// Caches written before the hourly clock have no Hours. Reading one would
	// leave a hole in the new tab until the next commit, so pay once instead.
	if len(entry.Hours) != 24 {
		return gitx.History{}, false
	}
	return entry, true
}

// SeenOIDs is a copy of the commit each repository was last looked at, so the
// panel can mark what moved since the last visit.
func (c *File) SeenOIDs() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()

	out := make(map[string]string, len(c.Seen))
	for path, oid := range c.Seen {
		out[path] = oid
	}
	return out
}

// MarkSeen remembers the commit a human just looked at.
func (c *File) MarkSeen(repoPath, oid string) {
	if c == nil || repoPath == "" || oid == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Seen == nil {
		c.Seen = map[string]string{}
	}
	c.Seen[repoPath] = oid
}

// Put stores the history of a repository.
func (c *File) Put(repoPath string, history gitx.History) {
	if c == nil || history.Head == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Entries == nil {
		c.Entries = map[string]gitx.History{}
	}
	c.Entries[repoPath] = history
	c.At = time.Now()
}

// Save writes the cache. A failure is not fatal: the next run just pays again.
func (c *File) Save() error {
	if c == nil {
		return nil
	}
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	c.mu.Lock()
	data, err := json.Marshal(c)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
