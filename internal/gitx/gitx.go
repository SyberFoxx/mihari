// Package gitx reads repository state with read-only git commands.
// Nothing in this package writes to a repository: every call is a query, and
// GIT_OPTIONAL_LOCKS=0 keeps git from touching the index while it answers.
package gitx

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// Weeks of history drawn as bars.
	Weeks = 12
	// YearDays of history drawn as the contribution calendar.
	YearDays = 365
	// RecentLimit is how many commits the history tab keeps.
	RecentLimit = 40
	// DiffLimit caps how many diff lines the preview holds.
	DiffLimit = 800
)

// Commit is one entry of history.
type Commit struct {
	Hash    string
	Author  string
	Subject string
	When    time.Time
}

// FileChange is one entry of `git status`.
type FileChange struct {
	Path      string
	Orig      string
	X         byte // staged status
	Y         byte // worktree status
	Kind      byte // display kind: A M D R ? U
	Add       int
	Del       int
	Untracked bool
	Conflict  bool
}

// Stash is one entry of the stash list.
type Stash struct {
	Ref     string
	When    string
	Subject string
}

// Branch is a local branch.
type Branch struct {
	Name     string
	Upstream string
	Subject  string
	When     time.Time
	Current  bool
}

// StatusInfo is the parsed output of `git status --porcelain=v2 --branch -z`.
type StatusInfo struct {
	Branch    string
	Detached  bool
	OID       string
	Upstream  string
	Ahead     int
	Behind    int
	Files     []FileChange
	Dirty     int
	Added     int
	Modified  int
	Deleted   int
	Renamed   int
	Untracked int
	Conflicts int
}

// History is the part of a repository that only changes when the commit does,
// so it is safe to cache and expensive to read.
type History struct {
	Head       string         `json:"head"`
	Recent     []Commit       `json:"recent"`
	Last       Commit         `json:"last"`
	NoCommits  bool           `json:"noCommits"`
	WeekCounts []int          `json:"weekCounts"`
	Daily      map[string]int `json:"daily"`
	Hours      []int          `json:"hours"`
	Tag        string         `json:"tag"`
	TagAhead   int            `json:"tagAhead"`
}

// State is everything the panel knows about one repository.
type State struct {
	Path  string
	Name  string
	Group string

	OID string

	Branch   string
	Detached bool
	Upstream string
	Ahead    int
	Behind   int

	Files     []FileChange
	Dirty     int
	Added     int
	Modified  int
	Deleted   int
	Renamed   int
	Untracked int
	Conflicts int

	Tag      string
	TagAhead int
	CI       string

	Recent     []Commit
	Last       Commit
	NoCommits  bool
	WeekCounts []int
	Daily      map[string]int
	Hours      []int

	Branches []Branch
	Base     string
	Unmerged []Branch
	Stashes  []Stash

	Err string

	// Remote marks a repository that exists on the account and not on this
	// disk. Everything local is empty for it and every git call is skipped.
	Remote      bool
	FullName    string
	Description string
	Language    string
	PushedAt    time.Time
	Private     bool
	Fork        bool
	Stars       int
}

