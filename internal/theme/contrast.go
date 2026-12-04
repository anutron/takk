package theme

import (
	"maps"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type ContrastWarning struct {
	Label string  `json:"label"`
	Ratio float64 `json:"ratio"`
	Min   float64 `json:"minimum"`
}

type rgba struct{ r, g, b, a float64 }

var colorStops = regexp.MustCompile(`#[0-9a-fA-F]+|rgba?\([^)]+\)`)

func parseColor(value string) rgba {
	if hex, ok := strings.CutPrefix(value, "#"); ok {
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		if len(hex) == 6 {
			hex += "ff"
		}
		n, _ := strconv.ParseUint(hex, 16, 32)
		return rgba{float64(n>>24) / 255, float64(n>>16&255) / 255, float64(n>>8&255) / 255, float64(n&255) / 255}
	}
	start := strings.IndexByte(value, '(')
	if start >= 0 {
		var n [4]float64
		n[3] = 1
		for i, part := range strings.Split(strings.TrimSuffix(value[start+1:], ")"), ",") {
			if i >= len(n) {
				break
			}
			n[i], _ = strconv.ParseFloat(strings.TrimSpace(part), 64)
		}
		return rgba{n[0] / 255, n[1] / 255, n[2] / 255, n[3]}
	}
	return rgba{}
}

func (bg rgba) over(fg rgba) rgba {
	return rgba{
		fg.r*fg.a + bg.r*(1-fg.a),
		fg.g*fg.a + bg.g*(1-fg.a),
		fg.b*fg.a + bg.b*(1-fg.a),
		1,
	}
}

func (c rgba) luminance() float64 {
	linear := func(channel float64) float64 {
		if channel <= .04045 {
			return channel / 12.92
		}
		return math.Pow((channel+.055)/1.055, 2.4)
	}
	return .2126*linear(c.r) + .7152*linear(c.g) + .0722*linear(c.b)
}

type contrastPair struct{ label, text, background string }

var textPairs = []contrastPair{
	{"Body text", "ink", "card-bg"}, {"Secondary text", "ink-2", "card-bg"},
	{"Muted text", "muted", "card-bg"}, {"Dim labels", "faint", "surface-2"},
	{"Decision options", "ink-2", "option-bg"}, {"Selected decision options", "ink-2", "selected-bg"},
	{"Decision badges", "decision-text", "decision-bg"}, {"Action badges", "warn", "warn-bg"},
	{"FYI badges", "fyi", "fyi-bg"}, {"Todo badges", "todo", "todo-bg"},
	{"Task badges", "task-text", "task-bg"}, {"Status badges", "ok", "ok-bg"},
	{"Inline code", "code-text", "hover"}, {"Code blocks", "command-text", "command-bg"},
	{"Recommendation text", "reason-text", "reason-bg"}, {"Recommendation badge", "on-rec", "rec-fill"},
	{"Inputs", "ink", "input-bg"}, {"Board list", "rail-text", "rail-bg"},
	{"Selected board", "rail-ink", "rail-current-bg"}, {"Header and footer", "chrome-text", "chrome"},
	{"Header brand link", "chrome-link", "chrome"}, {"Header counter", "chrome-muted", "tally-bg"},
	{"Primary buttons", "on-gradient", "grad"}, {"Buttons", "button-text", "button-bg"},
	{"Links and selected settings", "accent-ink", "accent-soft"},
}

var controlPairs = []contrastPair{
	{"Focus ring", "focus-color", "card-bg"}, {"Board list focus ring", "rail-focus", "rail-bg"},
	{"Header focus ring", "chrome-focus", "chrome"}, {"Unread marker", "rail-marker", "rail-current-bg"},
}

func contrast(base string, overrides map[string]string, minimum float64) []ContrastWarning {
	values := maps.Clone(palettes[base])
	maps.Copy(values, overrides)
	resolved := func(key string) string { return resolveCSS(values, key, 8) }
	page := rgba{a: 1}
	if resolved("scheme") == "light" {
		page = rgba{1, 1, 1, 1}
	}
	page = page.over(parseColor(resolved("bg")))
	var warnings []ContrastWarning
	check := func(pairs []contrastPair, threshold float64) {
		for _, pair := range pairs {
			fg := parseColor(resolved(pair.text))
			stops := colorStops.FindAllString(resolved(pair.background), -1)
			if len(stops) == 0 {
				stops = []string{""}
			}
			var backdrops = []rgba{page}
			if pair.background == "rail-current-bg" {
				backdrops = []rgba{page.over(parseColor(resolved("rail-bg")))}
			} else if pair.background == "tally-bg" {
				backdrops = []rgba{page.over(parseColor(resolved("chrome")))}
			}
			if pair.background == "selected-bg" || pair.background == "button-bg" {
				backdrops = nil
				for _, stop := range colorStops.FindAllString(resolved("card-bg"), -1) {
					backdrops = append(backdrops, page.over(parseColor(stop)))
				}
			}
			worst := 21.0
			for _, backdrop := range backdrops {
				for _, stop := range stops {
					bg := backdrop.over(parseColor(stop))
					a, b := bg.luminance(), bg.over(fg).luminance()
					worst = min(worst, (max(a, b)+.05)/(min(a, b)+.05))
				}
			}
			if worst < threshold {
				warnings = append(warnings, ContrastWarning{pair.label, math.Round(worst*100) / 100, threshold})
			}
		}
	}
	check(textPairs, minimum)
	check(controlPairs, 3)
	return warnings
}
