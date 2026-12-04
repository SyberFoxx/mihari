// Package ui renders the read-only repository panel. It never writes to a
// repository: every action here is navigation, refresh or a diff preview.
package ui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/SyberFoxx/mihari/internal/gitx"
	"github.com/SyberFoxx/mihari/internal/hub"
	"github.com/SyberFoxx/mihari/internal/scan"
	"github.com/SyberFoxx/mihari/internal/tasks"
	"github.com/SyberFoxx/mihari/internal/theme"
	"github.com/SyberFoxx/mihari/internal/watch"
)

type tabID int

const (
	tabSummary tabID = iota
	tabChanges
	tabHistory
	tabBranches
	tabReadme
	tabTasks
	tabGraph
	tabTimeline
	tabPulse
	tabCount
)

var tabNames = [tabCount]string{"Summary", "Changes", "History", "Branches", "Readme", "Tasks", "Graph", "Timeline", "Pulse"}

// focus is which half of the screen owns the arrows. The list and the pane
// are both scrollable, so exactly one of them can answer the keyboard.
const (
	focusList = iota
	focusDetail
)

// mode is which surface owns the keyboard.
type mode int

const (
	modeNormal mode = iota
	modeFilter
	modePalette
	modeThemes
	modeSearch
)

// Sorting orders the list under the left pane.
const (
	sortName = iota
	sortActivity
	sortChanged
	sortGroup
)

// Scope narrows the list to one half of the world.
const (
	scopeAll = iota
	scopeLocal
	scopeGithub
	scopeFailing
)

var scopeNames = []string{"all", "local only", "github only", "failing ci"}

var sortNames = []string{"name", "activity", "changed", "group"}

type loadedMsg struct {
	states   []gitx.State
	warnings []string
	at       time.Time
}

type detailMsg struct {
	idx   int
	st    gitx.State
	tasks tasks.List
}

type langsMsg struct {
	idx   int
	path  string
	langs []gitx.Language
}

type graphMsg struct {
	idx  int
	path string
	body string
}

type remoteMsg struct {
	idx  int
	name string
	data hub.Data
}

type branchMsg struct {
	idx    int
	branch string
	body   string
}

type hubMsg struct {
	idx  int
	info hub.Info
}

type commitMsg struct {
	idx  int
	hash string
	body string
}

type diffMsg struct {
	idx  int
	path string
	body string
}

type readmeMsg struct {
	idx  int
	text string
}

type toastExpiredMsg struct{}

type refreshTickMsg struct{}

type motionTickMsg struct{}

type watcherMsg struct{ watcher *watch.Watcher }

type changeMsg struct{ repo string }

type execDoneMsg struct{ err error }

// Model is the Bubble Tea model of the panel.
type Model struct {
	states   []gitx.State
	warnings []string
	roots    []string
	ignore   []string
	cfgPath  string

	sel     int
	tab     tabID
	focus   int
	fileSel int

	seen   map[string]string
	onSeen func(string, string)

	diffOffset int
	diffGoal   int
	diffBody   string
	diffFor    string
	diffSide   int // 0 auto, 1 on, 2 off

	readmeText   string
	readmeFor    string
	readmeOffset int
	readmeGoal   int

	motion bool
	frame  int

	attention bool
	scope     int
	execErr   error

	tasks        tasks.List
	hubInfo      hub.Info
	hubFor       string
	hubLoading   bool
	remoteData   hub.Data
	remoteFor    string
	remoteReadme string
	graphBody    string
	graphFor     string
	branchSel    int
	branchBody   string
	branchFor    string
	langs        []gitx.Language
	langFor      string
	commitSel    int
	commitFor    string
	commitBody   string

	w, h      int
	loading   bool
	bootStart time.Time
	bootSkip  bool
	help      bool
	fetchedAt time.Time

	github   bool
	sortMode int
	auto     bool
	watcher  *watch.Watcher

	mode     mode
	query    string
	palQuery string
	palette  int
	themeSel int
	themeWas string

	findQuery string
	findSel   int
	findTasks map[int][]tasks.Item

	toast     string
	toastWarn bool

	spinner   spinner.Model
	onTheme   func(string)
	onGithub  func(bool)
	onRefresh func()
}

// New builds the model from the configured roots.
func New(roots, ignore []string, cfgPath string, github bool, onTheme func(string), onGithub func(bool)) Model {
	return Model{
		roots:     roots,
		ignore:    ignore,
		cfgPath:   cfgPath,
		github:    github,
		tab:       tabSummary,
		sortMode:  sortActivity,
		loading:   true,
		auto:      true,
		spinner:   spinner.New(spinner.WithSpinner(spinner.Dot)),
		onTheme:   onTheme,
		onGithub:  onGithub,
		bootStart: time.Now(),
		motion:    motionOn,
		seen:      seenState,
		onSeen:    seenMark,
	}
}

// Init starts the first scan and names the window before the first frame.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.fetch(), m.spinner.Tick, tea.SetWindowTitle("mihari · scanning"), m.motionTick())
}

// motionTick is the clock that keeps the reveal and the drift alive. It is
// only started when the config asks for motion: with it off, the panel
// repaints on events and never on a timer.
func (m Model) motionTick() tea.Cmd {
	if !m.motion {
		return nil
	}
	return tea.Tick(110*time.Millisecond, func(time.Time) tea.Msg { return motionTickMsg{} })
}

// SetMotion turns the optional animation on or off.
var motionOn bool

// SetMotion is installed by main from the config.
func SetMotion(on bool) { motionOn = on }

var (
	seenState map[string]string
	seenMark  func(string, string)
)

// SetSeen installs the watermark: the commit each repository was last looked
// at, and the callback that persists a new one.
func SetSeen(seen map[string]string, mark func(string, string)) {
	seenState, seenMark = seen, mark
}

// bootWindow is the shortest the reveal may last, even when the scan is done.
const bootWindow = 850 * time.Millisecond