// Collect reads the cheap facts about one repository: branch, dirty state,
// recent history and activity. It never writes and it never blocks forever.
func Collect(path, name, group string, now time.Time, prev *History) State {
	st := State{
		Path:       path,
		Name:       name,
		Group:      group,
		WeekCounts: make([]int, Weeks),
		Daily:      make(map[string]int),
	}

	out, err := run(path, 10*time.Second, "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=normal")
	if err != nil && len(bytes.TrimSpace(out)) == 0 {
		st.Err = shortErr(err)
		return st
	}

	si, parseErr := parseStatus(out)
	if parseErr != nil && st.Err == "" {
		st.Err = parseErr.Error()
	}
	st.OID = si.OID
	st.Branch = si.Branch
	st.Detached = si.Detached
	st.Upstream = si.Upstream
	st.Ahead = si.Ahead
	st.Behind = si.Behind
	st.Files = si.Files
	st.Dirty = si.Dirty
	st.Added = si.Added
	st.Modified = si.Modified
	st.Deleted = si.Deleted
	st.Renamed = si.Renamed
	st.Untracked = si.Untracked
	st.Conflicts = si.Conflicts

	if logOut, logErr := run(path, 10*time.Second, "log",
		"-n", strconv.Itoa(RecentLimit),
		"--pretty=format:%H%x1f%an%x1f%at%x1f%s"); logErr == nil {
		st.Recent = parseLog(logOut)
		if len(st.Recent) > 0 {
			st.Last = st.Recent[0]
		}
	} else if isEmptyRepoErr(logErr) {
		st.NoCommits = true
	} else if st.Err == "" {
		st.Err = shortErr(logErr)
	}

	if prev != nil && prev.Head != "" && prev.Head == st.OID {
		st.applyHistory(*prev)
		return st
	}

	// The nearest tag and how far HEAD has moved past it.
	if tagOut, tagErr := run(path, 8*time.Second, "describe", "--tags", "--abbrev=0"); tagErr == nil {
		st.Tag = strings.TrimSpace(string(tagOut))
		if st.Tag != "" {
			if countOut, countErr := run(path, 8*time.Second, "rev-list", "--count", st.Tag+"..HEAD"); countErr == nil {
				if ahead, perr := strconv.Atoi(strings.TrimSpace(string(countOut))); perr == nil {
					st.TagAhead = ahead
				}
			}
		}
	}

	if logOut, logErr := run(path, 10*time.Second, "log",
		"-n", strconv.Itoa(RecentLimit),
		"--pretty=format:%H%x1f%an%x1f%at%x1f%s"); logErr == nil {
		st.Recent = parseLog(logOut)
		if len(st.Recent) > 0 {
			st.Last = st.Recent[0]
		}
	} else if isEmptyRepoErr(logErr) {
		st.NoCommits = true
	} else if st.Err == "" {
		st.Err = shortErr(logErr)
	}

	if actOut, actErr := run(path, 15*time.Second, "log",
		"--since=365.days", "-n", "20000", "--pretty=format:%at"); actErr == nil {
		stamps := parseStamps(actOut)
		st.WeekCounts = bucketWeeks(stamps, now, Weeks)
		st.Daily = bucketDaily(stamps, now, YearDays)
		st.Hours = bucketHours(stamps)
	}

	return st
}

// LoadBranches fills the local branch list. One `for-each-ref` call.
func (s *State) LoadBranches() {
	out, err := run(s.Path, 10*time.Second, "for-each-ref", "--sort=-committerdate",
		"--format=%(refname:short)%00%(committerdate:unix)%00%(upstream:short)%00%(HEAD)%00%(subject)",
		"refs/heads")
	if err != nil {
		return
	}
	branches := make([]Branch, 0, 8)
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x00")
		if len(f) < 5 {
			continue
		}
		secs, _ := strconv.ParseInt(f[1], 10, 64)
		branches = append(branches, Branch{
			Name:     f[0],
			Upstream: f[2],
			Current:  strings.TrimSpace(f[3]) == "*",
			Subject:  f[4],
			When:     time.Unix(secs, 0),
		})
	}
	s.Branches = branches
	s.loadUnmerged()
	s.loadStashes()
}

// loadUnmerged finds the branches whose work never came back to the trunk.
func (s *State) loadUnmerged() {
	base := ""
	for _, candidate := range []string{"main", "master"} {
		if _, err := run(s.Path, 5*time.Second, "rev-parse", "--verify", "--quiet", candidate); err == nil {
			base = candidate
			break
		}
	}
	if base == "" {
		return
	}
	s.Base = base

	out, err := run(s.Path, 10*time.Second, "for-each-ref", "--no-merged="+base,
		"--sort=-committerdate",
		"--format=%(refname:short)%00%(committerdate:unix)%00%(upstream:short)%00%(subject)",
		"refs/heads")
	if err != nil {
		return
	}

	var branches []Branch
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x00")
		if len(f) < 4 {
			continue
		}
		secs, _ := strconv.ParseInt(f[1], 10, 64)
		branches = append(branches, Branch{
			Name: f[0], Upstream: f[2], Subject: f[3], When: time.Unix(secs, 0),
		})
	}
	s.Unmerged = branches
}

// loadStashes lists the work that was put aside and never picked up.
func (s *State) loadStashes() {
	out, err := run(s.Path, 8*time.Second, "stash", "list",
		"--format=%gd%x00%cr%x00%s")
	if err != nil {
		return
	}

	var stashes []Stash
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\x00")
		if len(f) < 3 {
			continue
		}
		stashes = append(stashes, Stash{Ref: f[0], When: f[1], Subject: f[2]})
	}
	s.Stashes = stashes
}

