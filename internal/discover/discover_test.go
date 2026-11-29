package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func mkRepo(t *testing.T, root, rel string, dotGitIsFile bool) string {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
	dot := filepath.Join(p, ".git")
	if dotGitIsFile {
		if err := os.WriteFile(dot, []byte("gitdir: /elsewhere\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", dot, err)
		}
		return p
	}
	if err := os.MkdirAll(filepath.Join(dot, "objects"), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dot, err)
	}
	return p
}

func names(repos []Repo) map[string]bool {
	out := make(map[string]bool, len(repos))
	for _, r := range repos {
		out[r.Name] = true
	}
	return out
}

func TestFindFindsReposAndSkipsIgnoredAndNested(t *testing.T) {
	root := t.TempDir()

	mkRepo(t, root, "alpha", false)
	mkRepo(t, root, filepath.Join("Proyectos", "beta"), false)
	mkRepo(t, root, filepath.Join("alpha", "vendor", "inner"), false)
	mkRepo(t, root, filepath.Join("node_modules", "gamma"), false)
	// a worktree or submodule checkout has .git as a file, not a directory
	mkRepo(t, root, "worktree-repo", true)

	repos, _ := Find([]string{root}, []string{"node_modules"})
	got := names(repos)

	for _, want := range []string{"alpha", "beta", "worktree-repo"} {
		if !got[want] {
			t.Errorf("missing repo %q in %v", want, got)
		}
	}
	if got["gamma"] {
		t.Errorf("ignored directory was scanned: %v", got)
	}
	if got["inner"] {
		t.Errorf("nested repo inside a repo must not be reported: %v", got)
	}
}

func TestFindReportsGroupAsParentDirectory(t *testing.T) {
	root := t.TempDir()
	mkRepo(t, root, filepath.Join("Proyectos", "beta"), false)

	repos, _ := Find([]string{root}, nil)
	if len(repos) != 1 {
		t.Fatalf("want 1 repo, got %d", len(repos))
	}
	if repos[0].Group != "Proyectos" {
		t.Errorf("group = %q, want Proyectos", repos[0].Group)
	}
}

func TestFindSurvivesAMissingRoot(t *testing.T) {
	repos, warnings := Find([]string{filepath.Join(t.TempDir(), "does-not-exist")}, nil)
	if len(repos) != 0 {
		t.Fatalf("want no repos, got %d", len(repos))
	}
	if len(warnings) == 0 {
		t.Error("a missing root should produce a warning")
	}
}