// booting reports whether the reveal owns the screen. It stays up while the
// scan runs and for a short minimum so a fast machine still sees it; any key
// skips it.
func (m Model) booting() bool {
	if m.bootSkip || m.bootStart.IsZero() {
		return false
	}
	if time.Since(m.bootStart) < bootWindow {
		return true
	}
	return m.loading && len(m.states) == 0
}

func (m Model) fetch() tea.Cmd {
	opts := scan.Options{
		Roots:  append([]string(nil), m.roots...),
		Ignore: append([]string(nil), m.ignore...),
		GitHub: m.github,
	}
	return func() tea.Msg {
		now := time.Now()
		states, warnings := scan.All(opts, now)
		return loadedMsg{states: states, warnings: warnings, at: now}
	}
}

// startWatch begins watching the git directories of every repository.
func (m Model) startWatch() tea.Cmd {
	if m.watcher != nil || len(m.states) == 0 {
		return nil
	}
	paths := make([]string, 0, len(m.states))
	for _, st := range m.states {
		paths = append(paths, st.Path)
	}
	return func() tea.Msg {
		watcher, err := watch.New(paths)
		if err != nil {
			return watcherMsg{}
		}
		return watcherMsg{watcher: watcher}
	}
}

// waitForChange blocks until the filesystem reports a burst of edits.
func (m Model) waitForChange() tea.Cmd {
	if m.watcher == nil {
		return nil
	}
	watcher := m.watcher
	return func() tea.Msg {
		change, ok := <-watcher.Events
		if !ok {
			return nil
		}
		return changeMsg{repo: change.Repo}
	}
}

// windowTitle is what the terminal tab says: the count that matters.
func (m Model) windowTitle() string {
	if len(m.states) == 0 {
		if m.loading {
			return "mihari · scanning"
		}
		return "mihari"
	}

	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}
	need := 0
	for _, st := range m.states {
		if needsAttention(st, now) {
			need++
		}
	}
	if need > 0 {
		return fmt.Sprintf("mihari · %d need attention", need)
	}
	if len(m.states) == 1 {
		return "mihari · 1 repo"
	}
	return fmt.Sprintf("mihari · %d repos", len(m.states))
}

// notifyOut is where an OSC 9 goes. Tests swap it for a buffer.
var notifyOut io.Writer = os.Stdout

// notifications is installed by main for a local run; an SSH session has no
// business raising notifications on the server's desktop.
var notifications bool

// SetNotifications turns desktop notifications on or off.
func SetNotifications(on bool) { notifications = on }

// notifyChange emits an OSC 9 for the terminal that supports it. Terminals
// that do not simply ignore the sequence.
func notifyChange(repo string) tea.Cmd {
	if !notifications {
		return nil
	}
	text := "mihari: a repository changed"
	if repo != "" {
		text = "mihari: " + repo + " changed"
	}
	return func() tea.Msg {
		_, _ = fmt.Fprintf(notifyOut, "\x1b]9;%s\x07", text)
		return nil
	}
}

// sortStates orders the list. The selection follows the repository, not the
// index, so a resort never moves you to a different one.
func (m *Model) sortStates() {
	keep := ""
	if len(m.states) > 0 && m.sel >= 0 && m.sel < len(m.states) {
		keep = m.states[m.sel].Path
	}

	switch m.sortMode {
	case sortActivity:
		sort.SliceStable(m.states, func(i, j int) bool {
			return m.states[i].Last.When.After(m.states[j].Last.When)
		})
	case sortChanged:
		sort.SliceStable(m.states, func(i, j int) bool {
			if m.states[i].Dirty != m.states[j].Dirty {
				return m.states[i].Dirty > m.states[j].Dirty
			}
			return m.states[i].Name < m.states[j].Name
		})
	case sortGroup:
		sort.SliceStable(m.states, func(i, j int) bool {
			if m.states[i].Group != m.states[j].Group {
				return m.states[i].Group < m.states[j].Group
			}
			return m.states[i].Name < m.states[j].Name
		})
	default:
		sort.SliceStable(m.states, func(i, j int) bool {
			return strings.ToLower(m.states[i].Name) < strings.ToLower(m.states[j].Name)
		})
	}

	for i, st := range m.states {
		if st.Path == keep {
			m.sel = i
			return
		}
	}
}

func (m Model) loadDetails(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	st := copyState(m.states[idx])
	repoPath := st.Path
	return func() tea.Msg {
		st.LoadBranches()
		st.LoadNumstat()
		return detailMsg{idx: idx, st: st, tasks: tasks.Read(repoPath)}
	}
}

func (m Model) loadDiff(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) {
		return nil
	}
	st := m.states[idx]
	if st.Remote || len(st.Files) == 0 {
		return nil
	}
	pos := clamp(m.fileSel, 0, len(st.Files)-1)
	file := st.Files[pos]
	repoPath := st.Path
	return func() tea.Msg {
		return diffMsg{idx: idx, path: file.Path, body: gitx.Diff(repoPath, file.Path, file.Untracked)}
	}
}

func (m Model) loadReadme(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	st := m.states[idx]
	width := m.readmeWidth()
	if m.readmeFor == st.Path && m.readmeText != "" {
		return nil
	}
	return func() tea.Msg {
		return readmeMsg{idx: idx, text: renderReadme(gitx.Readme(st.Path), width)}
	}
}

func (m Model) readmeWidth() int {
	right := m.w - listWidth
	if rest := m.w - listWidth; rest < 40 {
		right = max(40, m.w-30)
	}
	return max(20, right-4)
}

func (m Model) toastCmd(text string, warn bool) (Model, tea.Cmd) {
	m.toast = text
	m.toastWarn = warn
	return m, tea.Tick(2800*time.Millisecond, func(time.Time) tea.Msg { return toastExpiredMsg{} })
}

