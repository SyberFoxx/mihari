// Package ui renders the read-only repository panel. It never writes to a
// repository: every action here is navigation, refresh or a diff preview.
package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/SyberFoxx/repos/internal/gitx"
	"github.com/SyberFoxx/repos/internal/scan"
	"github.com/SyberFoxx/repos/internal/theme"
)

type tabID int

const (
	tabSummary tabID = iota
	tabChanges
	tabHistory
	tabBranches
	tabCount
)

var tabNames = [tabCount]string{"Summary", "Changes", "History", "Branches"}

type loadedMsg struct {
	states   []gitx.State
	warnings []string
	at       time.Time
}

type detailMsg struct {
	idx int
	st  gitx.State
}

type diffMsg struct {
	idx  int
	path string
	body string
}

// Model is the Bubble Tea model of the panel.
type Model struct {
	states   []gitx.State
	warnings []string
	roots    []string
	ignore   []string
	cfgPath  string

	sel     int
	tab     tabID
	fileSel int

	diffOffset int
	diffBody   string
	diffFor    string

	w, h      int
	loading   bool
	help      bool
	fetchedAt time.Time

	onTheme func(string)
}

// New builds the model from the configured roots.
func New(roots, ignore []string, cfgPath string, onTheme func(string)) Model {
	return Model{
		roots:   roots,
		ignore:  ignore,
		cfgPath: cfgPath,
		tab:     tabSummary,
		loading: true,
		onTheme: onTheme,
	}
}

// Init starts the first scan.
func (m Model) Init() tea.Cmd { return m.fetch() }

func (m Model) fetch() tea.Cmd {
	roots := append([]string(nil), m.roots...)
	ignore := append([]string(nil), m.ignore...)
	return func() tea.Msg {
		now := time.Now()
		states, warnings := scan.All(roots, ignore, now)
		return loadedMsg{states: states, warnings: warnings, at: now}
	}
}

func (m Model) loadDetails(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) {
		return nil
	}
	st := copyState(m.states[idx])
	return func() tea.Msg {
		st.LoadBranches()
		st.LoadNumstat()
		return detailMsg{idx: idx, st: st}
	}
}

func (m Model) loadDiff(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) {
		return nil
	}
	st := m.states[idx]
	if len(st.Files) == 0 {
		return nil
	}
	pos := clamp(m.fileSel, 0, len(st.Files)-1)
	file := st.Files[pos]
	repoPath := st.Path
	return func() tea.Msg {
		return diffMsg{idx: idx, path: file.Path, body: gitx.Diff(repoPath, file.Path, file.Untracked)}
	}
}

// Update routes messages. It is the only place the model changes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case loadedMsg:
		m.states = msg.states
		m.warnings = msg.warnings
		m.fetchedAt = msg.at
		m.loading = false
		m.sel = clamp(m.sel, 0, max(0, len(m.states)-1))
		m.fileSel, m.diffOffset, m.diffBody, m.diffFor = 0, 0, "", ""
		if len(m.states) == 0 {
			return m, nil
		}
		return m, tea.Batch(m.loadDetails(m.sel), m.loadDiff(m.sel))

	case detailMsg:
		if msg.idx >= 0 && msg.idx < len(m.states) {
			m.states[msg.idx] = msg.st
		}
		return m, nil

	case diffMsg:
		if msg.idx == m.sel {
			m.diffFor, m.diffBody = msg.path, msg.body
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "ctrl+c":
		if m.help {
			m.help = false
			return m, nil
		}
		return m, tea.Quit

	case "?":
		m.help = !m.help
		return m, nil

	case "esc":
		m.help = false
		return m, nil

	case "r":
		m.loading = true
		return m, m.fetch()

	case "t":
		next := theme.Next(Current.Name)
		setTheme(next)
		if m.onTheme != nil {
			m.onTheme(next.Name)
		}
		return m, nil

	case "up", "k", "left", "h":
		if m.sel > 0 {
			return m.selectRepo(m.sel - 1)
		}

	case "down", "j", "right", "l":
		if m.sel < len(m.states)-1 {
			return m.selectRepo(m.sel + 1)
		}

	case "1", "2", "3", "4":
		m.tab = tabID(int(key.String()[0]-'0') - 1)
		m.diffOffset = 0
		return m, m.onTabEntered()

	case "tab":
		m.tab = (m.tab + 1) % tabCount
		m.diffOffset = 0
		return m, m.onTabEntered()

	case "shift+tab":
		m.tab = (m.tab + tabCount - 1) % tabCount
		m.diffOffset = 0
		return m, m.onTabEntered()

	case "J":
		if m.tab == tabChanges && len(m.states) > 0 {
			if m.fileSel < len(m.states[m.sel].Files)-1 {
				m.fileSel++
				m.diffOffset = 0
				return m, m.loadDiff(m.sel)
			}
		}

	case "K":
		if m.tab == tabChanges && len(m.states) > 0 {
			if m.fileSel > 0 {
				m.fileSel--
				m.diffOffset = 0
				return m, m.loadDiff(m.sel)
			}
		}

	case "ctrl+d", "pgdown":
		m.diffOffset += 12

	case "ctrl+u", "pgup":
		m.diffOffset = max(0, m.diffOffset-12)

	case "g":
		m.diffOffset = 0

	case "G":
		m.diffOffset = 1 << 20
	}
	return m, nil
}

func (m Model) selectRepo(idx int) (tea.Model, tea.Cmd) {
	m.sel = idx
	m.fileSel = 0
	m.diffOffset = 0
	m.diffBody = ""
	m.diffFor = ""
	return m, tea.Batch(m.loadDetails(idx), m.loadDiff(idx))
}

func (m Model) onTabEntered() tea.Cmd {
	switch m.tab {
	case tabChanges:
		return m.loadDiff(m.sel)
	case tabBranches:
		if len(m.states) > 0 && len(m.states[m.sel].Branches) == 0 {
			return m.loadDetails(m.sel)
		}
	}
	return nil
}

func copyState(st gitx.State) gitx.State {
	out := st
	out.Files = append([]gitx.FileChange(nil), st.Files...)
	out.Recent = append([]gitx.Commit(nil), st.Recent...)
	out.Branches = append([]gitx.Branch(nil), st.Branches...)
	out.WeekCounts = append([]int(nil), st.WeekCounts...)
	return out
}

func clamp(v, low, high int) int {
	return min(max(v, low), high)
}
