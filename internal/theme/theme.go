// Package theme holds the colour palettes the panel can wear.
package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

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
	Border  string `json:"border,omitempty"` // rounded, heavy, double or ascii
}

// Builtin lists the palettes shipped with the binary, in cycle order.
var Builtin = []Theme{
	{
		Name: "starlight", Accent: "#4f9cf9", Accent2: "#2ec4b6",
		Dim: "#5c6773", Text: "#c9d1d9", Ok: "#4ec97a", Warn: "#e0b341", Bad: "#e5675e",
		SelBg: "#1d3a5f", SelFg: "#e6f1ff", Border: "rounded",
	},
	{
		Name: "catppuccin", Accent: "#89b4fa", Accent2: "#94e2d5",
		Dim: "#6c7086", Text: "#cdd6f4", Ok: "#a6e3a1", Warn: "#f9e2af", Bad: "#f38ba8",
		SelBg: "#313244", SelFg: "#cdd6f4", Border: "rounded",
	},
	{
		Name: "tokyonight", Accent: "#7aa2f7", Accent2: "#7dcfff",
		Dim: "#565f89", Text: "#c0caf5", Ok: "#9ece6a", Warn: "#e0af68", Bad: "#f7768e",
		SelBg: "#283457", SelFg: "#c0caf5", Border: "heavy",
	},
	{
		Name: "gruvbox", Accent: "#83a598", Accent2: "#8ec07c",
		Dim: "#7c6f64", Text: "#ebdbb2", Ok: "#b8bb26", Warn: "#fabd2f", Bad: "#fb4934",
		SelBg: "#3c3836", SelFg: "#ebdbb2", Border: "heavy",
	},
	{
		Name: "nord", Accent: "#88c0d0", Accent2: "#8fbcbb",
		Dim: "#616e88", Text: "#d8dee9", Ok: "#a3be8c", Warn: "#ebcb8b", Bad: "#bf616a",
		SelBg: "#2e3440", SelFg: "#eceff4", Border: "rounded",
	},
	{
		Name: "sakura", Accent: "#ff8ab3", Accent2: "#b392f0",
		Dim: "#7a6b78", Text: "#e8e0e4", Ok: "#8fe388", Warn: "#f5c76b", Bad: "#ff6b81",
		SelBg: "#33202b", SelFg: "#ffe9f2", Border: "double",
	},
	{
		Name: "tinta", Accent: "#c9d1d9", Accent2: "#8b949e",
		Dim: "#4d5560", Text: "#d5dbe2", Ok: "#9ad8a0", Warn: "#d8c07a", Bad: "#e08080",
		SelBg: "#24292f", SelFg: "#f0f3f6", Border: "ascii",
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
		{&out.Border, t.Border},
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

// Rotate turns a #rrggbb colour by degrees around the wheel, keeping its
// saturation and its lightness. A repository accent is a rotation of the
// palette accent, so every name gets a hue of its own without leaving the
// range the theme was designed for.
func Rotate(hex string, degrees float64) string {
	r, g, b, ok := parseHex(hex)
	if !ok {
		return hex
	}

	h, s, l := rgbToHSL(r, g, b)
	h = math.Mod(h+degrees, 360)
	if h < 0 {
		h += 360
	}

	rr, gg, bb := hslToRGB(h, s, l)
	return fmt.Sprintf("#%02x%02x%02x", rr, gg, bb)
}

func parseHex(s string) (int, int, int, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff, true
}

func rgbToHSL(r, g, b int) (h, s, l float64) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	high := math.Max(rf, math.Max(gf, bf))
	low := math.Min(rf, math.Min(gf, bf))
	l = (high + low) / 2

	if high == low {
		return 0, 0, l
	}

	d := high - low
	if l > 0.5 {
		s = d / (2 - high - low)
	} else {
		s = d / (high + low)
	}

	switch high {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	return h * 60, s, l
}

func hslToRGB(h, s, l float64) (int, int, int) {
	if s == 0 {
		v := int(math.Round(l * 255))
		return v, v, v
	}

	q := l + s - l*s
	if l < 0.5 {
		q = l * (1 + s)
	}
	p := 2*l - q

	h /= 360
	r := hueToRGB(p, q, h+1.0/3)
	g := hueToRGB(p, q, h)
	b := hueToRGB(p, q, h-1.0/3)
	return int(math.Round(r * 255)), int(math.Round(g * 255)), int(math.Round(b * 255))
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 1.0/2:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}