// Update routes messages. It is the only place the model changes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case spinner.TickMsg:
		// The spinner is also the clock of the boot screen. Once the scan and
		// the reveal are over it stops, so an idle panel stays still.
		if !m.loading && !m.booting() {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case motionTickMsg:
		m.frame++
		m.stepScroll()
		return m, m.motionTick()

	case toastExpiredMsg:
		m.toast = ""
		return m, nil

	case execDoneMsg:
		if msg.err != nil {
			m.execErr = msg.err
			return m.toastCmd("lazygit: "+msg.err.Error(), true)
		}
		m.loading = true
		return m, tea.Batch(m.fetch(), m.spinner.Tick)

	case watcherMsg:
		m.watcher = msg.watcher
		return m, m.waitForChange()

	case changeMsg:
		if !m.auto {
			return m, m.waitForChange()
		}
		return m, tea.Batch(notifyChange(msg.repo), m.fetch(), m.spinner.Tick)

	case loadedMsg:
		first := m.fetchedAt.IsZero()
		m.states = msg.states
		m.warnings = msg.warnings
		m.fetchedAt = msg.at
		m.loading = false
		m.sortStates()
		if first || m.sel >= len(m.states) {
			m.sel = 0
		}
		if visible := m.visible(); len(visible) > 0 && !m.matches(m.sel) {
			m.sel = visible[0]
		}
		m.fileSel, m.diffOffset, m.diffGoal, m.diffBody, m.diffFor = 0, 0, 0, "", ""
		m.readmeText, m.readmeFor, m.readmeOffset, m.readmeGoal = "", "", 0, 0
		m.langs, m.langFor = nil, ""
		if len(m.states) == 0 {
			return m, tea.SetWindowTitle(m.windowTitle())
		}
		title := tea.SetWindowTitle(m.windowTitle())
		if m.tab == tabPulse {
			return m, tea.Batch(m.loadDetails(m.sel), m.loadDiff(m.sel), m.startWatch(), m.loadCommit(m.sel), m.loadLanguages(m.sel), title)
		}
		if m.tab == tabReadme {
			return m, tea.Batch(m.loadDetails(m.sel), m.loadReadme(m.sel), m.startWatch(), m.loadCommit(m.sel), title)
		}
		return m, tea.Batch(m.loadDetails(m.sel), m.loadDiff(m.sel), m.startWatch(), m.loadCommit(m.sel), title)

	case detailMsg:
		if msg.idx >= 0 && msg.idx < len(m.states) {
			m.states[msg.idx] = msg.st
		}
		if msg.idx == m.sel {
			m.tasks = msg.tasks
			if m.tab == tabHistory {
				m.commitSel = 0
				return m, m.loadCommit(m.sel)
			}
		}
		return m, nil

	case langsMsg:
		if msg.idx == m.sel && msg.idx < len(m.states) && m.states[msg.idx].Path == msg.path {
			m.langs, m.langFor = msg.langs, msg.path
		}
		return m, nil

	case graphMsg:
		if msg.idx == m.sel {
			m.graphFor, m.graphBody = msg.path, msg.body
		}
		return m, nil

	case remoteMsg:
		if msg.idx == m.sel && m.states[msg.idx].FullName == msg.name {
			m.remoteData = msg.data
			m.remoteFor = msg.name
			m.remoteReadme = ""
			if msg.data.Readme != "" {
				m.remoteReadme = renderReadme(msg.data.Readme, m.readmeWidth())
			}
		}
		return m, nil

	case branchMsg:
		if msg.idx == m.sel {
			m.branchFor, m.branchBody = msg.branch, msg.body
		}
		return m, nil

	case hubMsg:
		m.hubLoading = false
		if msg.idx == m.sel {
			m.hubInfo = msg.info
			m.hubFor = m.states[msg.idx].Path
		}
		return m, nil

	case commitMsg:
		if msg.idx == m.sel && msg.hash == m.commitHash() {
			m.commitFor, m.commitBody = msg.hash, msg.body
		}
		return m, nil

	case diffMsg:
		if msg.idx == m.sel {
			m.diffFor, m.diffBody = msg.path, msg.body
		}
		return m, nil

	case readmeMsg:
		if msg.idx == m.sel {
			m.readmeFor = m.states[msg.idx].Path
			m.readmeText = msg.text
			m.readmeOffset, m.readmeGoal = 0, 0
		}
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeFilter:
		return m.handleFilterKey(key)
	case modePalette:
		return m.handlePaletteKey(key)
	case modeThemes:
		return m.handleThemeKey(key)
	case modeSearch:
		return m.handleFindKey(key)
	}

	if m.booting() {
		if key.String() == "q" || key.String() == "ctrl+c" {
			return m, tea.Quit
		}
		m.bootSkip = true
		return m, nil
	}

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
		if m.help {
			m.help = false
			return m, nil
		}
		if m.query != "" {
			m.query = ""
			m.sel = m.firstVisible()
			return m, nil
		}
		m.focus = focusList
		return m, nil

	case "t":
		return m.openThemes()

	case "/":
		m.mode = modeFilter
		m.query = ""
		return m, nil

	case "ctrl+f":
		return m.openFind()

	case "ctrl+k":
		m.mode = modePalette
		m.palQuery = ""
		m.palette = 0
		return m, nil

	case "r":
		m.loading = true
		return m, tea.Batch(m.fetch(), m.spinner.Tick)

	case "w":
		m.auto = !m.auto
		if m.auto {
			return m.toastCmd("live refresh on · watches .git", false)
		}
		return m.toastCmd("live refresh off", false)

	case "S":
		m.sortMode = (m.sortMode + 1) % len(sortNames)
		m.sortStates()
		return m.toastCmd("sort · "+sortNames[m.sortMode], false)

	case "up", "k":
		if m.focus == focusDetail {
			m.scroll(-1)
			return m, nil
		}
		return m.moveRepo(-1)

	case "down", "j":
		if m.focus == focusDetail {
			m.scroll(+1)
			return m, nil
		}
		return m.moveRepo(+1)

	case "left", "h":
		m.focus = focusList
		return m, nil

	case "right", "l", "enter":
		if len(m.states) == 0 {
			return m, nil
		}
		m.focus = focusDetail
		return m, nil

	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return m.setTab(tabID(key.String()[0] - '1'))

	case "tab":
		return m.setTab((m.tab + 1) % tabCount)

	case "[":
		return m.setTab(groupJump(m.tab, -1))

	case "]":
		return m.setTab(groupJump(m.tab, +1))

	case "shift+tab":
		return m.setTab((m.tab + tabCount - 1) % tabCount)

	case "J":
		if m.tab == tabChanges && len(m.states) > 0 && m.fileSel < len(m.states[m.sel].Files)-1 {
			m.fileSel++
			m.diffOffset, m.diffGoal = 0, 0
			return m, m.loadDiff(m.sel)
		}
		if m.tab == tabBranches && len(m.states) > 0 && m.branchSel < len(m.states[m.sel].Branches)-1 {
			m.branchSel++
			m.diffOffset, m.diffGoal = 0, 0
			return m, m.loadBranchDiff(m.sel)
		}
		if m.tab == tabHistory && len(m.states) > 0 && m.commitSel < len(m.states[m.sel].Recent)-1 {
			m.commitSel++
			m.diffOffset, m.diffGoal = 0, 0
			return m, m.loadCommit(m.sel)
		}

	case "K":
		if m.tab == tabChanges && len(m.states) > 0 && m.fileSel > 0 {
			m.fileSel--
			m.diffOffset, m.diffGoal = 0, 0
			return m, m.loadDiff(m.sel)
		}
		if m.tab == tabBranches && m.branchSel > 0 {
			m.branchSel--
			m.diffOffset, m.diffGoal = 0, 0
			return m, m.loadBranchDiff(m.sel)
		}
		if m.tab == tabHistory && m.commitSel > 0 {
			m.commitSel--
			m.diffOffset, m.diffGoal = 0, 0
			return m, m.loadCommit(m.sel)
		}

	case "ctrl+d", "pgdown":
		m.scroll(+12)

	case "ctrl+u", "pgup":
		m.scroll(-12)

	case "g":
		m.scrollReset()

	case "G":
		m.scrollEnd()

	case "y":
		return m.yank()

	case "o":
		return m.openRepo()

	case "d":
		return m.openLazygit()

	case "ctrl+g":
		model, cmd := m.toggleGithub()
		return model, tea.Batch(cmd, model.fetch(), model.spinner.Tick)

	case "ctrl+s":
		m.scope = (m.scope + 1) % len(scopeNames)
		m.sel = m.firstVisible()
		if m.scope == scopeGithub && !m.github {
			model, cmd := m.toggleGithub()
			return model, tea.Batch(cmd, model.fetch(), model.spinner.Tick)
		}
		return m.toastCmd("scope · "+scopeNames[m.scope], false)

	case "!":
		m.attention = !m.attention
		m.sel = m.firstVisible()
		if m.attention {
			return m.toastCmd(fmt.Sprintf("attention · %d repositories", len(m.visible())), false)
		}
		return m.toastCmd("attention off", false)

	case "s":
		if m.diffSide == 0 {
			m.diffSide = 2
		} else if m.diffSide == 2 {
			m.diffSide = 1
		} else {
			m.diffSide = 0
		}
		return m.toastCmd("diff side-by-side · "+m.diffSideLabel(), false)
	}
	return m, nil
}