// Fetch updates the remote-tracking refs. It is the only call in this package
// that writes to .git, which is why it only ever runs behind an explicit flag.
func Fetch(repoPath string, timeout time.Duration) error {
	_, err := run(repoPath, timeout, "fetch", "--prune", "--quiet", "origin")
	return err
}

// BranchDiff summarises what a branch carries that the trunk does not.
func BranchDiff(repoPath, base, branch string) string {
	if base == "" || branch == "" || base == branch {
		return ""
	}
	out, err := run(repoPath, 20*time.Second, "log", "--no-color", "--oneline", "--stat",
		"--no-merges", base+".."+branch)
	if err != nil {
		return "cannot compare with " + base + ": " + shortErr(err)
	}
	if len(strings.TrimSpace(string(out))) == 0 {
		return branch + " has nothing that " + base + " does not already have"
	}
	return clipDiff(string(out))
}

// Graph is the commit topology of every branch, drawn by git itself. The
// lanes are not ours: they come from git log --graph, which is the only
// implementation that is guaranteed to match the real history.
func Graph(repoPath string, lines int) string {
	if lines < 10 {
		lines = 10
	}
	out, err := run(repoPath, 20*time.Second, "log", "--graph", "--all", "--decorate",
		"--oneline", "--no-color", "-n", strconv.Itoa(lines), "--date-order")
	if err != nil {
		return "cannot draw the graph: " + shortErr(err)
	}
	return strings.TrimRight(string(out), "\n")
}

// RemoteBranches lists the branches that exist on origin.
func RemoteBranches(repoPath string, timeout time.Duration) ([]RemoteBranch, error) {
	out, err := run(repoPath, timeout, "ls-remote", "--heads", "origin")
	if err != nil {
		return nil, err
	}

	var branches []RemoteBranch
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "refs/heads/")
		if name == "HEAD" {
			continue
		}
		branches = append(branches, RemoteBranch{Name: name, Commit: fields[0]})
	}
	return branches, nil
}

// RemoteBranch is one branch of the origin remote.
type RemoteBranch struct {
	Name   string
	Commit string
}

// CommitURL builds the GitHub link for a commit, when origin points there.
func CommitURL(repoPath, hash string) string {
	remote := Remote(repoPath)
	if remote == "" || hash == "" {
		return ""
	}
	return "https://github.com/" + remote + "/commit/" + hash
}

// LoadNumstat adds insertion and deletion counts to the changed files.
func (s *State) LoadNumstat() {
	if len(s.Files) == 0 {
		return
	}
	byPath := make(map[string]int, len(s.Files))
	for i, f := range s.Files {
		byPath[f.Path] = i
	}
	for _, args := range [][]string{
		{"diff", "--numstat"},
		{"diff", "--cached", "--numstat"},
	} {
		out, err := run(s.Path, 10*time.Second, args...)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			parts := strings.SplitN(line, "\t", 3)
			if len(parts) != 3 {
				continue
			}
			add, _ := strconv.Atoi(parts[0])
			del, _ := strconv.Atoi(parts[1])
			path := parts[2]
			if i := strings.Index(path, " => "); i >= 0 {
				path = strings.Trim(path[i+4:], "{}")
			}
			if i, ok := byPath[path]; ok {
				s.Files[i].Add += add
				s.Files[i].Del += del
			}
		}
	}
}

// Show returns the diff and the stat of one commit.
func Show(repoPath, hash string) string {
	out, err := run(repoPath, 20*time.Second, "show", "--no-color", "--stat", "--patch",
		"--format=%h · %an · %ar%n%s%n", hash)
	if err != nil || len(out) == 0 {
		return "no diff for " + hash
	}
	return clipDiff(string(out))
}

// Readme returns the first README found in the repository root.
func Readme(repoPath string) string {
	for _, name := range []string{"README.md", "readme.md", "Readme.md", "README.markdown", "README"} {
		data, err := os.ReadFile(filepath.Join(repoPath, name))
		if err == nil {
			return string(data)
		}
	}
	return ""
}

