// Package config holds the discovered roots, the names to skip and the look.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SyberFoxx/mihari/internal/theme"
)

// Config is the on-disk configuration.
type Config struct {
	Roots  []string      `json:"roots"`
	Ignore []string      `json:"ignore"`
	Theme  string        `json:"theme"`
	Icons  string        `json:"icons"`
	GitHub bool          `json:"github"`
	Motion bool          `json:"motion"`
	Themes []theme.Theme `json:"themes,omitempty"`
	Style  Style         `json:"style"`
}

// Style carries the parts of the look that are not colours.
type Style struct {
	Border string `json:"border"` // auto, rounded, heavy, double or ascii
	Glyphs string `json:"glyphs"` // unicode or ascii
}

// DefaultStyle lets the palette choose the frame and keeps unicode glyphs.
func DefaultStyle() Style { return Style{Border: "auto", Glyphs: "unicode"} }

// Defaults is what a fresh install uses: the home directory, skipping the
// directories that hold caches and vendored sources.
func Defaults() Config {
	home, _ := os.UserHomeDir()
	return Config{
		Roots: []string{home},
		Ignore: []string{
			"node_modules", ".cache", ".local", ".npm", ".cargo", ".rustup",
			"snap", ".venv", "venv", "target", "dist", ".Trash", ".stversions",
			".git", "vendor", ".gradle", ".m2",
		},
		Theme: "starlight",
		Icons: "auto",
		Style: DefaultStyle(),
	}
}

// Path is ~/.config/repos/config.json.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mihari", "config.json"), nil
}

// Load reads the config, writing the defaults out when the file is missing.
func Load() (Config, string, error) {
	path, err := Path()
	if err != nil {
		return Defaults(), "", err
	}

	data, readErr := os.ReadFile(path)
	if readErr != nil {
		if !os.IsNotExist(readErr) {
			return Defaults(), path, readErr
		}
		def := Defaults()
		_ = Save(def)
		return def, path, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Defaults(), path, err
	}
	def := Defaults()
	filled := false
	if len(cfg.Roots) == 0 {
		cfg.Roots = def.Roots
		filled = true
	}
	if len(cfg.Ignore) == 0 {
		cfg.Ignore = def.Ignore
		filled = true
	}
	if cfg.Theme == "" {
		cfg.Theme = def.Theme
		filled = true
	}
	if cfg.Icons == "" {
		cfg.Icons = def.Icons
		filled = true
	}
	if cfg.Style.Border == "" {
		cfg.Style.Border = def.Style.Border
		filled = true
	}
	if cfg.Style.Glyphs == "" {
		cfg.Style.Glyphs = def.Style.Glyphs
		filled = true
	}
	if filled {
		_ = Save(cfg)
	}
	return cfg, path, nil
}

// Save writes the config back, keeping the file readable.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}

// Problems lists the settings that would silently fall back if used as-is.
func (c Config) Problems() []string {
	var out []string
	if !theme.Exists(c.Theme) {
		out = append(out, fmt.Sprintf("theme %q is not registered; using %q", c.Theme, theme.Names()[0]))
	}
	switch strings.ToLower(strings.TrimSpace(c.Icons)) {
	case "", "auto", "on", "off", "true", "false", "yes", "no":
	default:
		out = append(out, fmt.Sprintf("icons %q is not on/off/auto; using auto", c.Icons))
	}
	switch strings.ToLower(c.Style.Border) {
	case "", "auto", "rounded", "heavy", "double", "ascii":
	default:
		out = append(out, fmt.Sprintf("style.border %q is not auto/rounded/heavy/double/ascii; using auto", c.Style.Border))
	}
	switch strings.ToLower(c.Style.Glyphs) {
	case "unicode", "ascii":
	default:
		out = append(out, fmt.Sprintf("style.glyphs %q is not unicode/ascii; using unicode", c.Style.Glyphs))
	}
	for _, root := range c.Roots {
		if info, err := os.Stat(expandHome(root)); err != nil {
			out = append(out, fmt.Sprintf("root %q: %v", root, err))
		} else if !info.IsDir() {
			out = append(out, fmt.Sprintf("root %q is not a directory", root))
		}
	}
	return out
}

func expandHome(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/"))
}

// ThemesDir is where extra palette files are read from.
func ThemesDir() (string, error) {
	path, err := Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "themes"), nil
}

// LoadThemes reads every *.json palette in dir. A broken file is reported and
// skipped: one bad palette must not take the panel down.
func LoadThemes(dir string) ([]theme.Theme, []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}

	var (
		themes []theme.Theme
		issues []string
	)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			issues = append(issues, fmt.Sprintf("themes/%s: %v", entry.Name(), err))
			continue
		}
		var palette theme.Theme
		if err := json.Unmarshal(data, &palette); err != nil {
			issues = append(issues, fmt.Sprintf("themes/%s: %v", entry.Name(), err))
			continue
		}
		if palette.Name == "" {
			palette.Name = strings.TrimSuffix(entry.Name(), ".json")
		}
		themes = append(themes, palette)
	}
	return themes, issues
}
