// Package config holds the discovered roots and the names to skip.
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
}

// Defaults is what a fresh install scans: the home directory, skipping the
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
	}
}

// Path is ~/.config/repos/config.json.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "repos", "config.json"), nil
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
		if mkErr := os.MkdirAll(filepath.Dir(path), 0o755); mkErr == nil {
			if out, mErr := json.MarshalIndent(def, "", "  "); mErr == nil {
				_ = os.WriteFile(path, append(out, '\n'), 0o644)
			}
		}
		return def, path, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Defaults(), path, err
	}
	if len(cfg.Roots) == 0 {
		cfg.Roots = Defaults().Roots
	}
	if len(cfg.Ignore) == 0 {
		cfg.Ignore = Defaults().Ignore
	}
	return cfg, path, nil
}
