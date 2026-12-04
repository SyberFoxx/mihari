package ui

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/gitx"
	"github.com/SyberFoxx/mihari/internal/hub"
	"github.com/SyberFoxx/mihari/internal/theme"
)

var (
	colAccent  lipgloss.Color
	colAccent2 lipgloss.Color
	colDim     lipgloss.Color
	colText    lipgloss.Color
	colOk      lipgloss.Color
	colWarn    lipgloss.Color
	colBad     lipgloss.Color
	colSelBg   lipgloss.Color
	colSelFg   lipgloss.Color
	colShadow  lipgloss.Color

	stTitle   lipgloss.Style
	stAccent  lipgloss.Style
	stAccent2 lipgloss.Style
	stDim     lipgloss.Style
	stText    lipgloss.Style
	stOk      lipgloss.Style
	stWarn    lipgloss.Style
	stBad     lipgloss.Style
	stSel     lipgloss.Style

	gradFrom string
	gradTo   string
)

// Current is the palette in use.
var Current = theme.Builtin[0]

// setTheme rebuilds every style from one palette.
func setTheme(t theme.Theme) {
	Current = t
	gradFrom, gradTo = t.Accent, t.Accent2

	colAccent = lipgloss.Color(t.Accent)
	colAccent2 = lipgloss.Color(t.Accent2)
	colDim = lipgloss.Color(t.Dim)
	colText = lipgloss.Color(t.Text)
	colOk = lipgloss.Color(t.Ok)
	colWarn = lipgloss.Color(t.Warn)
	colBad = lipgloss.Color(t.Bad)
	colSelBg = lipgloss.Color(t.SelBg)
	colSelFg = lipgloss.Color(t.SelFg)
	colShadow = lipgloss.Color(darkenHex(t.SelBg, 0.65))

	stTitle = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stAccent = lipgloss.NewStyle().Foreground(colAccent)
	stAccent2 = lipgloss.NewStyle().Foreground(colAccent2)
	stDim = lipgloss.NewStyle().Foreground(colDim)
	stText = lipgloss.NewStyle().Foreground(colText)
	stOk = lipgloss.NewStyle().Foreground(colOk)
	stWarn = lipgloss.NewStyle().Foreground(colWarn)
	stBad = lipgloss.NewStyle().Foreground(colBad)
	stSel = lipgloss.NewStyle().Background(colSelBg).Foreground(colSelFg).Bold(true)

	applyBorder()
}

// SetTheme switches palette for the rest of the process.
func SetTheme(name string) theme.Theme {
	t := theme.ByName(name)
	setTheme(t)
	return t
}

var (
	iFile     string
	iUpstream string
	iClock    string
	iTag      string
)

// SetIcons turns Nerd Font glyphs on or off. Off is always safe.
func SetIcons(on bool) {
	if !on {
		iFile, iUpstream, iClock, iTag = "", "", "", ""
		return
	}
	iFile = "\uf016 "
	iUpstream = "\uf0e2 "
	iClock = "\uf017 "
	iTag = "\uf02b "
}

func init() {
	setTheme(theme.Builtin[0])
}

// borderSet is the box drawing the frame uses.
type borderSet struct {
	tl, tr, bl, br, h, v string
}

var (
	bordersRounded = borderSet{"╭", "╮", "╰", "╯", "─", "│"}
	bordersHeavy   = borderSet{"┏", "┓", "┗", "┛", "━", "┃"}
	bordersDouble  = borderSet{"╔", "╗", "╚", "╝", "═", "║"}
	bordersASCII   = borderSet{"+", "+", "+", "+", "-", "|"}
	currentBorder  = bordersRounded

	// borderChoice is what the config asked for. Empty and "auto" both mean
	// the palette decides, so a theme can bring its own frame.
	borderChoice string
)

// SetBorder selects the box drawing style. "auto" follows the palette.
func SetBorder(kind string) {
	borderChoice = strings.ToLower(strings.TrimSpace(kind))
	applyBorder()
}

// applyBorder resolves the config choice against the palette in use.
func applyBorder() {
	kind := borderChoice
	if kind == "" || kind == "auto" {
		kind = strings.ToLower(Current.Border)
	}

	switch kind {
	case "double":
		currentBorder = bordersDouble
	case "heavy":
		currentBorder = bordersHeavy
	case "ascii":
		currentBorder = bordersASCII
	default:
		currentBorder = bordersRounded
	}
}

const listWidth = 46

// listPaneWidth is where the list ends and the pane begins.
func (m Model) listPaneWidth() int {
	leftW := listWidth
	if rest := m.w - leftW; rest < 40 {
		leftW = max(30, m.w-40)
	}
	return leftW
}

// View draws the whole panel.
func (m Model) View() string {
	if m.w <= 0 || m.h <= 0 {
		return "repos · starting…"
	}
	if m.w < 56 || m.h < 14 {
		return fmt.Sprintf("repos · terminal too small (%d×%d)\nneed at least 56×14", m.w, m.h)
	}

	if m.booting() {
		return strings.Join(centerBlock(m.bootLines(), m.w, m.h), "\n")
	}
	if len(m.states) == 0 && !m.loading {
		return strings.Join(centerBlock(m.emptyLines(), m.w, m.h), "\n")
	}

	leftW := m.listPaneWidth()
	bodyH := max(6, m.h-2)

	var body string
	if m.help {
		body = m.helpPane(m.w, bodyH)
	} else {
		body = lipgloss.JoinHorizontal(lipgloss.Top,
			m.leftPane(leftW, bodyH),
			m.rightPane(m.w-leftW, bodyH),
		)
	}

	bodyLines := strings.Split(body, "\n")
	if m.mode == modePalette {
		box := m.paletteBox()
		boxWidth := visibleWidth(box[0])
		x := max(0, (m.w-boxWidth)/2)
		y := max(0, (len(bodyLines)-len(box))/2)
		bodyLines = composeAt(bodyLines, box, x, y, m.w)
	}
	if m.mode == modeThemes {
		box := m.themeBox()
		boxWidth := visibleWidth(box[0])
		x := max(0, (m.w-boxWidth)/2)
		y := max(0, (len(bodyLines)-len(box))/2)
		bodyLines = composeAt(bodyLines, box, x, y, m.w)
	}
	if m.mode == modeSearch {
		box := m.findBox()
		boxWidth := visibleWidth(box[0])
		x := max(0, (m.w-boxWidth)/2)
		y := max(0, (len(bodyLines)-len(box))/2)
		bodyLines = composeAt(bodyLines, box, x, y, m.w)
	}
	if m.toast != "" {
		box := m.toastBox()
		boxWidth := visibleWidth(box[0])
		x := max(0, m.w-boxWidth-1)
		y := max(0, len(bodyLines)-2)
		bodyLines = composeAt(bodyLines, box, x, y, m.w)
	}

	return m.header() + "\n" + strings.Join(bodyLines, "\n") + "\n" + m.footer()
}

