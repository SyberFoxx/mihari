package ui

import (
	"hash/fnv"

	"github.com/charmbracelet/lipgloss"

	"github.com/SyberFoxx/mihari/internal/theme"
)

// repoAccentHex is the hue a repository wears. It is a rotation of the
// palette accent, driven by the name, so the same repository always looks the
// same — across frames, across runs and across themes — without leaving the
// range the palette was designed for.
func repoAccentHex(name string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return theme.Rotate(Current.Accent, float64(h.Sum32()%360))
}

// repoAccent is that hue as a text style.
func repoAccent(name string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(repoAccentHex(name)))
}