func (m Model) handleFilterKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyEsc:
		m.mode = modeNormal
		m.query = ""
		m.sel = m.firstVisible()
		return m, nil
	case tea.KeyEnter:
		m.mode = modeNormal
		return m, nil
	case tea.KeyBackspace:
		if m.query != "" {
			r := []rune(m.query)
			m.query = string(r[:len(r)-1])
			if visible := m.visible(); len(visible) > 0 {
				m.sel = visible[0]
			}
		}
		return m, nil
	case tea.KeyCtrlU:
		m.query = ""
		m.sel = m.firstVisible()
		return m, nil
	case tea.KeyRunes, tea.KeySpace:
		if key.Type == tea.KeySpace {
			m.query += " "
		} else {
			m.query += string(key.Runes)
		}
		if visible := m.visible(); len(visible) > 0 {
			m.sel = visible[0]
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handlePaletteKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.paletteMatches()
	switch key.Type {
	case tea.KeyEsc:
		m.mode = modeNormal
		m.query = ""
		return m, nil
	case tea.KeyEnter:
		if len(items) == 0 {
			m.mode = modeNormal
			return m, nil
		}
		action := items[clamp(m.palette, 0, len(items)-1)]
		m.mode = modeNormal
		m.query = ""
		return m.runAction(action)
	case tea.KeyBackspace:
		if m.query != "" {
			r := []rune(m.query)
			m.query = string(r[:len(r)-1])
			m.palette = 0
		}
		return m, nil
	case tea.KeyUp:
		m.palette = max(0, m.palette-1)
		return m, nil
	case tea.KeyDown:
		m.palette = min(max(0, len(items)-1), m.palette+1)
		return m, nil
	case tea.KeyRunes, tea.KeySpace:
		if key.Type == tea.KeySpace {
			m.palQuery += " "
		} else {
			m.palQuery += string(key.Runes)
		}
		m.palette = 0
		return m, nil
	}
	return m, nil
}

// reloadThemes is installed by main so the picker can re-read the palette
// files that live next to the config. Nil keeps the startup registry.
var reloadThemes func()

// SetThemeSource installs the reload the palette picker runs when it opens.
func SetThemeSource(reload func()) { reloadThemes = reload }

// openThemes opens the picker with the palette that is active right now.
func (m Model) openThemes() (tea.Model, tea.Cmd) {
	if reloadThemes != nil {
		reloadThemes()
	}
	// A palette file can disappear while it is the active one; fall back
	// through the registry instead of keeping a colour that no longer exists.
	setTheme(theme.ByName(Current.Name))

	names := theme.Names()
	m.themeWas = Current.Name
	m.themeSel = 0
	for i, name := range names {
		if name == Current.Name {
			m.themeSel = i
		}
	}
	m.mode = modeThemes
	return m, nil
}

// findKind is what a global search matched.
type findKind int

const (
	findRepo findKind = iota
	findCommit
	findTask
)