// Diff returns the unified diff of one file, tracked or untracked.
func Diff(repoPath, file string, untracked bool) string {
	if untracked {
		data, err := os.ReadFile(filepath.Join(repoPath, file))
		if err != nil {
			return fmt.Sprintf("cannot read %s: %v", file, err)
		}
		lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		if len(lines) > DiffLimit {
			lines = append(lines[:DiffLimit], "… truncated")
		}
		return "new file: " + file + "\n" + strings.Join(lines, "\n")
	}

	out, err := run(repoPath, 10*time.Second, "diff", "--no-color", "HEAD", "--", file)
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		return clipDiff(string(out))
	}
	out, err = run(repoPath, 10*time.Second, "diff", "--no-color", "--", file)
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		return clipDiff(string(out))
	}
	out, err = run(repoPath, 10*time.Second, "diff", "--no-color", "--cached", "--", file)
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		return clipDiff(string(out))
	}
	return "no textual diff for " + file
}

func clipDiff(diff string) string {
	lines := strings.Split(strings.ReplaceAll(diff, "\r\n", "\n"), "\n")
	if len(lines) > DiffLimit {
		lines = append(lines[:DiffLimit], "… truncated")
	}
	return strings.Join(lines, "\n")
}

func run(dir string, timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	full := append([]string{"-C", dir, "-c", "core.quotepath=false", "-c", "color.ui=false"}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
		"LC_ALL=C",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("git %s timed out", strings.Join(args, " "))
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return stdout.Bytes(), fmt.Errorf("%s", firstLine(msg))
	}
	return stdout.Bytes(), nil
}

func parseStatus(data []byte) (StatusInfo, error) {
	var si StatusInfo

	chunks := strings.Split(string(data), "\x00")
	for i := 0; i < len(chunks); i++ {
		c := chunks[i]
		if c == "" {
			continue
		}
		switch {
		case strings.HasPrefix(c, "# branch.head "):
			head := strings.TrimSpace(strings.TrimPrefix(c, "# branch.head "))
			if head == "(detached)" {
				si.Detached = true
			} else {
				si.Branch = head
			}
		case strings.HasPrefix(c, "# branch.oid "):
			si.OID = strings.TrimSpace(strings.TrimPrefix(c, "# branch.oid "))
		case strings.HasPrefix(c, "# branch.upstream "):
			si.Upstream = strings.TrimSpace(strings.TrimPrefix(c, "# branch.upstream "))
		case strings.HasPrefix(c, "# branch.ab "):
			v := strings.TrimSpace(strings.TrimPrefix(c, "# branch.ab "))
			_, _ = fmt.Sscanf(v, "+%d -%d", &si.Ahead, &si.Behind)
		case strings.HasPrefix(c, "1 "):
			if f, ok := parseEntry(c, 9); ok {
				si.Files = append(si.Files, f)
			}
		case strings.HasPrefix(c, "2 "):
			if f, ok := parseEntry(c, 10); ok {
				if i+1 < len(chunks) {
					f.Orig = chunks[i+1]
					i++
				}
				si.Files = append(si.Files, f)
			}
		case strings.HasPrefix(c, "u "):
			if f, ok := parseEntry(c, 11); ok {
				f.Conflict = true
				si.Files = append(si.Files, f)
			}
		case strings.HasPrefix(c, "? "):
			si.Files = append(si.Files, FileChange{Path: c[2:], Kind: '?', Untracked: true})
		}
	}

	si.count()
	return si, nil
}

// parseEntry reads a porcelain v2 record whose path is the last field.
func parseEntry(record string, fields int) (FileChange, bool) {
	parts := strings.SplitN(record, " ", fields)
	if len(parts) != fields {
		return FileChange{}, false
	}
	xy := parts[1]
	if len(xy) != 2 {
		return FileChange{}, false
	}
	f := FileChange{Path: parts[fields-1], X: xy[0], Y: xy[1]}
	f.Conflict = f.X == 'U' || f.Y == 'U'
	f.Kind = kindOf(f)
	return f, f.Path != ""
}

func kindOf(f FileChange) byte {
	switch {
	case f.Conflict:
		return 'U'
	case f.X == 'D' || f.Y == 'D':
		return 'D'
	case f.X == 'R' || f.Y == 'R' || f.X == 'C' || f.Y == 'C':
		return 'R'
	case f.X == 'A' || f.Y == 'A':
		return 'A'
	case f.X == '?' || f.Untracked:
		return '?'
	default:
		return 'M'
	}
}