// bootLines draws the reveal: the wordmark appears letter by letter while the
// scan counts the roots. It is short on purpose, and any key skips it.
func (m Model) bootLines() []string {
	elapsed := time.Since(m.bootStart)
	word := "mihari"
	revealed := clamp(int(elapsed/(80*time.Millisecond)), 0, len(word))

	lines := []string{
		"",
		gradientPhase(word[:revealed], gradFrom, gradTo, m.phase()) + stDim.Render(word[revealed:]),
		stDim.Render("the one who keeps watch"),
		"",
		m.bootBar(elapsed),
		"",
	}

	roots := m.roots
	if len(roots) == 0 {
		roots = []string{"the home directory"}
	}
	for i, root := range roots {
		if i == 4 {
			lines = append(lines, stDim.Render(fmt.Sprintf("… and %d more", len(roots)-4)))
			break
		}
		lines = append(lines, stDim.Render("· ")+stText.Render(root))
	}

	lines = append(lines, "", stDim.Render("any key skips"))
	return lines
}

// bootBar is the indeterminate progress of the scan: a comet that crosses the
// line again and again instead of pretending to know a percentage.
func (m Model) bootBar(elapsed time.Duration) string {
	const cells = 28

	pos := int(elapsed/(85*time.Millisecond)) % (cells + 10)
	var b strings.Builder
	for i := 0; i < cells; i++ {
		switch {
		case i <= pos && i > pos-7:
			b.WriteString(stAccent.Render("━"))
		case i <= pos:
			b.WriteString(stAccent2.Render("─"))
		default:
			b.WriteString(stDim.Render("─"))
		}
	}

	status := fmt.Sprintf("scanning %d roots", len(m.roots))
	if !m.loading {
		status = fmt.Sprintf("%d repositories", len(m.states))
	}
	return b.String() + "  " + stText.Render(status)
}

// emptyLines is the scene shown when the scan found nothing: a radar that
// watches anyway, plus the one place to fix it.
func (m Model) emptyLines() []string {
	art := []string{
		"            ·",
		"        ·       ·",
		"    ·     ╭─────╮     ·",
		"       ·  │  ·  │  ·",
		"  ·       │ ╱◉  │       ·",
		"       ·  │ ·   │  ·",
		"    ·     ╰─────╯     ·",
		"        ·       ·",
		"            ·",
	}

	lines := make([]string, 0, len(art)+8)
	for _, line := range art {
		if i := strings.Index(line, "◉"); i >= 0 {
			lines = append(lines, stDim.Render(line[:i])+stAccent.Render("◉")+stDim.Render(line[i+len("◉"):]))
			continue
		}
		lines = append(lines, stDim.Render(line))
	}

	lines = append(lines,
		"",
		stAccent.Bold(true).Render("no repositories found"),
		stText.Render("add the directory that holds them to \"roots\""),
		stDim.Render("config: "+m.cfgPath),
		"",
		stDim.Render("r rescans · ? shows the keys"),
	)
	for _, warning := range m.warnings {
		lines = append(lines, stWarn.Render("warning: "+warning))
	}
	return lines
}

// centerBlock puts a block in the middle of the screen, padding every line to
// the exact width so the frame stays a rectangle.
func centerBlock(lines []string, w, h int) []string {
	top := max(0, (h-len(lines))/2)
	blank := strings.Repeat(" ", w)

	out := make([]string, 0, h)
	for i := 0; i < top; i++ {
		out = append(out, blank)
	}
	for _, line := range lines {
		left := max(0, (w-visibleWidth(line))/2)
		out = append(out, clipStyled(strings.Repeat(" ", left)+line, w))
	}
	for len(out) < h {
		out = append(out, blank)
	}
	if len(out) > h {
		out = out[:h]
	}
	return out
}

func (m Model) header() string {
	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	changed, ahead, idle := 0, 0, 0
	for _, st := range m.states {
		changed += st.Dirty
		ahead += st.Ahead
		if !st.Last.When.IsZero() && now.Sub(st.Last.When) > 7*24*time.Hour {
			idle++
		}
	}

	left := m.wordmark() + "  " + stDim.Render(fmt.Sprintf(
		"%d repos · %d changed files · %d unpushed · %d idle >7d",
		len(m.states), changed, ahead, idle))

	right := ""
	if m.loading {
		right = m.scanBadge()
	} else if !m.fetchedAt.IsZero() {
		right = stDim.Render("scanned " + m.fetchedAt.Format("15:04:05"))
	}

	gap := m.w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return clipStyled(left+strings.Repeat(" ", gap)+right, m.w)
}

func (m Model) leftPane(w, h int) string {
	inner := w - 2
	var lines []string
	group := ""

	visible := m.visible()
	if len(visible) == 0 {
		lines = append(lines, "", stWarn.Render("  "+m.emptyListHint()))
	}

	grouped := m.sortMode == sortGroup
	for _, i := range visible {
		st := m.states[i]
		if grouped && st.Group != group {
			group = st.Group
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, stDim.Render(" "+group))
		}

		if i == m.sel {
			lines = append(lines, stSel.Render(fitPlain("▸ "+repoRowPlain(st, inner-2), inner)))
			continue
		}
		prefix := "  "
		if m.isNew(st) {
			prefix = stAccent.Render("● ")
		}
		lines = append(lines, prefix+repoRowColored(st, inner-2))
	}

	if len(lines) == 0 {
		lines = []string{"", stDim.Render(" scanning…")}
	}

	title := "mihari"
	switch m.scope {
	case scopeLocal:
		title = fmt.Sprintf("mihari · local %d", len(visible))
	case scopeGithub:
		title = fmt.Sprintf("mihari · github %d", len(visible))
	case scopeFailing:
		title = fmt.Sprintf("mihari · failing %d", len(visible))
	}
	if m.attention {
		title += fmt.Sprintf(" · !%d", len(visible))
	}
	switch m.mode {
	case modeFilter:
		title = "mihari · /" + m.query + "▏"
	case modePalette:
		title = "mihari"
	case modeThemes:
		title = "mihari · palette"
	case modeSearch:
		title = "mihari · find"
	default:
		if m.query != "" {
			title = "mihari · /" + m.query
		}
	}
	return frame(title, lines, w, h, m.focus == focusList)
}

// row is one repository row, already fitted to its columns.
type row struct {
	name   string
	branch string
	sync   string
	dirty  string
	ci     string
	weeks  []int
	sparkW int
}