// findHit is one line of the global search.
type findHit struct {
	kind   findKind
	idx    int
	text   string
	where  string
	commit int
}

// openFind loads every repository's declared tasks once and opens the search.
func (m Model) openFind() (tea.Model, tea.Cmd) {
	m.mode = modeSearch
	m.findQuery = ""
	m.findSel = 0
	m.findTasks = make(map[int][]tasks.Item, len(m.states))
	for i, st := range m.states {
		if st.Remote {
			continue
		}
		m.findTasks[i] = tasks.Read(st.Path).Items
	}
	return m, nil
}

// findHits crosses the three things a human remembers: the repository, the
// commit subject and the task line.
func (m Model) findHits() []findHit {
	query := strings.TrimSpace(m.findQuery)
	if query == "" {
		return nil
	}

	var hits []findHit
	for i, st := range m.states {
		if fuzzyMatch(query, st.Name) > 0 || fuzzyMatch(query, st.Path) > 0 {
			hits = append(hits, findHit{kind: findRepo, idx: i, text: st.Name})
		}
		for j, commit := range st.Recent {
			if fuzzyMatch(query, commit.Subject) > 0 {
				hits = append(hits, findHit{
					kind: findCommit, idx: i, commit: j,
					text: commit.Subject, where: st.Name,
				})
			}
		}
		for _, item := range m.findTasks[i] {
			if fuzzyMatch(query, item.Text) > 0 {
				hits = append(hits, findHit{
					kind: findTask, idx: i, text: item.Text, where: st.Name,
				})
			}
		}
	}

	const cap = 40
	if len(hits) > cap {
		hits = hits[:cap]
	}
	return hits
}

// handleFindKey types into the search and enters the chosen result.
func (m Model) handleFindKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	hits := m.findHits()

	switch key.String() {
	case "esc":
		m.mode = modeNormal
		m.findQuery = ""
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "enter":
		if len(hits) == 0 {
			m.mode = modeNormal
			return m, nil
		}
		return m.jumpTo(hits[clamp(m.findSel, 0, len(hits)-1)])
	case "up":
		m.findSel = max(0, m.findSel-1)
		return m, nil
	case "down":
		m.findSel = min(max(0, len(hits)-1), m.findSel+1)
		return m, nil
	case "ctrl+u":
		m.findQuery = ""
		m.findSel = 0
		return m, nil
	case "backspace":
		if m.findQuery != "" {
			runes := []rune(m.findQuery)
			m.findQuery = string(runes[:len(runes)-1])
			m.findSel = 0
		}
		return m, nil
	}

	if key.Type == tea.KeyRunes || key.Type == tea.KeySpace {
		if key.Type == tea.KeySpace {
			m.findQuery += " "
		} else {
			m.findQuery += string(key.Runes)
		}
		m.findSel = 0
	}
	return m, nil
}

// jumpTo opens the repository behind a hit, on the tab that shows it.
func (m Model) jumpTo(hit findHit) (tea.Model, tea.Cmd) {
	m.mode = modeNormal
	m.findQuery = ""
	m.focus = focusList

	model, _ := m.selectRepo(hit.idx)
	out := model.(Model)

	switch hit.kind {
	case findCommit:
		next, cmd := out.setTab(tabHistory)
		out = next.(Model)
		out.commitSel = hit.commit
		return out, tea.Batch(cmd, out.loadCommit(out.sel))
	case findTask:
		return out.setTab(tabTasks)
	}
	return out, nil
}

// handleThemeKey previews with the arrows and only writes on enter.
func (m Model) handleThemeKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	names := theme.Names()
	if len(names) == 0 {
		m.mode = modeNormal
		return m, nil
	}
	m.themeSel = clamp(m.themeSel, 0, len(names)-1)

	switch key.String() {
	case "esc", "q", "ctrl+c":
		setTheme(theme.ByName(m.themeWas))
		m.mode = modeNormal
		return m, nil
	case "enter", "t":
		name := names[m.themeSel]
		setTheme(theme.ByName(name))
		m.mode = modeNormal
		if m.onTheme != nil {
			m.onTheme(name)
		}
		return m.toastCmd("palette · "+name+" · saved", false)
	case "up", "k":
		m.themeSel = max(0, m.themeSel-1)
	case "down", "j":
		m.themeSel = min(len(names)-1, m.themeSel+1)
	case "home", "g":
		m.themeSel = 0
	case "end", "G":
		m.themeSel = len(names) - 1
	}

	setTheme(theme.ByName(names[m.themeSel]))
	return m, nil
}

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.booting() {
		if msg.Button == tea.MouseButtonLeft || msg.Button == tea.MouseButtonWheelUp ||
			msg.Button == tea.MouseButtonWheelDown {
			m.bootSkip = true
		}
		return m, nil
	}

	inPane := msg.X >= m.listPaneWidth()
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if inPane {
			m.scroll(-3)
			return m, nil
		}
		return m.moveRepo(-1)
	case tea.MouseButtonWheelDown:
		if inPane {
			m.scroll(+3)
			return m, nil
		}
		return m.moveRepo(+1)
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		if inPane {
			if len(m.states) > 0 {
				m.focus = focusDetail
			}
			return m, nil
		}
		m.focus = focusList
		if idx, ok := m.repoAtRow(msg.Y); ok {
			return m.selectRepo(idx)
		}
	}
	return m, nil
}

// repoAtRow maps a terminal row to a repository index in the list.
func (m Model) repoAtRow(row int) (int, bool) {
	if row < 2 || len(m.states) == 0 {
		return 0, false
	}
	// The list starts under the header; one line per repository, plus a group
	// line, plus a blank line between groups.
	y := 2
	group := ""
	var visible []int
	for i := range m.states {
		if !m.matches(i) {
			continue
		}
		visible = append(visible, i)
	}
	for _, idx := range visible {
		st := m.states[idx]
		if st.Group != group {
			group = st.Group
			if y > 2 {
				y++
			}
			y++
		}
		if y == row {
			return idx, true
		}
		y++
	}
	return 0, false
}

