// Package scan discovers repositories and reads all of them concurrently.
package scan

import (
	"encoding/json"
	"os/exec"
	"sync"
	"time"

	"github.com/SyberFoxx/mihari/internal/cache"
	"github.com/SyberFoxx/mihari/internal/discover"
	"github.com/SyberFoxx/mihari/internal/gitx"
)

// workers bounds how many git processes run at once.
const workers = 8

// Options is everything a scan needs.
type Options struct {
	Roots  []string
	Ignore []string
	GitHub bool
	Full   bool // also load branches, stashes and per-file counts
	Cache  *cache.File
}

// All finds every repository under the configured roots and collects its state.
func All(opts Options, now time.Time) ([]gitx.State, []string) {
	repos, warnings := discover.Find(opts.Roots, opts.Ignore)
	states := make([]gitx.State, len(repos))

	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		go func(i int, repo discover.Repo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var prev *gitx.History
			if hit, ok := opts.Cache.Get(repo.Path, gitx.Head(repo.Path)); ok {
				prev = &hit
			}
			state := gitx.Collect(repo.Path, repo.Name, repo.Group, now, prev)
			opts.Cache.Put(repo.Path, state.HistorySnapshot())
			if opts.Full {
				state.LoadBranches()
				state.LoadNumstat()
			}
			if opts.GitHub {
				state.CI = lastCI(repo.Path, state.Branch)
			}
			states[i] = state
		}(i, repo)
	}
	wg.Wait()

	return states, warnings
}

// lastCI asks gh for the conclusion of the newest run on this branch. Every
// failure is silent: a missing gh or no network must not break the panel.
func lastCI(repoPath, branch string) string {
	if branch == "" {
		return ""
	}
	remote := gitx.Remote(repoPath)
	if remote == "" {
		return ""
	}

	type run struct {
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	}

	out, err := exec.Command("gh", "run", "list", "-R", remote, "-b", branch,
		"-L", "1", "--json", "status,conclusion").Output()
	if err != nil {
		return ""
	}

	var runs []run
	if err := json.Unmarshal(out, &runs); err != nil || len(runs) == 0 {
		return ""
	}
	if runs[0].Status != "completed" {
		return "running"
	}
	if runs[0].Conclusion == "" {
		return ""
	}
	return runs[0].Conclusion
}
