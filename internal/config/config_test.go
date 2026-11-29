package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SyberFoxx/mihari/internal/theme"
)

// isolate points the config directory at a temporary tree.
func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	return dir
}

func TestLoadWritesDefaultsOnFirstRun(t *testing.T) {
	dir := isolate(t)

	cfg, path, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if path != filepath.Join(dir, "mihari", "config.json") {
		t.Errorf("path = %q", path)
	}
	if len(cfg.Roots) == 0 || cfg.Theme == "" || cfg.Icons == "" {
		t.Errorf("defaults are incomplete: %+v", cfg)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the defaults should be written to disk: %v", err)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	isolate(t)

	cfg, _, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Theme = "nord"
	cfg.Icons = "off"
	cfg.GitHub = true
	cfg.Themes = []theme.Theme{{
		Name: "mine", Accent: "#111111", Accent2: "#222222", Dim: "#333333",
		Text: "#444444", Ok: "#555555", Warn: "#666666", Bad: "#777777",
		SelBg: "#888888", SelFg: "#999999",
	}}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	back, _, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if back.Theme != "nord" || back.Icons != "off" || !back.GitHub {
		t.Errorf("round trip lost a setting: %+v", back)
	}
	if len(back.Themes) != 1 || back.Themes[0].Name != "mine" {
		t.Errorf("custom palettes did not survive: %+v", back.Themes)
	}
}

func TestProblemsPointsAtBadSettings(t *testing.T) {
	isolate(t)

	good, _, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if problems := good.Problems(); len(problems) != 0 {
		t.Errorf("a default config has no problems, got %v", problems)
	}

	bad := good
	bad.Theme = "does-not-exist"
	bad.Icons = "maybe"
	bad.Roots = []string{filepath.Join(t.TempDir(), "gone")}

	problems := strings.Join(bad.Problems(), "\n")
	for _, want := range []string{"does-not-exist", "maybe", "gone"} {
		if !strings.Contains(problems, want) {
			t.Errorf("problems should mention %q, got:\n%s", want, problems)
		}
	}
}

func TestExpandHomeHandlesTilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	for _, tc := range []struct{ in, want string }{
		{"~/work", filepath.Join(home, "work")},
		{"~", home},
		{"/abs/path", "/abs/path"},
	} {
		if got := expandHome(tc.in); got != tc.want {
			t.Errorf("expandHome(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLoadThemesReadsPartialPalettesAndSkipsBrokenOnes(t *testing.T) {
	theme.Reset()
	defer theme.Reset()

	dir := t.TempDir()
	partial := `{"name":"mine","extends":"nord","accent":"#ff0000"}`
	if err := os.WriteFile(filepath.Join(dir, "mine.json"), []byte(partial), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{ nope"), 0o644); err != nil {
		t.Fatal(err)
	}

	palettes, issues := LoadThemes(dir)
	if len(palettes) != 1 {
		t.Fatalf("got %d palettes, want 1", len(palettes))
	}
	if len(issues) != 1 {
		t.Errorf("the broken file should be reported, got %v", issues)
	}

	theme.Register(palettes[0])
	got := theme.ByName("mine")
	if got.Accent != "#ff0000" {
		t.Errorf("accent = %q, want the override", got.Accent)
	}
	if got.Text != theme.ByName("nord").Text {
		t.Errorf("text = %q, want it inherited from nord", got.Text)
	}
	if !theme.Exists("mine") {
		t.Error("the registered palette should be in the cycle")
	}
}