func (m Model) moveRepo(delta int) (tea.Model, tea.Cmd) {
	visible := m.visible()
	if len(visible) == 0 {
		return m, nil
	}
	pos := 0
	for i, idx := range visible {
		if idx == m.sel {
			pos = i
		}
	}
	pos = clamp(pos+delta, 0, len(visible)-1)
	return m.selectRepo(visible[pos])
}

func (m Model) selectRepo(idx int) (tea.Model, tea.Cmd) {
	if idx == m.sel {
		return m, nil
	}
	m.sel = idx
	m.markSeen(idx)
	m.fileSel = 0
	m.diffOffset, m.diffGoal = 0, 0
	m.diffBody = ""
	m.diffFor = ""
	m.readmeOffset, m.readmeGoal = 0, 0
	m.commitSel = 0
	m.commitBody = ""
	m.commitFor = ""
	m.hubInfo = hub.Info{}
	m.hubFor = ""
	m.hubLoading = false
	m.remoteData = hub.Data{}
	m.remoteFor = ""
	m.graphBody = ""
	m.graphFor = ""
	m.remoteReadme = ""
	m.branchSel = 0
	m.branchBody = ""
	m.branchFor = ""
	cmds := []tea.Cmd{m.loadDetails(idx), m.loadDiff(idx), m.loadReadme(idx), m.loadRemote(idx)}
	if m.tab == tabPulse {
		cmds = append(cmds, m.loadLanguages(idx))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) setTab(tab tabID) (tea.Model, tea.Cmd) {
	m.tab = tab
	m.diffOffset, m.diffGoal = 0, 0
	m.readmeOffset, m.readmeGoal = 0, 0
	switch tab {
	case tabChanges:
		return m, m.loadDiff(m.sel)
	case tabBranches:
		if len(m.states) > 0 && m.states[m.sel].Remote {
			return m, m.loadRemote(m.sel)
		}
		if len(m.states) > 0 && len(m.states[m.sel].Branches) == 0 {
			return m, tea.Batch(m.loadDetails(m.sel), m.loadHub(m.sel), m.loadBranchDiff(m.sel))
		}
		return m, tea.Batch(m.loadHub(m.sel), m.loadBranchDiff(m.sel))
	case tabReadme:
		if len(m.states) > 0 && m.states[m.sel].Remote {
			return m, m.loadRemote(m.sel)
		}
		return m, m.loadReadme(m.sel)
	case tabGraph:
		return m, m.loadGraph(m.sel)
	case tabPulse:
		return m, m.loadLanguages(m.sel)
	case tabHistory:
		if len(m.states) > 0 && m.states[m.sel].Remote {
			return m, m.loadRemote(m.sel)
		}
		return m, m.loadCommit(m.sel)
	}
	return m, nil
}

// toggleGithub turns the host view on or off without restarting.
func (m Model) toggleGithub() (Model, tea.Cmd) {
	m.github = !m.github
	m.hubInfo = hub.Info{}
	m.hubFor = ""
	m.hubLoading = false
	m.remoteData = hub.Data{}
	m.remoteFor = ""
	m.graphBody = ""
	m.graphFor = ""
	m.remoteReadme = ""
	m.branchSel = 0
	m.branchBody = ""
	m.branchFor = ""

	if m.onGithub != nil {
		m.onGithub(m.github)
	}
	m.loading = true
	m.hubInfo = hub.Info{}
	m.hubFor = ""
	m.remoteData = hub.Data{}
	m.remoteFor = ""
	m.graphBody = ""
	m.graphFor = ""

	if !m.github {
		return m.toastCmd("github off", false)
	}
	if !hub.Enabled() {
		return m.toastCmd("github on · gh is not installed", true)
	}
	return m.toastCmd("github on · asking the host", false)
}

// branchAt is the branch the Branches tab points at.
func (m Model) branchAt() (gitx.Branch, bool) {
	if len(m.states) == 0 {
		return gitx.Branch{}, false
	}
	st := m.states[m.sel]
	if len(st.Branches) == 0 {
		return gitx.Branch{}, false
	}
	return st.Branches[clamp(m.branchSel, 0, len(st.Branches)-1)], true
}

// loadBranchDiff reads what a branch carries that the trunk does not.
func (m Model) loadBranchDiff(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	branch, ok := m.branchAt()
	if !ok || branch.Name == "" {
		return nil
	}
	if m.branchFor == branch.Name {
		return nil
	}

	st := m.states[idx]
	base, repoPath := st.Base, st.Path
	return func() tea.Msg {
		return branchMsg{idx: idx, branch: branch.Name, body: gitx.BranchDiff(repoPath, base, branch.Name)}
	}
}

// loadGraph draws the topology of every branch.
func (m Model) loadGraph(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	st := m.states[idx]
	if m.graphFor == st.Path && m.graphBody != "" {
		return nil
	}
	repoPath := st.Path
	return func() tea.Msg {
		return graphMsg{idx: idx, path: repoPath, body: gitx.Graph(repoPath, 200)}
	}
}

// isNew reports whether a repository moved since the last time it was opened.
// A repository that was never opened has no watermark: there is no visit for
// it to be newer than, so it is not "new".
func (m Model) isNew(st gitx.State) bool {
	if st.Remote || st.OID == "" {
		return false
	}
	seen, ok := m.seen[st.Path]
	return ok && seen != st.OID
}

// markSeen records that a human is now looking at this repository.
func (m *Model) markSeen(idx int) {
	if idx < 0 || idx >= len(m.states) {
		return
	}
	st := m.states[idx]
	if st.OID == "" {
		return
	}
	if m.seen == nil {
		m.seen = map[string]string{}
	}
	if m.seen[st.Path] == st.OID {
		return
	}
	m.seen[st.Path] = st.OID
	if m.onSeen != nil {
		m.onSeen(st.Path, st.OID)
	}
}

// loadLanguages counts the tracked files of the selected repository. One
// read-only git call, only when the tab that needs it is open.
func (m Model) loadLanguages(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	path := m.states[idx].Path
	if m.langFor == path {
		return nil
	}
	return func() tea.Msg {
		return langsMsg{idx: idx, path: path, langs: gitx.Languages(path, 10*time.Second)}
	}
}

// loadRemote reads the host copy of a repository that is not on this disk.
func (m Model) loadRemote(idx int) tea.Cmd {
	if !m.github || idx < 0 || idx >= len(m.states) {
		return nil
	}
	st := m.states[idx]
	if !st.Remote || st.FullName == "" {
		return nil
	}
	if m.remoteFor == st.FullName {
		return nil
	}

	name := st.FullName
	return func() tea.Msg {
		return remoteMsg{idx: idx, name: name, data: hub.LoadRemote(name, 10*time.Second)}
	}
}

// loadHub asks the host what exists beyond this disk. It is opt-in: without
// --github or "github": true, the panel never touches the network.
func (m Model) loadHub(idx int) tea.Cmd {
	if !m.github || idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	st := m.states[idx]
	if m.hubFor == st.Path && !m.hubInfo.LoadedAt.IsZero() {
		return nil
	}

	local := make([]string, 0, len(st.Branches))
	for _, branch := range st.Branches {
		local = append(local, branch.Name)
	}
	repoPath := st.Path
	m.hubLoading = true
	return func() tea.Msg {
		return hubMsg{idx: idx, info: hub.Load(repoPath, local, 8*time.Second)}
	}
}

// commitHash is the commit the History tab points at.
func (m Model) commitHash() string {
	if len(m.states) == 0 {
		return ""
	}
	recent := m.states[m.sel].Recent
	if len(recent) == 0 {
		return ""
	}
	return recent[clamp(m.commitSel, 0, len(recent)-1)].Hash
}

// loadCommit reads the patch of one commit.
func (m Model) loadCommit(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.states) || m.states[idx].Remote {
		return nil
	}
	hash := m.commitHash()
	if hash == "" || hash == m.commitFor {
		return nil
	}
	repoPath := m.states[idx].Path
	return func() tea.Msg {
		return commitMsg{idx: idx, hash: hash, body: gitx.Show(repoPath, hash)}
	}
}

