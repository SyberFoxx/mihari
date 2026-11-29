// Package discover finds git repositories on disk without running git.
package discover

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Repo is a repository found on disk.
type Repo struct {
	Path  string
	Name  string
	Group string
}

// Find walks every root and returns the repositories it finds, deepest first.
// A directory that is a repository is reported and not descended into, so a
// vendored or nested checkout is never counted twice. Ignored names are never
// entered at all.
func Find(roots, ignore []string) ([]Repo, []string) {
	skip := make(map[string]bool, len(ignore))
	for _, name := range ignore {
		skip[name] = true
	}

	var (
		repos    []Repo
		warnings []string
	)
	seen := make(map[string]bool)

	for _, root := range roots {
		root = expandHome(root)
		info, err := os.Stat(root)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", root, err))
			continue
		}
		if !info.IsDir() {
			continue
		}

		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 || !d.IsDir() {
				return nil
			}
			if path != root && skip[d.Name()] {
				return filepath.SkipDir
			}
			if !isRepo(path) {
				return nil
			}
			key := path
			if real, err := filepath.EvalSymlinks(path); err == nil {
				key = real
			}
			if !seen[key] {
				seen[key] = true
				repos = append(repos, Repo{
					Path:  path,
					Name:  filepath.Base(path),
					Group: group(path),
				})
			}
			return filepath.SkipDir
		})
	}

	sort.Slice(repos, func(i, j int) bool {
		if repos[i].Group != repos[j].Group {
			return repos[i].Group < repos[j].Group
		}
		return strings.ToLower(repos[i].Name) < strings.ToLower(repos[j].Name)
	})
	return repos, warnings
}

// isRepo reports whether path holds a git directory or a gitdir file, the
// shape a worktree or submodule checkout has.
func isRepo(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}

func group(path string) string {
	parent := filepath.Dir(path)
	if home, err := os.UserHomeDir(); err == nil && parent == home {
		return "~"
	}
	return filepath.Base(parent)
}

func expandHome(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/"))
}
