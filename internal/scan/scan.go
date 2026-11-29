// Package scan discovers repositories and reads all of them concurrently.
package scan

import (
	"encoding/json"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/SyberFoxx/mihari/internal/cache"
	"github.com/SyberFoxx/mihari/internal/discover"
	"github.com/SyberFoxx/mihari/internal/gitx"
	"github.com/SyberFoxx/mihari/internal/hub"
)

// workers bounds how many git processes run at once.
const workers = 8

// Options is everything a scan needs.
type Options struct {
	Roots  []string
	Ignore []string
	GitHub bool
	Full   bool // also load branches, stashes and per-file counts
	Fetch  bool // update the remote-tracking refs before reading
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

			if opts.Fetch {
				_ = gitx.Fetch(repo.Path, 25*time.Second)
			}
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

	if opts.GitHub {
		states = appendAccountRepos(states, now)
	}

	return states, warnings
}

// appendAccountRepos adds the repositories that live on the account and were
// never cloned here. A clone is matched by name, which is enough because the
// name is what identifies the repository for a human too.
func appendAccountRepos(local []gitx.State, now time.Time) []gitx.State {
	known := make(map[string]bool, len(local))
	for _, st := range local {
		known[strings.ToLower(st.Name)] = true
	}

	owner := accountOwner(local)
	if owner == "" {
		return local
	}

	repos, err := hub.Account(owner, 10*time.Second)
	if err != nil {
		return local
	}

	out := local
	for _, repo := range repos {
		if known[strings.ToLower(repo.Name)] {
			continue
		}
		out = append(out, gitx.State{
			Name:        repo.Name,
			Group:       "github",
			Remote:      true,
			FullName:    repo.FullName,
			Description: repo.Description,
			Language:    repo.Language,
			PushedAt:    repo.PushedAt,
			Private:     repo.Private,
			Fork:        repo.Fork,
			Stars:       repo.Stars,
			Last:        gitx.Commit{When: repo.PushedAt, Subject: repo.Description},
			WeekCounts:  make([]int, gitx.Weeks),
			Daily:       map[string]int{},
		})
	}
	return out
}

// accountOwner is the owner every local origin agrees on.
func accountOwner(local []gitx.State) string {
	for _, st := range local {
		if remote := gitx.Remote(st.Path); remote != "" {
			if parts := strings.SplitN(remote, "/", 2); len(parts) == 2 {
				return parts[0]
			}
			continue
		}
	}
	return ""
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