func newRow(st gitx.State, width int) row {
	branch := st.Branch
	if st.Detached {
		branch = "detached"
	}
	if branch == "" {
		branch = "—"
	}

	sync := "—"
	switch {
	case st.Ahead > 0 || st.Behind > 0:
		sync = fmt.Sprintf("↑%d↓%d", st.Ahead, st.Behind)
	case st.Upstream != "":
		sync = "ok"
	}

	dirty := "·"
	if st.Dirty > 0 {
		dirty = fmt.Sprintf("%d●", st.Dirty)
	}
	if st.Conflicts > 0 {
		dirty = fmt.Sprintf("%d!", st.Dirty)
	}

	mark, _ := ciMark(st)

	// 12 name + 1 + 7 branch + 1 + 5 sync + 1 + 3 dirty + 1 + 1 ci + 1 = 33
	return row{
		name:   fitPlain(st.Name, 12),
		branch: fitPlain(branch, 7),
		sync:   fitPlain(sync, 5),
		dirty:  fitPlain(dirty, 3),
		ci:     fitPlain(mark, 1),
		weeks:  st.WeekCounts,
		sparkW: max(4, width-33),
	}
}

func (r row) plain() string {
	return r.name + " " + r.branch + " " + r.sync + " " + r.dirty + " " + r.ci + " " +
		sparkTail(r.weeks, r.sparkW)
}

// ciMark is one cell of pipeline: a tick, a cross, a dot while running, and a
// blank when the panel has no CI information for the repository.
func ciMark(st gitx.State) (string, lipgloss.Style) {
	switch st.CI {
	case "success":
		return "✓", stOk
	case "failure", "timed_out":
		return "✗", stBad
	case "running":
		return "…", stWarn
	case "cancelled":
		return "−", stDim
	}
	return " ", stDim
}

func repoRowPlain(st gitx.State, width int) string {
	return newRow(st, width).plain()
}

func repoRowColored(st gitx.State, width int) string {
	r := newRow(st, width)

	nameStyle := repoAccent(st.Name)
	dirtyStyle := stDim
	if st.Dirty > 0 {
		nameStyle = nameStyle.Bold(true)
		dirtyStyle = stWarn
	}
	if st.Conflicts > 0 {
		dirtyStyle = stBad.Bold(true)
	}

	syncStyle := stDim
	if st.Ahead > 0 || st.Behind > 0 {
		syncStyle = stWarn
	}

	_, ciStyle := ciMark(st)

	return nameStyle.Render(r.name) + " " +
		stDim.Render(r.branch) + " " +
		syncStyle.Render(r.sync) + " " +
		dirtyStyle.Render(r.dirty) + " " +
		ciStyle.Render(r.ci) + " " +
		sparkStyled(r.weeks, r.sparkW)
}

func (m Model) rightPane(w, h int) string {
	if len(m.states) == 0 {
		lines := []string{
			"",
			stDim.Render("  no repositories found"),
			"",
			stDim.Render("  config: " + m.cfgPath),
			stDim.Render("  add the directory that holds them to \"roots\""),
		}
		for _, warning := range m.warnings {
			lines = append(lines, stWarn.Render("  warning: "+warning))
		}
		return frame("mihari", lines, w, h, true)
	}

	st := m.states[m.sel]
	inner := w - 2
	innerH := h - 2

	tabRows := m.tabBarRows(inner)
	avail := innerH - 1 - len(tabRows)

	var body []string
	switch m.tab {
	case tabSummary:
		body = m.summaryLines(st, inner, avail)
	case tabChanges:
		body = m.changesLines(st, inner, avail)
	case tabHistory:
		body = m.historyLines(st)
	case tabBranches:
		body = m.branchesLines(st)
	case tabReadme:
		text := m.readmeText
		if st.Remote {
			text = m.remoteReadme
		}
		body = readmeLines(text, avail, m.readmeOffset)
	case tabTasks:
		body = m.tasksLines(avail)
	case tabGraph:
		body = m.graphLines(st, avail)
	case tabTimeline:
		body = m.timelineLines(avail)
	case tabPulse:
		body = m.pulseLines(st, inner, avail)
	}

	// Tabs that draw a list rather than a paged body scroll as a whole; the
	// ones that page themselves (diff, readme, graph, timeline) already know
	// how to move. Windowing twice would move the content twice as fast.
	switch m.tab {
	case tabSummary, tabHistory, tabBranches, tabTasks, tabPulse:
		body = windowLines(body, m.diffOffset, avail)
	}

	lines := append(append([]string{}, tabRows...), "")
	lines = append(lines, body...)
	return frame(st.Name+"  ·  "+tabNames[m.tab], lines, w, h, m.focus == focusDetail)
}

// windowLines shows one screenful of a longer body and says where it is. The
// scroll position is clamped here, so a body that shrank never leaves the
// viewport past its end.
func windowLines(lines []string, offset, height int) []string {
	height = max(1, height)
	if len(lines) <= height {
		return lines
	}

	body := max(1, height-1) // one row belongs to the position hint
	offset = clamp(offset, 0, len(lines)-body)
	end := min(len(lines), offset+body)

	out := make([]string, 0, body+1)
	out = append(out, lines[offset:end]...)
	out = append(out, stDim.Render(fmt.Sprintf("  %d–%d of %d · ↑↓ scroll · g/G ends",
		offset+1, end, len(lines))))
	return out
}

// tabGroups are the two halves of the panel: what this repository is doing,
// and what surrounds it. The bar renders as one row when it fits and as two
// when it does not, so a narrow terminal loses a line instead of a tab.
var tabGroups = [][]tabID{
	{tabSummary, tabChanges, tabHistory, tabBranches},
	{tabReadme, tabTasks, tabGraph, tabTimeline, tabPulse},
}

// tabBarRows lays the tabs out, cheapest shape first: one row with counts, one
// row without, two rows with counts, two rows without.
func (m Model) tabBarRows(inner int) []string {
	// Richest shape first: one row, then two, then everything off.
	for _, style := range []tabStyle{
		{counts: true, numbers: true},
		{counts: false, numbers: true},
		{counts: true, numbers: false},
		{counts: false, numbers: false},
	} {
		if line := m.tabRow(style); visibleWidth(line) <= inner {
			return []string{line}
		}
	}
	for _, style := range []tabStyle{
		{counts: true, numbers: true},
		{counts: false, numbers: true},
		{counts: false, numbers: false},
	} {
		rows := m.tabRowsTwo(style)
		if visibleWidth(rows[0]) <= inner && visibleWidth(rows[1]) <= inner {
			return rows
		}
	}
	return m.tabRowsTwo(tabStyle{})
}

// tabStyle is how much detail the bar can afford.
type tabStyle struct {
	counts  bool
	numbers bool
}

func (m Model) tabRow(style tabStyle) string {
	return " " + m.tabGroup(tabGroups[0], style) +
		stDim.Render("│") + m.tabGroup(tabGroups[1], style)
}

func (m Model) tabRowsTwo(style tabStyle) []string {
	return []string{
		" " + m.tabGroup(tabGroups[0], style),
		" " + m.tabGroup(tabGroups[1], style),
	}
}

