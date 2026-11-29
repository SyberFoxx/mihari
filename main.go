// Command repos is a read-only panel over every git repository on this
// machine: one screen, every repo, every branch, every pending change.
// It never stages, commits, pushes or resets anything.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/SyberFoxx/repos/internal/config"
	"github.com/SyberFoxx/repos/internal/gitx"
	"github.com/SyberFoxx/repos/internal/scan"
	"github.com/SyberFoxx/repos/internal/ui"
)

const version = "0.1.0"

func main() {
	rootsFlag := flag.String("roots", "", "comma separated directories to scan, overriding the config")
	ignoreFlag := flag.String("ignore", "", "comma separated directory names to skip")
	once := flag.Bool("once", false, "print a plain snapshot and exit")
	asJSON := flag.Bool("json", false, "print the snapshot as JSON and exit")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("repos", version)
		return
	}

	cfg, cfgPath, cfgErr := config.Load()
	if cfgErr != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", cfgErr)
	}
	if *rootsFlag != "" {
		cfg.Roots = splitList(*rootsFlag)
	}
	if *ignoreFlag != "" {
		cfg.Ignore = splitList(*ignoreFlag)
	}

	if *once || *asJSON {
		now := time.Now()
		states, warnings := scan.All(cfg.Roots, cfg.Ignore, now)
		for _, warning := range warnings {
			fmt.Fprintln(os.Stderr, "warning:", warning)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(states); err != nil {
				fmt.Fprintf(os.Stderr, "json: %v\n", err)
				os.Exit(1)
			}
			return
		}
		printTable(states, now)
		return
	}

	ui.SetTheme(cfg.Theme)
	ui.SetIcons(iconsEnabled(cfg.Icons))

	model := ui.New(cfg.Roots, cfg.Ignore, cfgPath, func(name string) {
		cfg.Theme = name
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "config: %v\n", err)
		}
	})
	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "repos: %v\n", err)
		os.Exit(1)
	}
}

func printTable(states []gitx.State, now time.Time) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "REPO\tBRANCH\tSYNC\tCHANGED\tIDLE\tLAST COMMIT")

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

		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", st.Name, branch, sync, changed, idle, last)
	}
	_ = tw.Flush()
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