func (si *StatusInfo) count() {
	si.Dirty = len(si.Files)
	for _, f := range si.Files {
		switch f.Kind {
		case 'A':
			si.Added++
		case 'D':
			si.Deleted++
		case 'R':
			si.Renamed++
		case '?':
			si.Untracked++
		case 'U':
			si.Conflicts++
		default:
			si.Modified++
		}
	}
}

func parseLog(out []byte) []Commit {
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	commits := make([]Commit, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.SplitN(line, "\x1f", 4)
		if len(f) != 4 {
			continue
		}
		secs, _ := strconv.ParseInt(f[2], 10, 64)
		commits = append(commits, Commit{
			Hash:    f[0],
			Author:  f[1],
			When:    time.Unix(secs, 0),
			Subject: f[3],
		})
	}
	return commits
}

func parseStamps(out []byte) []int64 {
	fields := strings.Fields(string(out))
	stamps := make([]int64, 0, len(fields))
	for _, f := range fields {
		if v, err := strconv.ParseInt(f, 10, 64); err == nil {
			stamps = append(stamps, v)
		}
	}
	return stamps
}

// bucketHours counts commits by local hour of the day, so a clock can show
// when the work actually happens.
func bucketHours(stamps []int64) []int {
	out := make([]int, 24)
	for _, ts := range stamps {
		if h := time.Unix(ts, 0).Local().Hour(); h >= 0 && h < 24 {
			out[h]++
		}
	}
	return out
}

func bucketWeeks(stamps []int64, now time.Time, weeks int) []int {
	out := make([]int, weeks)
	nowSec := now.Unix()
	for _, t := range stamps {
		age := nowSec - t
		if age < 0 {
			age = 0
		}
		days := int(age / 86400)
		idx := weeks - 1 - days/7
		if idx < 0 || idx >= weeks {
			continue
		}
		out[idx]++
	}
	return out
}

// WeeklyCounts buckets a daily map into weeks, oldest first, so a chart and a
// calendar built from the same data tell the same story.
func WeeklyCounts(daily map[string]int, now time.Time, weeks int) []int {
	out := make([]int, weeks)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayDow := int(today.Weekday())

	for key, n := range daily {
		day, err := time.ParseInLocation("2006-01-02", key, now.Location())
		if err != nil {
			continue
		}
		daysAgo := int(today.Sub(day).Hours()/24 + 0.5)
		if daysAgo < 0 {
			continue
		}
		idx := weeks - 1 - (daysAgo+todayDow)/7
		if idx < 0 || idx >= weeks {
			continue
		}
		out[idx] += n
	}
	return out
}

// bucketDaily counts commits per local calendar day, for the last days.
func bucketDaily(stamps []int64, now time.Time, days int) map[string]int {
	out := make(map[string]int, days)
	nowSec := now.Unix()
	for _, t := range stamps {
		age := nowSec - t
		if age < 0 {
			age = 0
		}
		if int(age/86400) >= days {
			continue
		}
		key := time.Unix(t, 0).Local().Format("2006-01-02")
		out[key]++
	}
	return out
}

func isEmptyRepoErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "does not have any commits") ||
		strings.Contains(msg, "unknown revision") ||
		strings.Contains(msg, "your current branch")
}

