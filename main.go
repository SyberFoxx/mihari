// Command mihari is a read-only panel over every git repository on this
// machine: one screen, every branch, every pending change. It never stages,
// commits, pushes or resets anything.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"text/tabwriter"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	wishtea "github.com/charmbracelet/wish/bubbletea"

	"github.com/SyberFoxx/mihari/internal/cache"
	"github.com/SyberFoxx/mihari/internal/config"
	"github.com/SyberFoxx/mihari/internal/gitx"
	"github.com/SyberFoxx/mihari/internal/scan"
	"github.com/SyberFoxx/mihari/internal/theme"
	"github.com/SyberFoxx/mihari/internal/ui"
)

// These three are set at build time, never by hand.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	flag.Usage = usage

	rootsFlag := flag.String("roots", "", "comma separated directories to scan, overriding the config")
	ignoreFlag := flag.String("ignore", "", "comma separated directory names to skip")
	once := flag.Bool("once", false, "print a plain snapshot and exit")
	asJSON := flag.Bool("json", false, "print the snapshot as JSON and exit")
	showVersion := flag.Bool("version", false, "print the version and the build it came from")
	serve := flag.String("serve", "", "serve the panel over SSH, for example 127.0.0.1:23234")
	logPath := flag.String("log", "", "write diagnostics to this file instead of discarding them")
	completions := flag.String("completions", "", "print a completion script: bash, zsh or fish")
	github := flag.Bool("github", false, "ask gh for the last CI run of every repository")
	snapshot := flag.Bool("snapshot", false, "print one frame as text and exit, for docs and screenshots")
	size := flag.String("size", "118x34", "frame size for --snapshot, as WIDTHxHEIGHT")
	dumpTheme := flag.Bool("dump-theme", false, "print the active palette as JSON, ready to extend")
	noCache := flag.Bool("no-cache", false, "ignore the history cache and read everything again")
	full := flag.Bool("full", false, "with --json, also export branches, stashes and per-file counts")
	fetch := flag.Bool("fetch", false, "run git fetch before reading, so ahead/behind is the real remote state")
	flag.Parse()

	if *completions != "" {
		if err := printCompletions(*completions, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "mihari:", err)
			os.Exit(2)
		}
		return
	}

	if *showVersion {
		printVersion(os.Stdout)
		return
	}

	if *logPath != "" {
		if err := openLog(*logPath); err != nil {
			fmt.Fprintln(os.Stderr, "mihari: log:", err)
		}
	}

	cfg, cfgPath, cfgErr := config.Load()
	if cfgErr != nil {
		fmt.Fprintf(os.Stderr, "mihari: config: %v\n", cfgErr)
	}

	// The palette registry can be rebuilt at any time: the picker calls this
	// to pick up a theme file saved while the panel is running.
	loadThemes := func(report bool) {
		theme.Reset()
		for _, palette := range cfg.Themes {
			theme.Register(palette)
		}
		dir, err := config.ThemesDir()
		if err != nil {
			return
		}
		extra, issues := config.LoadThemes(dir)
		for _, palette := range extra {
			theme.Register(palette)
		}
		if report {
			for _, issue := range issues {
				fmt.Fprintln(os.Stderr, "mihari: config:", issue)
			}
		}
	}
	loadThemes(true)
	if *dumpTheme {
		palette := theme.ByName(cfg.Theme)
		palette.Name = "mine"
		palette.Extends = cfg.Theme
		out, err := json.MarshalIndent(palette, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "mihari: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(out))
		return
	}
	for _, problem := range cfg.Problems() {
		fmt.Fprintln(os.Stderr, "mihari: config:", problem)
	}
	if *rootsFlag != "" {
		cfg.Roots = splitList(*rootsFlag)
	}
	if *ignoreFlag != "" {
		cfg.Ignore = splitList(*ignoreFlag)
	}
	if *github {
		cfg.GitHub = true
	}

	ui.SetTheme(cfg.Theme)
	ui.SetThemeSource(func() { loadThemes(false) })
	ui.SetMotion(cfg.Motion)
	ui.SetIcons(iconsEnabled(cfg.Icons))
	ui.SetBorder(cfg.Style.Border)
	ui.SetGlyphs(cfg.Style.Glyphs)

	history := cache.Load()
	if *noCache {
		history = cache.New()
	} else {
		defer func() { _ = history.Save() }()
	}
	ui.SetSeen(history.SeenOIDs(), history.MarkSeen)
	scanOpts := scan.Options{
		Roots:  cfg.Roots,
		Ignore: cfg.Ignore,
		GitHub: cfg.GitHub,
		Full:   *full,
		Fetch:  *fetch,
		Cache:  history,
	}

	if *snapshot {
		width, height := parseSize(*size)
		states, warnings := scan.All(scanOpts, time.Now())
		logWarnings(warnings)
		ui.SetTheme(cfg.Theme)
		fmt.Print(ui.Snapshot(states, cfgPath, width, height))
		fmt.Println()
		return
	}

	switch {
	case *asJSON:
		states, warnings := scan.All(scanOpts, time.Now())
		logWarnings(warnings)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(states); err != nil {
			fmt.Fprintf(os.Stderr, "mihari: json: %v\n", err)
			os.Exit(1)
		}
		return
	case *once:
		now := time.Now()
		states, warnings := scan.All(scanOpts, now)
		logWarnings(warnings)
		printTable(states, now)
		return
	}

	onTheme := func(name string) {
		cfg.Theme = name
		if err := config.Save(cfg); err != nil {
			log.Printf("saving the theme: %v", err)
		}
	}

	if *serve != "" {
		serveSSH(*serve, cfg, cfgPath, onTheme)
		return
	}

	onGithub := func(enabled bool) {
		cfg.GitHub = enabled
		if err := config.Save(cfg); err != nil {
			log.Printf("saving github mode: %v", err)
		}
	}

	// A local run may raise desktop notifications; an SSH session must not.
	ui.SetNotifications(true)

	model := ui.New(cfg.Roots, cfg.Ignore, cfgPath, cfg.GitHub, onTheme, onGithub)
	program := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "mihari: %v\n", err)
		log.Printf("running the panel: %v", err)
		os.Exit(1)
	}
}