// groupJump moves between the two halves of the tab bar.
func groupJump(current tabID, delta int) tabID {
	group := 0
	for i, ids := range tabGroups {
		for _, id := range ids {
			if id == current {
				group = i
			}
		}
	}
	group = (group + delta + len(tabGroups)) % len(tabGroups)
	return tabGroups[group][0]
}

func (m *Model) scroll(delta int) {
	if m.tab == tabReadme {
		if m.motion {
			m.readmeGoal = max(0, m.readmeGoal+delta)
			return
		}
		m.readmeOffset = max(0, m.readmeOffset+delta)
		return
	}
	if m.motion {
		m.diffGoal = max(0, m.diffGoal+delta)
		return
	}
	m.diffOffset = max(0, m.diffOffset+delta)
}

// stepScroll walks the offsets to their targets. A third of the remaining
// distance per frame is fast enough to feel immediate and slow enough to see.
func (m *Model) stepScroll() {
	m.diffOffset = easeScroll(m.diffOffset, m.diffGoal)
	m.readmeOffset = easeScroll(m.readmeOffset, m.readmeGoal)
}

func easeScroll(current, goal int) int {
	if current == goal {
		return current
	}
	delta := goal - current
	step := delta / 3
	if step == 0 {
		if delta > 0 {
			step = 1
		} else {
			step = -1
		}
	}
	return current + step
}

func (m *Model) scrollReset() {
	m.diffOffset, m.diffGoal = 0, 0
	m.readmeOffset, m.readmeGoal = 0, 0
}

func (m *Model) scrollEnd() {
	// The renderers clamp a huge offset to the end; easing towards it would
	// take an absurd number of frames, so this one snaps.
	m.diffOffset, m.diffGoal = 1<<20, 1<<20
	m.readmeOffset, m.readmeGoal = 1<<20, 1<<20
}

func (m Model) diffSideLabel() string {
	switch m.diffSide {
	case 1:
		return "on"
	case 2:
		return "off"
	}
	return "auto"
}

func (m Model) yank() (tea.Model, tea.Cmd) {
	if len(m.states) == 0 {
		return m, nil
	}
	st := m.states[m.sel]

	var payload, label string
	if st.Remote {
		payload, label = "https://github.com/"+st.FullName, "repository link"
		return m.copyPayload(payload, label)
	}
	switch m.tab {
	case tabChanges:
		if len(st.Files) > 0 {
			payload = st.Files[clamp(m.fileSel, 0, len(st.Files)-1)].Path
			label = "file path"
		}
	case tabHistory:
		if m.commitHash() != "" {
			if url := gitx.CommitURL(st.Path, m.commitHash()); url != "" {
				payload, label = url, "commit link"
			} else {
				payload, label = st.Path, "repository path"
			}
		}
	case tabBranches:
		payload = st.Branch
		label = "branch"
	default:
		payload = st.Path
		label = "repository path"
	}

	return m.copyPayload(payload, label)
}

func (m Model) copyPayload(payload, label string) (tea.Model, tea.Cmd) {
	if payload == "" {
		return m.toastCmd("nothing to copy here", true)
	}
	if err := clipboard.WriteAll(payload); err != nil {
		return m.toastCmd("clipboard unavailable: "+err.Error(), true)
	}
	return m.toastCmd(label+" copied", false)
}

// openLazygit hands the repository to lazygit, which is where every write
// belongs. The panel suspends while it runs and rescans when it exits.
func (m Model) openLazygit() (tea.Model, tea.Cmd) {
	if len(m.states) == 0 {
		return m, nil
	}
	if m.states[m.sel].Remote {
		return m.toastCmd("not cloned here · press o to open it on github", true)
	}

	if _, err := exec.LookPath("lazygit"); err != nil {
		return m.toastCmd("lazygit is not installed", true)
	}

	cmd := exec.Command("lazygit")
	cmd.Dir = m.states[m.sel].Path
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg { return execDoneMsg{err: err} })
}