func shortErr(err error) string {
	if err == nil {
		return ""
	}
	return firstLine(err.Error())
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

// Head is the commit HEAD points at. It is the cheapest git call there is, and
// the only key the history cache needs.
func Head(repoPath string) string {
	out, err := run(repoPath, 5*time.Second, "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Remote returns owner/repo for the origin remote, empty when there is none.
func Remote(repoPath string) string {
	out, err := run(repoPath, 5*time.Second, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	url := strings.TrimSpace(string(out))
	url = strings.TrimSuffix(url, ".git")

	if i := strings.LastIndex(url, ":"); i >= 0 && strings.HasPrefix(url, "git@") {
		url = url[i+1:]
	}
	if i := strings.Index(url, "://"); i >= 0 {
		rest := url[i+3:]
		if j := strings.Index(rest, "/"); j >= 0 {
			url = rest[j+1:]
		}
	} else if strings.HasPrefix(url, "git@") {
		if j := strings.Index(url, ":"); j >= 0 {
			url = url[j+1:]
		}
	}

	parts := strings.Split(url, "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2] + "/" + parts[len(parts)-1]
}

// HistorySnapshot is what goes to the cache: everything that only changes when
// the commit changes.
func (s *State) HistorySnapshot() History {
	return History{
		Head:       s.OID,
		Recent:     s.Recent,
		Last:       s.Last,
		NoCommits:  s.NoCommits,
		WeekCounts: s.WeekCounts,
		Daily:      s.Daily,
		Hours:      s.Hours,
		Tag:        s.Tag,
		TagAhead:   s.TagAhead,
	}
}

func (s *State) applyHistory(h History) {
	s.Recent = h.Recent
	s.Last = h.Last
	s.NoCommits = h.NoCommits
	s.WeekCounts = h.WeekCounts
	s.Daily = h.Daily
	s.Hours = h.Hours
	s.Tag = h.Tag
	s.TagAhead = h.TagAhead
}

// Language is how much of a repository is written in one language, counted by
// tracked file rather than by byte: it is cheap, offline and honest enough to
// answer "what is this made of".
type Language struct {
	Name  string
	Files int
}

// languageByExt is the map from extension to the name a human expects. The
// long tail falls into "other" instead of inventing a label per suffix.
var languageByExt = map[string]string{
	".go": "Go", ".rs": "Rust", ".py": "Python", ".rb": "Ruby",
	".ts": "TypeScript", ".tsx": "TypeScript", ".js": "JavaScript", ".jsx": "JavaScript",
	".svelte": "Svelte", ".vue": "Vue", ".astro": "Astro",
	".java": "Java", ".kt": "Kotlin", ".swift": "Swift", ".dart": "Dart",
	".c": "C", ".h": "C", ".cc": "C++", ".cpp": "C++", ".hpp": "C++", ".cs": "C#",
	".php": "PHP", ".ex": "Elixir", ".exs": "Elixir", ".erl": "Erlang",
	".clj": "Clojure", ".hs": "Haskell", ".ml": "OCaml", ".scala": "Scala",
	".lua": "Lua", ".zig": "Zig", ".qml": "QML", ".nim": "Nim",
	".sh": "Shell", ".bash": "Shell", ".zsh": "Shell", ".fish": "Shell",
	".sql": "SQL", ".html": "HTML", ".css": "CSS", ".scss": "SCSS", ".sass": "Sass",
	".md": "Markdown", ".mdx": "Markdown", ".rst": "reStructuredText", ".tex": "TeX",
	".json": "JSON", ".yml": "YAML", ".yaml": "YAML", ".toml": "TOML",
	".xml": "XML", ".proto": "Protobuf", ".graphql": "GraphQL",
	".vim": "Vim script", ".el": "Emacs Lisp", ".ipynb": "Notebook",
	".tf": "Terraform", ".nix": "Nix",
}

// Languages counts the tracked files of a repository by language. One
// read-only `git ls-files`, nothing else.
func Languages(repoPath string, timeout time.Duration) []Language {
	out, err := run(repoPath, timeout, "ls-files", "-z")
	if err != nil {
		return nil
	}
	return ParseLanguages(strings.Split(string(out), "\x00"))
}

// ParseLanguages groups paths by language, keeps the five biggest and folds
// the rest into "other". Ties sort by name so the result never shuffles.
func ParseLanguages(paths []string) []Language {
	counts := map[string]int{}
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		counts[languageOf(path)]++
	}

	list := make([]Language, 0, len(counts))
	for name, files := range counts {
		list = append(list, Language{Name: name, Files: files})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Files != list[j].Files {
			return list[i].Files > list[j].Files
		}
		return list[i].Name < list[j].Name
	})

	const keep = 5
	if len(list) <= keep {
		return list
	}

	rest := 0
	for _, lang := range list[keep:] {
		rest += lang.Files
	}

	out := append([]Language(nil), list[:keep]...)
	for i := range out {
		if out[i].Name == "other" {
			out[i].Files += rest
			return out
		}
	}
	return append(out, Language{Name: "other", Files: rest})
}

// languageOf names the language of one tracked path.
func languageOf(path string) string {
	switch filepath.Base(path) {
	case "Dockerfile", "Containerfile":
		return "Docker"
	case "Makefile", "makefile", "GNUmakefile":
		return "Make"
	case "CMakeLists.txt":
		return "CMake"
	}
	if name, ok := languageByExt[strings.ToLower(filepath.Ext(path))]; ok {
		return name
	}
	return "other"
}