// parseSize reads WIDTHxHEIGHT, falling back to a sensible frame.
func parseSize(spec string) (int, int) {
	parts := strings.SplitN(strings.ToLower(spec), "x", 2)
	if len(parts) != 2 {
		return 118, 34
	}
	width, height := 118, 34
	if n, err := parsePositive(parts[0]); err == nil {
		width = n
	}
	if n, err := parsePositive(parts[1]); err == nil {
		height = n
	}
	return max(56, width), max(14, height)
}

func parsePositive(s string) (int, error) {
	n := 0
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number")
		}
		n = n*10 + int(r-'0')
	}
	if n <= 0 {
		return 0, fmt.Errorf("not positive")
	}
	return n, nil
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintf(out, `mihari — every git repository on this machine, on one screen.

Read-only by design: nothing here stages, commits, pushes or resets.

Usage:
  mihari                        open the panel
  mihari --once                 print a table and exit
  mihari --json                 print the snapshot as JSON
  mihari --serve 127.0.0.1:23234   serve the panel over SSH
  mihari --snapshot --size 118x34  print one frame, for docs

Flags:
`)
	flag.PrintDefaults()
	fmt.Fprintf(out, `
Config: ~/.config/mihari/config.json (roots, ignore, theme, icons, github, themes)

Examples:
  mihari --roots ~
  mihari --roots /mnt/backup,/home/me/work --ignore node_modules,dist
  mihari --completions fish > ~/.config/fish/completions/mihari.fish
`)
}

func printVersion(out io.Writer) {
	fmt.Fprintf(out, "mihari %s (commit %s, built %s)\n", version, commit, date)
	fmt.Fprintf(out, "%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)

	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.modified" && setting.Value == "true" {
				fmt.Fprintln(out, "working tree: modified")
			}
		}
	}
}

func openLog(path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	log.SetOutput(file)
	log.SetFlags(log.LstdFlags)
	log.Printf("mihari %s (%s) starting", version, commit)
	return nil
}

func logWarnings(warnings []string) {
	for _, warning := range warnings {
		fmt.Fprintln(os.Stderr, "mihari:", warning)
		log.Printf("scan warning: %s", warning)
	}
}

