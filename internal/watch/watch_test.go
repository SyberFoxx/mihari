package watch

import (
	"path/filepath"
	"testing"
)

func TestRepoNameMapsAPathBackToItsRepository(t *testing.T) {
	root := filepath.FromSlash("/home/x/Proyectos")
	nested := filepath.Join(root, "nested")
	w := &Watcher{repos: []string{root, nested}}

	for _, tc := range []struct {
		path, want string
	}{
		{filepath.Join(root, ".git", "refs", "heads", "main"), "Proyectos"},
		{filepath.Join(nested, ".git", "index"), "nested"},
		{filepath.Join(root, "other", ".git", "logs", "HEAD"), "Proyectos"},
		{filepath.FromSlash("/somewhere/else/.git/HEAD"), ""},
	} {
		if got := w.repoName(tc.path); got != tc.want {
			t.Errorf("repoName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}