// tabGroup renders one half of the bar.
func (m Model) tabGroup(ids []tabID, style tabStyle) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		label := " "
		if style.numbers {
			label += fmt.Sprintf("%d ", int(id)+1)
		}
		label += tabNames[id]
		if style.counts {
			if n := m.tabCount(id); n > 0 {
				label += fmt.Sprintf(" %d", n)
			}
		}
		label += " "

		switch {
		case id == m.tab:
			parts = append(parts, stSel.Render(label))
		case m.tabBad(id):
			parts = append(parts, stBad.Render(label))
		default:
			parts = append(parts, stDim.Render(label))
		}
	}
	return strings.Join(parts, "")
}

// tabCount is the badge a tab would show.
func (m Model) tabCount(id tabID) int {
	if len(m.states) == 0 {
		return 0
	}
	switch id {
	case tabChanges:
		return m.states[m.sel].Dirty
	case tabTasks:
		return m.tasks.Pending()
	}
	return 0
}

// tabBad marks a tab whose badge is a problem, not a count.
func (m Model) tabBad(id tabID) bool {
	return id == tabChanges && len(m.states) > 0 && m.states[m.sel].Conflicts > 0
}

func (m Model) summaryLines(st gitx.State, inner, avail int) []string {
	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	if st.Remote {
		return m.remoteCard(st, now)
	}

	branch := st.Branch
	if st.Detached {
		branch = "detached HEAD"
	}
	if branch == "" {
		branch = "no branch"
	}

	sync := "no upstream"
	if st.Upstream != "" {
		switch {
		case st.Ahead > 0 && st.Behind > 0:
			sync = fmt.Sprintf("↑%d ahead · ↓%d behind", st.Ahead, st.Behind)
		case st.Ahead > 0:
			sync = fmt.Sprintf("↑%d ahead", st.Ahead)
		case st.Behind > 0:
			sync = fmt.Sprintf("↓%d behind", st.Behind)
		default:
			sync = "up to date"
		}
	}

	last := "no commits yet"
	if !st.Last.When.IsZero() {
		last = fmt.Sprintf("%s ago · %s", ago(st.Last.When, now), st.Last.Subject)
	}

	lines := []string{
		" " + repoAccent(st.Name).Render("● ") + stAccent.Render(branch) + stDim.Render("  ·  "+sync),
		kv(iFile+"path", st.Path),
		kv(iUpstream+"upstream", orDash(st.Upstream)),
		kv(iTag+"tag", tagLine(st)),
		kv(iClock+"last", last),
		"",
	}

	year := gitx.WeeklyCounts(st.Daily, now, 52)
	peak := maxOf(year)
	thisWeek := 0
	if len(year) > 0 {
		thisWeek = year[len(year)-1]
	}

	lines = append(lines, " "+stDim.Render(fmt.Sprintf(
		"activity · %d commits this year · peak %d a week", sumDaily(st.Daily), peak)))

	gauge := max(6, min(16, inner-26))
	lines = append(lines, "  "+stDim.Render("this week ")+progressBar(thisWeek, max(peak, 1), gauge, stOk))

	for _, row := range brailleChart(year, max(12, inner-2), 4) {
		lines = append(lines, "  "+stAccent.Render(row))
	}

	// The calendar is nine rows (a blank, the month names, seven weeks) and
	// three more rows close the summary after it: only draw it when the whole
	// body fits without scrolling.
	if avail >= len(lines)+12 {
		cols := min(53, max(8, inner-2))
		if grid, months := calendarGrid(st.Daily, now, cols); grid != nil {
			lines = append(lines, "", " "+stDim.Render(strings.TrimRight(months, " ")))
			for row := range grid {
				var b strings.Builder
				for _, level := range grid[row] {
					if level < 0 {
						b.WriteString(" ")
						continue
					}
					b.WriteString(calStyle(level).Render(string(heatRunes[level])))
				}
				lines = append(lines, " "+b.String())
			}
		}
	}

	lines = append(lines, "", " "+m.breakdown(st))
	if st.Dirty > 0 {
		lines = append(lines, " "+m.changeBar(st, max(10, inner-2)))
	}

	if st.Err != "" {
		lines = append(lines, "", " "+stBad.Render(st.Err))
	}
	return lines
}

// remoteCard describes a repository that only exists on the account.
func (m Model) remoteCard(st gitx.State, now time.Time) []string {
	visibility := "public"
	if st.Private {
		visibility = "private"
	}
	if st.Fork {
		visibility += " · fork"
	}

	description := st.Description
	if description == "" {
		description = "no description"
	}

	lines := []string{
		" " + repoAccent(st.Name).Render("● ") + stAccent.Render(st.FullName) + stDim.Render("  ·  "+visibility),
		kv(iFile+"language", orDash(st.Language)),
		kv(iClock+"pushed", fmt.Sprintf("%s ago", ago(st.PushedAt, now))),
		kv(iUpstream+"stars", fmt.Sprintf("%d", st.Stars)),
		"",
		" " + stText.Render(description),
		"",
		" " + stWarn.Render("not cloned on this machine"),
		" " + stDim.Render("o opens it on github · y copies the link"),
	}
	return lines
}

// changeBar draws the proportional weight of each kind of change.
func (m Model) changeBar(st gitx.State, width int) string {
	return stackedBar([]segment{
		{st.Modified, stWarn},
		{st.Added, stOk},
		{st.Deleted, stBad},
		{st.Renamed, stAccent},
		{st.Untracked, stDim},
		{st.Conflicts, stBad.Bold(true)},
	}, width)
}

// tagLine describes the nearest release and how far HEAD moved past it.
func tagLine(st gitx.State) string {
	if st.Tag == "" {
		return "no tags"
	}
	if st.TagAhead == 0 {
		return st.Tag + " · at the tag"
	}
	return fmt.Sprintf("%s · %d commits since", st.Tag, st.TagAhead)
}

func sumDaily(daily map[string]int) int {
	total := 0
	for _, v := range daily {
		total += v
	}
	return total
}

func (m Model) breakdown(st gitx.State) string {
	if st.Dirty == 0 {
		return stOk.Render("clean working tree")
	}
	var parts []string
	add := func(n int, label string, style lipgloss.Style) {
		if n > 0 {
			parts = append(parts, style.Render(fmt.Sprintf("%d %s", n, label)))
		}
	}
	add(st.Modified, "modified", stWarn)
	add(st.Added, "added", stOk)
	add(st.Deleted, "deleted", stBad)
	add(st.Renamed, "renamed", stAccent)
	add(st.Untracked, "untracked", stDim)
	add(st.Conflicts, "conflicts", stBad)
	return strings.Join(parts, stDim.Render(" · "))
}

