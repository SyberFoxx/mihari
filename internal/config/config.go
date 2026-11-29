// Package config holds the discovered roots, the names to skip and the look.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is the on-disk configuration.
type Config struct {
	Roots  []string `json:"roots"`
	Ignore []string `json:"ignore"`
	Theme  string   `json:"theme"`
	Icons  string   `json:"icons"`
}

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
