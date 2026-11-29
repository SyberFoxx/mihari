// Package hub reads what a repository looks like on its host: the branches
// that exist only on the remote, and the pull requests still open.
package hub

import (
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

// Branch is a branch that lives on the remote.
type Branch = gitx.RemoteBranch

// PR is an open pull request.
type PR struct {
	Number int
	Title  string
	Head   string
	Draft  bool
}

// AccountRepo is a repository that exists on the account, cloned here or not.
type AccountRepo struct {
	FullName    string
	Name        string
	Owner       string
	Description string
	Language    string
	PushedAt    time.Time
	Private     bool
	Fork        bool
	OpenPRs     int
	Stars       int
}

// Info is everything the host knows about one repository.
type Info struct {
	Owner    string
	Repo     string
	Remote   []Branch
	Only     []Branch // present on the remote, missing locally
	PRs      []PR
	Err      string
	LoadedAt time.Time
}

// Enabled reports whether the tools a hub read needs are installed.
func Enabled() bool {
	_, ghErr := exec.LookPath("gh")
	_, gitErr := exec.LookPath("git")
	return ghErr == nil && gitErr == nil
}

// Load reads the remote branches and the open pull requests of a repository.
func Load(repoPath string, local []string, timeout time.Duration) Info {
	info := Info{LoadedAt: time.Now()}

	ownerRepo := gitx.Remote(repoPath)
	if ownerRepo == "" {
		info.Err = "no origin remote"
		return info
	}
	parts := strings.SplitN(ownerRepo, "/", 2)
	if len(parts) == 2 {
		info.Owner, info.Repo = parts[0], parts[1]
	}

	heads, err := gitx.RemoteBranches(repoPath, timeout)
	if err != nil {
		info.Err = err.Error()
		return info
	}
	info.Remote = heads
	info.Only = missingLocally(heads, local)

	prs, prErr := pullRequests(ownerRepo, timeout)
	if prErr != nil && info.Err == "" {
		info.Err = prErr.Error()
	}
	info.PRs = prs

	return info
}

// missingLocally is the whole point: branches that exist on the host and not
// on this machine, which is work you cannot see by looking at the disk.
func missingLocally(remote []Branch, local []string) []Branch {
	have := make(map[string]bool, len(local))
	for _, name := range local {
		have[name] = true
	}

	var out []Branch
	for _, branch := range remote {
		if !have[branch.Name] {
			out = append(out, branch)
		}
	}
	return out
}

// Account lists every repository of an account. This is the view that shows
// the work that is not on this disk at all.
func Account(owner string, timeout time.Duration) ([]AccountRepo, error) {
	runner := func() ([]byte, error) {
		return exec.Command("gh", "repo", "list", owner, "--limit", "200",
			"--json", "name,nameWithOwner,description,primaryLanguage,pushedAt,isPrivate,isFork,stargazerCount").Output()
	}

	out, err := withTimeout(timeout, runner)
	if err != nil {
		return nil, err
	}
	return parseAccount(out)
}

func parseAccount(data []byte) ([]AccountRepo, error) {
	var raw []struct {
		Name            string `json:"name"`
		NameWithOwner   string `json:"nameWithOwner"`
		Description     string `json:"description"`
		PushedAt        string `json:"pushedAt"`
		IsPrivate       bool   `json:"isPrivate"`
		IsFork          bool   `json:"isFork"`
		Stars           int    `json:"stargazerCount"`
		PrimaryLanguage *struct {
			Name string `json:"name"`
		} `json:"primaryLanguage"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	out := make([]AccountRepo, 0, len(raw))
	for _, item := range raw {
		repo := AccountRepo{
			FullName:    item.NameWithOwner,
			Name:        item.Name,
			Description: item.Description,
			Private:     item.IsPrivate,
			Fork:        item.IsFork,
			Stars:       item.Stars,
		}
		if item.PrimaryLanguage != nil {
			repo.Language = item.PrimaryLanguage.Name
		}
		if parts := strings.SplitN(item.NameWithOwner, "/", 2); len(parts) == 2 {
			repo.Owner = parts[0]
		}
		if when, err := time.Parse(time.RFC3339, item.PushedAt); err == nil {
			repo.PushedAt = when
		}
		out = append(out, repo)
	}
	return out, nil
}

func pullRequests(ownerRepo string, timeout time.Duration) ([]PR, error) {
	runner := func() ([]byte, error) {
		return exec.Command("gh", "pr", "list", "-R", ownerRepo, "--state", "open",
			"--limit", "30", "--json", "number,title,headRefName,isDraft").Output()
	}

	out, err := withTimeout(timeout, runner)
	if err != nil {
		return nil, err
	}
	return parsePRs(out)
}

func parsePRs(data []byte) ([]PR, error) {
	var raw []struct {
		Number      int    `json:"number"`
		Title       string `json:"title"`
		HeadRefName string `json:"headRefName"`
		IsDraft     bool   `json:"isDraft"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	out := make([]PR, 0, len(raw))
	for _, item := range raw {
		out = append(out, PR{
			Number: item.Number,
			Title:  item.Title,
			Head:   item.HeadRefName,
			Draft:  item.IsDraft,
		})
	}
	return out, nil
}

func withTimeout(timeout time.Duration, run func() ([]byte, error)) ([]byte, error) {
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)

	go func() {
		data, err := run()
		done <- result{data, err}
	}()

	select {
	case res := <-done:
		return res.data, res.err
	case <-time.After(timeout):
		return nil, errTimeout
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string { return "the host did not answer in time" }

var errTimeout = timeoutErr{}

var _ = strconv.Itoa