// printCompletions writes a small completion script for the shell named.
func printCompletions(shell string, out io.Writer) error {
	const flags = "--roots --ignore --once --json --version --serve --log --completions --github --help"

	switch strings.ToLower(shell) {
	case "bash":
		fmt.Fprintf(out, `_mihari() {
    local cur prev
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    case "$prev" in
        --completions) COMPREPLY=( $(compgen -W "bash zsh fish" -- "$cur") ); return;;
        --roots|--ignore|--log|--serve) COMPREPLY=( $(compgen -f -- "$cur") ); return;;
    esac
    COMPREPLY=( $(compgen -W "%s" -- "$cur") )
}
complete -F _mihari mihari
`, flags)
	case "zsh":
		fmt.Fprintf(out, `#compdef mihari
_mihari() {
    _arguments \
        '--roots[directories to scan]:dirs:_files -/' \
        '--ignore[directory names to skip]:names:' \
        '--once[print a table and exit]' \
        '--json[print JSON and exit]' \
        '--version[print the version]' \
        '--serve[serve over ssh]:address:' \
        '--log[write diagnostics to a file]:file:_files' \
        '--completions[print a completion script]:shell:(bash zsh fish)' \
        '--github[ask gh for the last CI run]'
}
_mihari
`)
	case "fish":
		fmt.Fprintf(out, `complete -c mihari -l roots -d 'directories to scan' -r -F
complete -c mihari -l ignore -d 'directory names to skip' -r
complete -c mihari -l once -d 'print a table and exit'
complete -c mihari -l json -d 'print JSON and exit'
complete -c mihari -l version -d 'print the version'
complete -c mihari -l serve -d 'serve over ssh' -r
complete -c mihari -l log -d 'write diagnostics to a file' -r -F
complete -c mihari -l completions -d 'print a completion script' -r -a 'bash zsh fish'
complete -c mihari -l github -d 'ask gh for the last CI run'
`)
	default:
		return fmt.Errorf("unknown shell %q: use bash, zsh or fish", shell)
	}
	return nil
}

func printTable(states []gitx.State, now time.Time) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "REPO\tBRANCH\tSYNC\tTAG\tCHANGED\tIDLE\tLAST COMMIT")

	for _, st := range states {
		branch := st.Branch
		if st.Detached {
			branch = "(detached)"
		}
		if branch == "" {
			branch = "—"
		}

		sync := "—"
		switch {
		case st.Ahead > 0 || st.Behind > 0:
			sync = fmt.Sprintf("+%d/-%d", st.Ahead, st.Behind)
		case st.Upstream != "":
			sync = "ok"
		}

		tag := "—"
		if st.Tag != "" {
			tag = st.Tag
			if st.TagAhead > 0 {
				tag = fmt.Sprintf("%s +%d", st.Tag, st.TagAhead)
			}
		}

		changed := fmt.Sprintf("%d", st.Dirty)
		last := "no commits yet"
		if !st.Last.When.IsZero() {
			last = truncate(st.Last.Subject, 58)
		}

		idle := "—"
		if !st.Last.When.IsZero() {
			idle = shortAgo(st.Last.When, now)
		}

		if st.Err != "" {
			changed = "err"
			last = st.Err
		}

		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", st.Name, branch, sync, tag, changed, idle, last)
	}
	_ = tw.Flush()
}

// serveSSH exposes the same panel over SSH. It binds to the loopback address
// unless an explicit host is given, and it keeps the panel read-only.
func serveSSH(addr string, cfg config.Config, cfgPath string, onTheme func(string)) {
	if !strings.Contains(addr, ":") {
		addr = "127.0.0.1:" + addr
	}

	configFile, err := config.Path()
	if err != nil {
		fmt.Fprintf(os.Stderr, "mihari: config: %v\n", err)
		return
	}
	hostKey := filepath.Join(filepath.Dir(configFile), "ssh_host_ed25519")

	handler := func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		onGithub := func(enabled bool) {
			cfg.GitHub = enabled
			if err := config.Save(cfg); err != nil {
				log.Printf("saving github mode: %v", err)
			}
		}

		model := ui.New(cfg.Roots, cfg.Ignore, cfgPath, cfg.GitHub, onTheme, onGithub)
		return model, []tea.ProgramOption{tea.WithAltScreen(), tea.WithMouseCellMotion()}
	}

	server, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(hostKey),
		wish.WithMiddleware(wishtea.Middleware(handler)),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mihari: ssh: %v\n", err)
		return
	}

	fmt.Printf("mihari · serving over ssh on %s (host key %s)\n", addr, hostKey)
	log.Printf("serving ssh on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "mihari: ssh: %v\n", err)
	}
}

// iconsEnabled resolves the "icons" setting. Auto asks the fontconfig
// catalogue, because assuming a Nerd Font renders boxes on a plain terminal.
func iconsEnabled(mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "on", "true", "yes":
		return true
	case "off", "false", "no":
		return false
	}
	return hasNerdFont()
}

func hasNerdFont() bool {
	out, err := exec.Command("fc-list", ":family").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "nerd")
}

func shortAgo(t, now time.Time) string {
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

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	if w <= 1 {
		return "…"
	}
	return string(r[:w-1]) + "…"
}

func splitList(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
