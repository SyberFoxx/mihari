package scan

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.email=test@example.com", "-c", "user.name=Test"}, args...)
	cmd := exec.Command("git", full...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestAllFindsAndReadsARepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	root := t.TempDir()
	repo := filepath.Join(root, "demo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}

	git(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "file.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-m", "first commit")

	states, warnings := All(Options{Roots: []string{root}}, time.Now())
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(states) != 1 {
		t.Fatalf("got %d repositories, want 1", len(states))
	}

	st := states[0]
	if st.Name != "demo" || st.Branch != "main" {
		t.Errorf("name/branch = %q/%q", st.Name, st.Branch)
	}
	if st.Dirty != 0 {
		t.Errorf("a fresh commit should leave a clean tree, dirty = %d", st.Dirty)
	}
	if st.Last.Subject != "first commit" {
		t.Errorf("last commit = %q", st.Last.Subject)
	}
	if st.Err != "" {
		t.Errorf("unexpected error: %s", st.Err)
	}

	// A dirty file must show up, and the daily buckets must have today.
	if err := os.WriteFile(filepath.Join(repo, "file.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	states, _ = All(Options{Roots: []string{root}}, time.Now())
	if states[0].Dirty != 1 {
		t.Errorf("dirty = %d, want 1", states[0].Dirty)
	}
	if len(states[0].Daily) == 0 {
		t.Error("the commit of today should land in the daily buckets")
	}
}

func TestAllSurvivesAnEmptyRootSet(t *testing.T) {
	states, warnings := All(Options{Roots: []string{filepath.Join(t.TempDir(), "nope")}}, time.Now())
	if len(states) != 0 {
		t.Fatalf("got %d repositories, want 0", len(states))
	}
	if len(warnings) == 0 {
		t.Error("a missing root should be reported")
	}
}