func (m Model) historyLines(st gitx.State) []string {
	if st.Remote {
		return m.remoteHistory(st)
	}
	if len(st.Recent) == 0 {
		return []string{"", stDim.Render("  no commits yet")}
	}

	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	lines := []string{stDim.Render(" " + fitPlain("commit", 8) + fitPlain("when", 6) + fitPlain("author", 14) + "subject")}
	for i, c := range st.Recent {
		hash := c.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}
		subject := c.Subject
		if subject == "" {
			subject = "(no subject)"
		}
		row := " " + fitPlain(hash, 8) + fitPlain(ago(c.When, now), 6) + fitPlain(c.Author, 14) + subject
		if i == m.commitSel {
			lines = append(lines, stSel.Render("▸"+row[1:]))
			continue
		}
		lines = append(lines, " "+stAccent.Render(fitPlain(hash, 8))+stText.Render(fitPlain(ago(c.When, now), 6))+stDim.Render(fitPlain(c.Author, 14))+stText.Render(subject))
	}

	lines = append(lines, stDim.Render(" "+strings.Repeat("─", 40)), "")
	if m.commitBody == "" {
		lines = append(lines, stDim.Render(" loading the patch…"))
		return lines
	}
	for _, raw := range strings.Split(m.commitBody, "\n") {
		lines = append(lines, " "+diffLine(raw))
	}
	return lines
}

// emptyListHint explains an empty list instead of leaving it blank.
func (m Model) emptyListHint() string {
	switch {
	case m.scope == scopeGithub && !m.github:
		return "github view is off · press ctrl+g"
	case m.scope == scopeFailing && !m.github:
		return "github view is off · press ctrl+g"
	case m.scope == scopeFailing && m.loading:
		return "asking github…"
	case m.scope == scopeFailing:
		return "no failing CI runs in the list"
	case m.scope == scopeGithub && m.loading:
		return "asking github…"
	case m.scope == scopeGithub:
		return "no repository only on github"
	case m.attention:
		return "nothing needs a decision"
	case m.query != "":
		return "no repository matches " + m.query
	}
	return "no repositories found"
}

// remoteHistory lists commits read from the host, not from the disk.
func (m Model) remoteHistory(st gitx.State) []string {
	if m.remoteData.Err != "" && len(m.remoteData.Commits) == 0 {
		return []string{"", " " + stBad.Render(m.remoteData.Err)}
	}
	if len(m.remoteData.Commits) == 0 {
		return []string{"", " " + stDim.Render("asking the host…")}
	}

	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	lines := []string{" " + stDim.Render(fmt.Sprintf(
		"%d commits from %s · not cloned here", len(m.remoteData.Commits), st.FullName))}
	for _, c := range m.remoteData.Commits {
		hash := c.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}
		lines = append(lines, " "+stAccent.Render(fitPlain(hash, 8))+
			stText.Render(fitPlain(ago(c.When, now), 6))+
			stDim.Render(fitPlain(c.Author, 14))+
			stText.Render(c.Subject))
	}
	return lines
}

// remoteBranches lists the branches the host reports.
func (m Model) remoteBranches(st gitx.State) []string {
	if m.remoteData.Err != "" && len(m.remoteData.Branches) == 0 {
		return []string{"", " " + stBad.Render(m.remoteData.Err)}
	}
	if len(m.remoteData.Branches) == 0 {
		return []string{"", " " + stDim.Render("asking the host…")}
	}

	lines := []string{" " + stDim.Render(fmt.Sprintf(
		"%d branches on %s · not cloned here", len(m.remoteData.Branches), st.FullName))}
	for _, name := range m.remoteData.Branches {
		lines = append(lines, " "+stAccent.Render(" "+name))
	}
	return lines
}

// tasksLines shows the work a repository declares about itself.
func (m Model) tasksLines(avail int) []string {
	if len(m.tasks.Items) == 0 {
		return []string{"", stDim.Render("  this repository declares no tasks"), "",
			stDim.Render("  mihari reads odd/tasks/*.md: task lines and checkboxes")}
	}

	lines := []string{" " + stDim.Render(fmt.Sprintf("%d pending · %d done · %s",
		m.tasks.Pending(), m.tasks.Done(), strings.Join(m.tasks.Sources, ", ")))}

	height := max(3, avail-len(lines))
	shown, skipped := 0, 0
	for _, item := range m.tasks.Items {
		if item.Done {
			continue
		}
		if shown >= height {
			skipped++
			continue
		}
		lines = append(lines, " "+stWarn.Render("○ ")+stText.Render(truncatePlain(item.Text, 200)))
		shown++
	}
	if skipped > 0 {
		lines = append(lines, stDim.Render(fmt.Sprintf("  … %d more pending", skipped)))
	}
	if shown == 0 {
		lines = append(lines, " "+stOk.Render("✓ nothing pending"))
	}
	return lines
}

// graphLines draws the topology git reports, coloured.
func (m Model) graphLines(st gitx.State, avail int) []string {
	if st.Remote {
		return []string{"", stDim.Render("  the graph needs a clone")}
	}
	if m.graphBody == "" {
		return []string{"", stDim.Render("  drawing the graph…")}
	}
	if strings.HasPrefix(m.graphBody, "cannot") {
		return []string{"", " " + stBad.Render(m.graphBody)}
	}

	rows := strings.Split(m.graphBody, "\n")
	height := max(3, avail)
	offset := clamp(m.diffOffset, 0, max(0, len(rows)-height))
	visible := rows[offset:min(len(rows), offset+height)]

	lines := make([]string, 0, len(visible)+1)
	lines = append(lines, " "+stDim.Render(fmt.Sprintf(
		"%d rows · every branch · ctrl+d/u scroll", len(rows))))
	for _, row := range visible {
		lines = append(lines, " "+graphLine(row))
	}
	return lines
}

// graphLine paints one row: lanes, hash, decorations and subject.
func graphLine(row string) string {
	// The lane part is whatever git drew before the hash.
	cut := 0
	for cut < len(row) && strings.ContainsRune("*|\\/_ ", rune(row[cut])) {
		cut++
	}
	lane, rest := row[:cut], row[cut:]
	if strings.TrimSpace(lane) == "" {
		return stText.Render(row)
	}

	out := stAccent.Render(lane)
	if i := strings.Index(rest, " ("); i >= 0 {
		out += stText.Render(rest[:i]) + stWarn.Render(rest[i:])
	} else {
		out += stText.Render(rest)
	}
	return out
}