func (m Model) openRepo() (tea.Model, tea.Cmd) {
	if len(m.states) == 0 {
		return m, nil
	}
	st := m.states[m.sel]
	target := st.Path
	if st.Remote {
		target = "https://github.com/" + st.FullName
	}
	if m.tab == tabHistory {
		if url := gitx.CommitURL(st.Path, m.commitHash()); url != "" {
			target = url
		}
	}

	return m, func() tea.Msg {
		if err := exec.Command("xdg-open", target).Start(); err != nil {
			return toastExpiredMsg{}
		}
		return toastExpiredMsg{}
	}
}

// paletteActions is every command the palette offers.
var paletteActions = []string{
	"Rescan repositories",
	"Find everywhere",
	"Choose a colour palette",
	"Go to Summary",
	"Go to Changes",
	"Go to History",
	"Go to Branches",
	"Go to Readme",
	"Toggle side-by-side diff",
	"Toggle github",
	"Cycle scope: all, local, github",
	"Copy repository path",
	"Copy current branch",
	"Clear filter",
	"Quit",
}

func (m Model) paletteMatches() []string {
	if m.palQuery == "" {
		return paletteActions
	}
	type ranked struct {
		name  string
		score int
	}
	var hits []ranked
	for _, action := range paletteActions {
		if score := fuzzyMatch(m.palQuery, action); score > 0 {
			hits = append(hits, ranked{action, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })

	out := make([]string, len(hits))
	for i, hit := range hits {
		out[i] = hit.name
	}
	return out
}

func (m Model) runAction(action string) (tea.Model, tea.Cmd) {
	switch action {
	case "Rescan repositories":
		m.loading = true
		return m, tea.Batch(m.fetch(), m.spinner.Tick)
	case "Find everywhere":
		return m.openFind()
	case "Choose a colour palette":
		return m.openThemes()
	case "Go to Summary":
		return m.setTab(tabSummary)
	case "Go to Changes":
		return m.setTab(tabChanges)
	case "Go to History":
		return m.setTab(tabHistory)
	case "Go to Branches":
		return m.setTab(tabBranches)
	case "Go to Readme":
		return m.setTab(tabReadme)
	case "Toggle side-by-side diff":
		if m.diffSide == 0 {
			m.diffSide = 1
		} else {
			m.diffSide = 0
		}
		return m.toastCmd("diff side-by-side · "+m.diffSideLabel(), false)
	case "Copy repository path":
		return m.yank()
	case "Copy current branch":
		if len(m.states) == 0 {
			return m, nil
		}
		if err := clipboard.WriteAll(m.states[m.sel].Branch); err != nil {
			return m.toastCmd("clipboard unavailable: "+err.Error(), true)
		}
		return m.toastCmd("branch copied", false)
	case "Toggle github":
		model, cmd := m.toggleGithub()
		return model, tea.Batch(cmd, model.fetch(), model.spinner.Tick)
	case "Cycle scope: all, local, github":
		m.scope = (m.scope + 1) % len(scopeNames)
		m.sel = m.firstVisible()
		if m.scope == scopeGithub && !m.github {
			model, cmd := m.toggleGithub()
			return model, tea.Batch(cmd, model.fetch(), model.spinner.Tick)
		}
		return m.toastCmd("scope · "+scopeNames[m.scope], false)
	case "Clear filter":
		m.query = ""
		m.sel = m.firstVisible()
		return m, nil
	case "Quit":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) firstVisible() int {
	if visible := m.visible(); len(visible) > 0 {
		return visible[0]
	}
	return 0
}

// matches reports whether a repository passes the current filter.
func (m Model) matches(idx int) bool {
	if idx < 0 || idx >= len(m.states) {
		return false
	}
	st := m.states[idx]

	switch m.scope {
	case scopeLocal:
		if st.Remote {
			return false
		}
	case scopeGithub:
		if !st.Remote {
			return false
		}
	case scopeFailing:
		if !failingCI(st.CI) {
			return false
		}
	}

	if m.attention && !needsAttention(st, m.fetchedAt) {
		return false
	}
	if m.query == "" || m.tab == tabTimeline {
		return true
	}
	return fuzzyMatch(m.query, st.Name) > 0 || fuzzyMatch(m.query, st.Path) > 0
}

// failingCI is the set of conclusions a human calls broken.
func failingCI(ci string) bool {
	switch ci {
	case "failure", "timed_out", "cancelled", "action_required":
		return true
	}
	return false
}

// needsAttention is the only triage rule: a repository shows up when a human
// has to decide something about it.
func needsAttention(st gitx.State, now time.Time) bool {
	if st.Err != "" || st.Conflicts > 0 || st.Ahead > 0 {
		return true
	}
	if st.Dirty == 0 {
		return false
	}
	if st.Last.When.IsZero() {
		return true
	}
	return now.Sub(st.Last.When) > 7*24*time.Hour
}

func (m Model) visible() []int {
	out := make([]int, 0, len(m.states))
	for i := range m.states {
		if m.matches(i) {
			out = append(out, i)
		}
	}
	return out
}

// fuzzyMatch scores a subsequence match, 0 when the query does not fit.
// A match at word starts and contiguous runs scores higher.
func fuzzyMatch(query, target string) int {
	q := []rune(strings.ToLower(query))
	if len(q) == 0 {
		return 1
	}
	t := []rune(strings.ToLower(target))

	score, qi, prev := 0, 0, -2
	for ti := 0; ti < len(t) && qi < len(q); ti++ {
		if t[ti] != q[qi] {
			continue
		}
		score += 2
		if ti == prev+1 {
			score += 3
		} else if prev >= 0 {
			// Every skipped character makes the match less of a match.
			score -= min(3, ti-prev-1)
		}
		if ti == 0 || t[ti-1] == '/' || t[ti-1] == '-' || t[ti-1] == '_' {
			score += 4
		}
		if unicode.ToUpper([]rune(target)[ti]) == []rune(target)[ti] {
			score++
		}
		prev = ti
		qi++
	}
	if qi < len(q) {
		return 0
	}
	return score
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

var _ = fmt.Sprintf
