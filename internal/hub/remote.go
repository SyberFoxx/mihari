package hub

import (
	"encoding/json"
	"os/exec"
	"sync"
	"time"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

// Data is what the host can tell about a repository that was never cloned.
// Nothing here comes from the disk: it is the API, read only.
type Data struct {
	Commits  []gitx.Commit
	Branches []string
	Readme   string
	Err      string
	LoadedAt time.Time
}

// LoadRemote reads the commits, the branches and the README of a repository
// that does not exist on this machine.
func LoadRemote(fullName string, timeout time.Duration) Data {
	data := Data{LoadedAt: time.Now()}
	if fullName == "" {
		data.Err = "no repository name"
		return data
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)

	fail := func(err error) {
		if err == nil {
			return
		}
		mu.Lock()
		if firstErr == nil {
			firstErr = err
		}
		mu.Unlock()
	}

	wg.Add(3)

	go func() {
		defer wg.Done()
		out, err := api([]string{"repos/" + fullName + "/commits?per_page=40"}, timeout)
		if err != nil {
			fail(err)
			return
		}
		commits, err := parseRemoteCommits(out)
		if err != nil {
			fail(err)
			return
		}
		mu.Lock()
		data.Commits = commits
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		out, err := api([]string{"repos/" + fullName + "/branches?per_page=100"}, timeout)
		if err != nil {
			fail(err)
			return
		}
		branches, err := parseRemoteBranches(out)
		if err != nil {
			fail(err)
			return
		}
		mu.Lock()
		data.Branches = branches
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		// A missing README is normal, so its failure never becomes the error.
		out, err := api([]string{"repos/" + fullName + "/readme",
			"-H", "Accept: application/vnd.github.raw"}, timeout)
		if err != nil {
			return
		}
		mu.Lock()
		data.Readme = string(out)
		mu.Unlock()
	}()

	wg.Wait()

	mu.Lock()
	if firstErr != nil {
		data.Err = firstErr.Error()
	}
	mu.Unlock()

	return data
}

// api runs one gh api call and returns its output.
func api(args []string, timeout time.Duration) ([]byte, error) {
	full := append([]string{"api"}, args...)
	return withTimeout(timeout, func() ([]byte, error) {
		return exec.Command("gh", full...).Output()
	})
}

func parseRemoteCommits(data []byte) ([]gitx.Commit, error) {
	var raw []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Name string    `json:"name"`
				Date time.Time `json:"date"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	commits := make([]gitx.Commit, 0, len(raw))
	for _, item := range raw {
		subject := item.Commit.Message
		for i, r := range subject {
			if r == '\n' {
				subject = subject[:i]
				break
			}
		}
		commits = append(commits, gitx.Commit{
			Hash:    item.SHA,
			Author:  item.Commit.Author.Name,
			Subject: subject,
			When:    item.Commit.Author.Date,
		})
	}
	return commits, nil
}

func parseRemoteBranches(data []byte) ([]string, error) {
	var raw []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	names := make([]string, 0, len(raw))
	for _, item := range raw {
		names = append(names, item.Name)
	}
	return names, nil
}