// pulseLines answers what the other tabs do not: when the work happens, what
// the repository is made of, and how the last month feels.
func (m Model) pulseLines(st gitx.State, inner, avail int) []string {
	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	if st.Remote {
		return []string{
			" " + stDim.Render("the clock and the pulse need a clone"),
			"",
			" " + stAccent.Render(st.FullName),
			kv("language", orDash(st.Language)),
			kv("pushed", ago(st.PushedAt, now)+" ago"),
		}
	}

	hours := st.Hours
	total := 0
	for _, n := range hours {
		total += n
	}

	var lines []string
	if total == 0 {
		lines = []string{"", " " + stDim.Render("no commits in the last year to chart")}
	} else {
		lines = append(lines, " "+stDim.Render(fmt.Sprintf(
			"commits by hour · peak %02dh · %d in the last year", peakHour(hours), total)))

		clockW := clamp(inner-8, 10, 24)
		clockH := clamp(clockW/2, 4, 10)
		pad := max(0, (inner-2-clockW)/2)
		for _, row := range radial(hours, clockW, clockH) {
			lines = append(lines, " "+strings.Repeat(" ", pad)+stAccent2.Render(row))
		}

		caption := "0h top · 6h right · 12h down · 18h left"
		captionPad := max(0, (inner-2-visibleWidth(caption))/2)
		lines = append(lines, " "+strings.Repeat(" ", captionPad)+stDim.Render(caption))
	}

	lines = append(lines, "", " "+stDim.Render("languages · by tracked file"))
	switch {
	case m.langFor != st.Path:
		lines = append(lines, " "+stDim.Render("  counting tracked files…"))
	case len(m.langs) == 0:
		lines = append(lines, " "+stDim.Render("  no tracked files"))
	default:
		top := m.langs[0].Files
		barW := clamp(inner-32, 6, 28)
		for i, lang := range m.langs {
			if i == 5 {
				break
			}
			style := langStyle(i)
			filled := int(float64(lang.Files)/float64(max(1, top))*float64(barW) + 0.5)
			lines = append(lines, " "+style.Render(fitPlain(lang.Name, 14))+
				stDim.Render(fitPlain(fmt.Sprintf("%d files", lang.Files), 10))+
				style.Render(strings.Repeat("█", filled)))
		}
	}

	pulse := lastDays(st.Daily, now, 30)
	recent := 0
	for _, n := range pulse {
		recent += n
	}
	lines = append(lines, "", " "+stDim.Render(fmt.Sprintf("pulse · %d commits in the last 30 days", recent)))
	lines = append(lines, " "+stAccent.Render(sparkTail(pulse, max(8, inner-6))))
	return lines
}

// peakHour is the busiest hour of the day.
func peakHour(hours []int) int {
	best := 0
	for hour, count := range hours {
		if count > hours[best] {
			best = hour
		}
	}
	return best
}

// langStyle paints the language rows in a stable order of the palette.
func langStyle(i int) lipgloss.Style {
	switch i {
	case 0:
		return stAccent
	case 1:
		return stAccent2
	case 2:
		return stOk
	case 3:
		return stWarn
	case 4:
		return stBad
	}
	return stDim
}

// timelineLines merges the recent commits of every repository on one axis.
// It is the one view no single-repo client can offer.
func (m Model) timelineLines(avail int) []string {
	type entry struct {
		commit gitx.Commit
		repo   string
	}

	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	var all []entry
	recent := 0
	for _, st := range m.states {
		for _, commit := range st.Recent {
			if m.query != "" && fuzzyMatch(m.query, commit.Subject) == 0 &&
				fuzzyMatch(m.query, st.Name) == 0 {
				continue
			}
			all = append(all, entry{commit, st.Name})
			if now.Sub(commit.When) <= 30*24*time.Hour {
				recent++
			}
		}
	}
	if len(all) == 0 {
		return []string{"", stDim.Render("  no commits yet")}
	}

	sort.SliceStable(all, func(i, j int) bool {
		return all[i].commit.When.After(all[j].commit.When)
	})

	header := fmt.Sprintf("%d commits in the last 30 days · %d repositories", recent, len(m.states))
	if m.query != "" {
		header = fmt.Sprintf("%d commits match %q", len(all), m.query)
	}
	lines := []string{" " + stDim.Render(header)}

	height := max(3, avail-len(lines))
	offset := clamp(m.diffOffset, 0, max(0, len(all)-height))

	for _, item := range all[offset:min(len(all), offset+height)] {
		hash := item.commit.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}
		lines = append(lines, " "+
			stDim.Render(fitPlain(ago(item.commit.When, now), 5))+
			stAccent.Render(fitPlain(item.repo, 13))+
			stDim.Render(hash+" ")+
			stText.Render(item.commit.Subject))
	}
	if len(all) > offset+height {
		lines = append(lines, stDim.Render(fmt.Sprintf("  … %d more · ctrl+d", len(all)-offset-height)))
	}
	return lines
}

func (m Model) branchesLines(st gitx.State) []string {
	if st.Remote {
		return m.remoteBranches(st)
	}
	if len(st.Branches) == 0 {
		return []string{"", stDim.Render("  no local branches yet")}
	}

	now := m.fetchedAt
	if now.IsZero() {
		now = time.Now()
	}

	lines := []string{stDim.Render(" " + fitPlain("", 2) + fitPlain("branch", 26) + fitPlain("upstream", 18) + fitPlain("when", 6) + "subject")}
	for i, b := range st.Branches {
		mark := " "
		style := stText
		if b.Current {
			mark = "*"
			style = stAccent
		}
		if i == m.branchSel && !st.Remote {
			lines = append(lines, stSel.Render(fitPlain("▸"+fitPlain(b.Name, 26)+fitPlain(orDash(b.Upstream), 18)+fitPlain(ago(b.When, now), 6)+b.Subject, 72)))
			continue
		}
		lines = append(lines, " "+stAccent.Render(mark)+style.Render(fitPlain(b.Name, 26))+stDim.Render(fitPlain(orDash(b.Upstream), 18)+fitPlain(ago(b.When, now), 6))+stDim.Render(b.Subject))
	}

	if len(st.Unmerged) > 0 {
		lines = append(lines, "", " "+stWarn.Render(fmt.Sprintf(
			"never merged into %s · %d", orDash(st.Base), len(st.Unmerged))))
		for _, b := range st.Unmerged {
			lines = append(lines, " "+stWarn.Render("○ ")+stText.Render(fitPlain(b.Name, 26))+
				stDim.Render(fitPlain(ago(b.When, now), 6)+truncatePlain(b.Subject, 60)))
		}
	}

	if m.github && m.hubLoading {
		lines = append(lines, "", " "+stAccent.Render("asking the host…"))
	}

	if m.github && !hubAvailable() {
		lines = append(lines, "", " "+stWarn.Render("github is on but gh is not installed"))
	}

	if m.github && (len(m.hubInfo.Only) > 0 || len(m.hubInfo.PRs) > 0 || m.hubInfo.Err != "") {
		header := fmt.Sprintf("on github · %s", orDash(m.hubInfo.Owner+"/"+m.hubInfo.Repo))
		lines = append(lines, "", " "+stAccent.Render(header))

		if m.hubInfo.Err != "" {
			lines = append(lines, " "+stBad.Render(m.hubInfo.Err))
		}
		if len(m.hubInfo.Only) > 0 {
			lines = append(lines, " "+stWarn.Render(fmt.Sprintf(
				"branches only on the remote · %d", len(m.hubInfo.Only))))
			for _, branch := range m.hubInfo.Only {
				lines = append(lines, " "+stWarn.Render("↑ ")+stText.Render(branch.Name))
			}
		}
		if len(m.hubInfo.PRs) > 0 {
			lines = append(lines, " "+stAccent.Render(fmt.Sprintf(
				"open pull requests · %d", len(m.hubInfo.PRs))))
			for _, pr := range m.hubInfo.PRs {
				mark := " "
				if pr.Draft {
					mark = stDim.Render("draft ")
				}
				lines = append(lines, " "+stAccent.Render(fmt.Sprintf("#%-5d", pr.Number))+
					stText.Render(truncatePlain(pr.Title, 44))+stDim.Render("  "+pr.Head)+mark)
			}
		}
	}

	if m.branchBody != "" {
		lines = append(lines, "", " "+stDim.Render(fmt.Sprintf("what %s carries that %s does not",
			m.branchFor, orDash(st.Base))))
		for _, raw := range strings.Split(m.branchBody, "\n") {
			lines = append(lines, " "+diffLine(raw))
		}
	}

	if len(st.Stashes) > 0 {
		lines = append(lines, "", " "+stBad.Render(fmt.Sprintf("stashes · %d", len(st.Stashes))))
		for _, item := range st.Stashes {
			lines = append(lines, " "+stBad.Render("▸ ")+stAccent.Render(fitPlain(item.Ref, 10))+
				stDim.Render(fitPlain(item.When, 12)+truncatePlain(item.Subject, 60)))
		}
	}
	return lines
}

