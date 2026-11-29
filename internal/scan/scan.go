// Package scan discovers repositories and reads all of them concurrently.
package scan

import (
	"sync"
	"time"

	"github.com/SyberFoxx/mihari/internal/discover"
	"github.com/SyberFoxx/mihari/internal/gitx"
)

// workers bounds how many git processes run at once.
const workers = 8

// All finds every repository under roots and collects its state.
func All(roots, ignore []string, now time.Time) ([]gitx.State, []string) {
	repos, warnings := discover.Find(roots, ignore)
	states := make([]gitx.State, len(repos))

	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		go func(i int, repo discover.Repo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			states[i] = gitx.Collect(repo.Path, repo.Name, repo.Group, now)
		}(i, repo)
	}
	wg.Wait()

	return states, warnings
}
