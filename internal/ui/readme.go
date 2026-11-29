package ui

import (
	"strings"

	"github.com/charmbracelet/glamour"
)

// renderReadme turns markdown into styled terminal output. The style is fixed
// instead of auto-detected so the result does not depend on the terminal.
func renderReadme(markdown string, width int) string {
	if strings.TrimSpace(markdown) == "" {
		return ""
	}
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(max(20, width)),
	)
	if err != nil {
		return markdown
	}
	out, err := renderer.Render(markdown)
	if err != nil {
		return markdown
	}
	return strings.TrimRight(out, "\n")
}

// readmeLines pages the rendered markdown to the available height.
func readmeLines(text string, height, offset int) []string {
	if strings.TrimSpace(text) == "" {
		return []string{"", stDim.Render("  no README in this repository")}
	}

	all := strings.Split(text, "\n")
	height = max(1, height)
	offset = clamp(offset, 0, max(0, len(all)-height))

	out := make([]string, 0, height)
	for _, line := range all[offset:min(len(all), offset+height)] {
		if strings.TrimSpace(line) == "" {
			out = append(out, "")
			continue
		}
		out = append(out, " "+line)
	}
	if len(all) > offset+height {
		out = append(out[:len(out)-1], stDim.Render(" … ctrl+d for more"))
	}
	return out
}