func (m Model) changesLines(st gitx.State, inner, avail int) []string {
	if len(st.Files) == 0 {
		return []string{"", stOk.Render("  clean working tree")}
	}

	lines := []string{" " + stDim.Render(fmt.Sprintf("%d changed files", len(st.Files)))}

	const maxRows = 8
	shown := min(len(st.Files), maxRows)
	pathW := max(16, inner-14)

	for i := 0; i < shown; i++ {
		f := st.Files[i]
		counts := ""
		if f.Add > 0 || f.Del > 0 {
			counts = fmt.Sprintf("+%d −%d", f.Add, f.Del)
		} else if f.Untracked {
			counts = "new"
		}

		line := " " + stDim.Render(string(f.Kind)) + " " +
			stText.Render(fitPlain(f.Path, pathW)) + " " + stDim.Render(counts)
		if i == m.fileSel {
			plain := " " + string(f.Kind) + " " + fitPlain(f.Path, pathW) + " " + counts
			line = stSel.Render(fitPlain(plain, inner))
		}
		lines = append(lines, line)
	}
	if len(st.Files) > shown {
		lines = append(lines, stDim.Render(fmt.Sprintf("  +%d more", len(st.Files)-shown)))
	}

	lines = append(lines, stDim.Render(" "+strings.Repeat("─", max(4, inner-2))))

	if m.diffFor == "" {
		lines = append(lines, stDim.Render(" diff …"))
		return lines
	}

	lines = append(lines, " "+stDim.Render("diff · "+m.diffFor))

	var rows []string
	if m.diffSide == 1 || (m.diffSide == 0 && inner >= 100) {
		rows = sideBySide(m.diffBody, max(30, inner-2))
	}
	if len(rows) == 0 {
		for _, raw := range strings.Split(m.diffBody, "\n") {
			rows = append(rows, diffLine(raw))
		}
	}

	height := max(3, avail-len(lines))
	offset := clamp(m.diffOffset, 0, max(0, len(rows)-height))

	for _, row := range rows[offset:min(len(rows), offset+height)] {
		lines = append(lines, " "+row)
	}
	if len(rows) > offset+height {
		lines = append(lines, stDim.Render(fmt.Sprintf("  … %d more lines · ctrl+d", len(rows)-(offset+height))))
	}
	return lines
}

func diffLine(line string) string {
	switch {
	case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"),
		strings.HasPrefix(line, "diff --git"), strings.HasPrefix(line, "index "):
		return stDim.Render(line)
	case strings.HasPrefix(line, "@@"):
		return stAccent.Render(line)
	case strings.HasPrefix(line, "+"):
		return stOk.Render(line)
	case strings.HasPrefix(line, "-"):
		return stBad.Render(line)
	}
	return stText.Render(line)
}

func (m Model) footer() string {
	keys := "↑↓ repo · enter pane · J/K file or commit · 1-9 tabs · ctrl+s scope · ctrl+g github · / filter · ! attention · d lazygit · S sort · t theme · q quit"
	if m.focus == focusDetail && !m.help {
		keys = "↑↓ scroll the pane · ctrl+d/u a page · g/G ends · J/K file or commit · esc back to the list · q quit"
	}
	switch m.mode {
	case modeFilter:
		keys = "/ " + m.query + "▏  enter keeps · esc clears"
	case modePalette:
		keys = "↑↓ move · enter runs · esc closes"
	case modeThemes:
		keys = "↑↓ preview · enter keeps and saves · esc restores"
	case modeSearch:
		keys = "type to search · ↑↓ move · enter opens · esc closes"
	}
	line := stDim.Render(" " + keys)

	if m.loading {
		line += stAccent.Render("   scanning…")
	}
	if len(m.warnings) > 0 {
		line += stWarn.Render("   " + m.warnings[0])
	}
	if len(m.states) > 0 && m.states[m.sel].Err != "" {
		line += stBad.Render("   " + m.states[m.sel].Err)
	}
	return clipStyled(line, m.w)
}

