package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.email=t@example.com", "-c", "user.name=T"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestLoadBranchesFindsUnmergedWorkAndStashes(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	repo := t.TempDir()
	gitIn(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-m", "first")

	// A branch whose work never came back to main.
	gitIn(t, repo, "checkout", "-b", "feature/abandoned")
	if err := os.WriteFile(filepath.Join(repo, "b.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-m", "work that stayed here")

	// A stash, the other place work goes to die.
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "stash", "push", "-m", "half an idea")

	gitIn(t, repo, "checkout", "main")

	st := Collect(repo, "demo", "tmp", time.Now(), nil)
	st.LoadBranches()

	if st.Base != "main" {
		t.Errorf("base = %q, want main", st.Base)
	}
	if len(st.Unmerged) != 1 || st.Unmerged[0].Name != "feature/abandoned" {
		t.Fatalf("unmerged = %+v, want feature/abandoned", st.Unmerged)
	}
	if len(st.Stashes) != 1 {
		t.Fatalf("stashes = %+v, want one", st.Stashes)
	}
	if st.Stashes[0].Subject == "" || st.Stashes[0].Ref == "" {
		t.Errorf("stash came back incomplete: %+v", st.Stashes[0])
	}
}
