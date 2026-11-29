// Package theme holds the colour palettes the panel can wear.
package theme

// Theme is a named palette of hex colours.
type Theme struct {
	Name    string `json:"name"`
	Extends string `json:"extends,omitempty"`
	Accent  string `json:"accent"`
	Accent2 string `json:"accent2"`
	Dim     string `json:"dim"`
	Text    string `json:"text"`
	Ok      string `json:"ok"`
	Warn    string `json:"warn"`
	Bad     string `json:"bad"`
	SelBg   string `json:"selbg"`
	SelFg   string `json:"selfg"`
}

// Builtin lists the palettes shipped with the binary, in cycle order.
var Builtin = []Theme{
	{
		Name: "starlight", Accent: "#4f9cf9", Accent2: "#2ec4b6",
		Dim: "#5c6773", Text: "#c9d1d9", Ok: "#4ec97a", Warn: "#e0b341", Bad: "#e5675e",
		SelBg: "#1d3a5f", SelFg: "#e6f1ff",
	},
	{
		Name: "catppuccin", Accent: "#89b4fa", Accent2: "#94e2d5",
		Dim: "#6c7086", Text: "#cdd6f4", Ok: "#a6e3a1", Warn: "#f9e2af", Bad: "#f38ba8",
		SelBg: "#313244", SelFg: "#cdd6f4",
	},
	{
		Name: "tokyonight", Accent: "#7aa2f7", Accent2: "#7dcfff",
		Dim: "#565f89", Text: "#c0caf5", Ok: "#9ece6a", Warn: "#e0af68", Bad: "#f7768e",
		SelBg: "#283457", SelFg: "#c0caf5",
	},
	{
		Name: "gruvbox", Accent: "#83a598", Accent2: "#8ec07c",
		Dim: "#7c6f64", Text: "#ebdbb2", Ok: "#b8bb26", Warn: "#fabd2f", Bad: "#fb4934",
		SelBg: "#3c3836", SelFg: "#ebdbb2",
	},
	{
		Name: "nord", Accent: "#88c0d0", Accent2: "#8fbcbb",
		Dim: "#616e88", Text: "#d8dee9", Ok: "#a3be8c", Warn: "#ebcb8b", Bad: "#bf616a",
		SelBg: "#2e3440", SelFg: "#eceff4",
	},
	{
		Name: "sakura", Accent: "#ff8ab3", Accent2: "#b392f0",
		Dim: "#7a6b78", Text: "#e8e0e4", Ok: "#8fe388", Warn: "#f5c76b", Bad: "#ff6b81",
		SelBg: "#33202b", SelFg: "#ffe9f2",
	},
	{
		Name: "tinta", Accent: "#c9d1d9", Accent2: "#8b949e",
		Dim: "#4d5560", Text: "#d5dbe2", Ok: "#9ad8a0", Warn: "#d8c07a", Bad: "#e08080",
		SelBg: "#24292f", SelFg: "#f0f3f6",
	},
}

// palettes is the registry: the built-ins plus anything the config adds.
var palettes = append([]Theme(nil), Builtin...)

// Resolve fills a partial palette from the one it extends, so a config can
// change two colours and inherit the rest.
func Resolve(t Theme) Theme {
	if t.Extends == "" {
		return t
	}
	base := ByName(t.Extends)
	out := base
	out.Name = t.Name
	out.Extends = t.Extends

	for _, field := range []struct {
		dst *string
		src string
	}{
		{&out.Accent, t.Accent}, {&out.Accent2, t.Accent2}, {&out.Dim, t.Dim},
		{&out.Text, t.Text}, {&out.Ok, t.Ok}, {&out.Warn, t.Warn},
		{&out.Bad, t.Bad}, {&out.SelBg, t.SelBg}, {&out.SelFg, t.SelFg},
	} {
		if field.src != "" {
			*field.dst = field.src
		}
	}
	return out
}

// Register adds or replaces a palette by name, so a config file can bring its
// own without touching the binary.
func Register(t Theme) {
	t = Resolve(t)
	for i, p := range palettes {
		if p.Name == t.Name {
			palettes[i] = t
			return
		}
	}
	palettes = append(palettes, t)
}

// All returns every registered palette in cycle order.
func All() []Theme { return palettes }

// Reset restores the built-in registry. Tests use it.
func Reset() { palettes = append([]Theme(nil), Builtin...) }

// Names returns the palette names in cycle order.
func Names() []string {
	out := make([]string, len(palettes))
	for i, t := range palettes {
		out[i] = t.Name
	}
	return out
}

// ByName returns the named palette, falling back to the first one.
func ByName(name string) Theme {
	for _, t := range palettes {
		if t.Name == name {
			return t
		}
	}
	return palettes[0]
}

// Exists reports whether a palette name is registered.
func Exists(name string) bool {
	for _, t := range palettes {
		if t.Name == name {
			return true
		}
	}
	return false
}

// Next returns the palette after name, wrapping around.
func Next(name string) Theme {
	for i, t := range palettes {
		if t.Name == name {
			return palettes[(i+1)%len(palettes)]
		}
	}
	return palettes[0]
}