func frame(title string, lines []string, w, h int, focused bool) string {
	w = max(w, 10)
	h = max(h, 5)
	innerW, innerH := w-2, h-2

	head := truncatePlain(title, max(1, innerW-4))
	rule := max(0, innerW-3-len([]rune(head)))
	top := currentBorder.tl + currentBorder.h + " " + head + " " +
		strings.Repeat(currentBorder.h, rule) + currentBorder.tr

	var b strings.Builder
	if focused {
		b.WriteString(gradient(top, gradFrom, gradTo))
	} else {
		b.WriteString(stDim.Render(top))
	}
	b.WriteString("\n")

	for i := 0; i < innerH; i++ {
		content := ""
		if i < len(lines) {
			content = lines[i]
		}
		b.WriteString(stDim.Render(currentBorder.v))
		b.WriteString(clipStyled(content, innerW))
		b.WriteString(stDim.Render(currentBorder.v))
		if i < innerH-1 {
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(stDim.Render(currentBorder.bl + strings.Repeat(currentBorder.h, innerW) + currentBorder.br))
	return b.String()
}

func kv(key, value string) string {
	return " " + stDim.Render(fitPlain(key, 12)) + stText.Render(value)
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func ago(t, now time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 60*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	default:
		return fmt.Sprintf("%dw", int(d.Hours()/24/7))
	}
}

func fitPlain(s string, w int) string {
	s = truncatePlain(s, w)
	if n := w - len([]rune(s)); n > 0 {
		s += strings.Repeat(" ", n)
	}
	return s
}

func truncatePlain(s string, w int) string {
	if w <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	return string(r[:w-1]) + "…"
}

// clipStyled pads or truncates s to exactly w visible columns, copying ANSI
// escapes without counting them. A truncated line keeps its colours reset.
func clipStyled(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if total := visibleWidth(s); total <= w {
		return s + strings.Repeat(" ", w-total)
	}

	var b strings.Builder
	visible, i := 0, 0
	for i < len(s) && visible < w-1 {
		if s[i] == 0x1b {
			end := ansiEnd(s, i)
			b.WriteString(s[i:end])
			i = end
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		b.WriteString(s[i : i+size])
		visible++
		i += size
	}
	b.WriteString("…\x1b[0m")
	if gap := w - visible - 1; gap > 0 {
		b.WriteString(strings.Repeat(" ", gap))
	}
	return b.String()
}

func visibleWidth(s string) int {
	width, i := 0, 0
	for i < len(s) {
		if s[i] == 0x1b {
			i = ansiEnd(s, i)
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		width++
		i += size
	}
	return width
}

func ansiEnd(s string, i int) int {
	j := i + 1
	if j < len(s) && s[j] == '[' {
		j++
		for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
			j++
		}
		if j < len(s) {
			return j + 1
		}
		return j
	}
	if j < len(s) {
		return j + 1
	}
	return j
}

// helpLines is the key map panel.
var helpLines = []string{
	"",
	"  navigation",
	"    ↑ ↓ / j k         previous / next repository",
	"    enter / l         read the pane: arrows scroll it",
	"    esc / h           back to the list",
	"    1 … 9             summary · changes · history · branches ·",
	"                      readme · tasks · graph · timeline · pulse",
	"    tab / shift+tab   cycle tabs",
	"",
	"  pane",
	"    ↑ ↓ / j k         scroll the pane one line",
	"    ctrl+d / ctrl+u   scroll half a screen",
	"    g G               top / bottom",
	"    J K               previous / next file, commit or branch",
	"",
	"  panel",
	"    / filter · ctrl+f find everything · ctrl+k commands",
	"    r rescan · t palette picker · ? help · q quit",
	"",
	"  read-only by design: nothing here stages, commits, pushes or resets.",
	"  for the surgery, open lazygit or plain git.",
}

func (m Model) helpPane(w, h int) string {
	lines := make([]string, 0, len(helpLines))
	for _, line := range helpLines {
		lines = append(lines, stText.Render(line))
	}
	return frame("keys", lines, w, h, true)
}

// gradient paints text with a two-colour horizontal gradient.
func gradient(text, from, to string) string {
	return gradientPhase(text, from, to, 0)
}

// phase is how far the header gradient has drifted. Zero when motion is off,
// so every still frame is byte-identical to the static one.
func (m Model) phase() float64 {
	if !m.motion {
		return 0
	}
	return float64(m.frame) * 0.02
}

// wordmark is the title, drifting slowly when motion is on.
func (m Model) wordmark() string {
	return gradientPhase("mihari", gradFrom, gradTo, m.phase())
}

// scanBadge tints the spinner with the palette while it scans.
func (m Model) scanBadge() string {
	glyph := m.spinner.View()
	if !m.motion {
		return stAccent.Render(glyph + " scanning…")
	}

	t := math.Mod(m.phase()*0.7, 2)
	if t > 1 {
		t = 2 - t
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(mixHex(gradFrom, gradTo, t)))
	return style.Render(glyph) + stAccent.Render(" scanning…")
}

// gradientPhase paints text from one colour to the other. A non-zero phase
// walks the blend around a triangle wave, so the drift wraps without a jump.
func gradientPhase(text, from, to string, phase float64) string {
	fr, fg, fb := hexRGB(from)
	tr, tg, tb := hexRGB(to)

	runes := []rune(text)
	var b strings.Builder
	for i, r := range runes {
		t := 0.0
		if len(runes) > 1 {
			t = float64(i) / float64(len(runes)-1)
		}
		if phase != 0 {
			t = math.Mod(t+phase, 2)
			if t > 1 {
				t = 2 - t
			}
		}
		colour := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x",
			mixChannel(fr, tr, t), mixChannel(fg, tg, t), mixChannel(fb, tb, t)))
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(colour).Render(string(r)))
	}
	return b.String()
}

// mixHex blends two colours; the reverse of blending each channel.
func mixHex(a, b string, t float64) string {
	ar, ag, ab := hexRGB(a)
	br, bg, bb := hexRGB(b)
	return fmt.Sprintf("#%02x%02x%02x",
		mixChannel(ar, br, t), mixChannel(ag, bg, t), mixChannel(ab, bb, t))
}

// darkenHex mixes a colour towards black, used for the shadow under overlays.
func darkenHex(hex string, amount float64) string {
	r, g, b := hexRGB(hex)
	f := 1 - amount
	if f < 0 {
		f = 0
	}
	return fmt.Sprintf("#%02x%02x%02x",
		int(float64(r)*f), int(float64(g)*f), int(float64(b)*f))
}

// shadowLines gives an overlay a one-cell drop shadow: a column to the right,
// a row below, and the bottom-left corner left open so the light reads as
// coming from above.
func shadowLines(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}

	width := visibleWidth(lines[0])
	cell := lipgloss.NewStyle().Background(colShadow).Render(" ")

	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[0])
	for _, line := range lines[1:] {
		out = append(out, line+cell)
	}
	bottom := " " + lipgloss.NewStyle().Background(colShadow).Render(strings.Repeat(" ", width))
	return append(out, bottom)
}

func hexRGB(s string) (int, int, int) {
	s = strings.TrimPrefix(s, "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0xff, 0xff, 0xff
	}
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff
}

func mixChannel(a, b int, t float64) int {
	return int(float64(a) + (float64(b)-float64(a))*t + 0.5)
}

// sparkStyled paints each bucket by its absolute intensity.
func sparkStyled(counts []int, width int) string {
	tail := counts
	if len(tail) > width {
		tail = tail[len(tail)-width:]
	}

	var b strings.Builder
	for _, c := range tail {
		level := sparkLevel(c)
		b.WriteString(sparkStyle(level).Render(string(blockRunes[level])))
	}
	return b.String()
}

func sparkStyle(level int) lipgloss.Style {
	switch {
	case level <= 1:
		return lipgloss.NewStyle().Foreground(colDim)
	case level <= 3:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#3d6f8f"))
	case level <= 5:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#2ea3a8"))
	case level <= 7:
		return lipgloss.NewStyle().Foreground(colOk)
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#8ee06a")).Bold(true)
	}
}

// hubAvailable reports whether gh is on this machine.
func hubAvailable() bool { return hub.Enabled() }
