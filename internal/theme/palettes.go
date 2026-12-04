// Package theme owns the built-in styles and validates custom overrides.
package theme

import (
	_ "embed"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const Default = "prism"

type Builtin struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var builtins = []Builtin{
	{"prism", "Prism"}, {"sparse", "Sparse"}, {"bookish", "Bookish"}, {"springtime", "Springtime"},
	{"ink", "Ink (high contrast)"}, {"terminal", "Terminal"}, {"afterglow", "Afterglow"}, {"brassworks", "Brassworks"},
}

func Builtins() []Builtin { return slices.Clone(builtins) }

func isBuiltin(id string) bool {
	return slices.ContainsFunc(builtins, func(b Builtin) bool { return b.ID == id })
}

func IsChoice(id string) bool { return id == "system" || isBuiltin(id) || IsCustom(id) }

//go:embed palettes.css
var stylesheet string

func Stylesheet() string { return stylesheet }

type Token struct {
	Key         string   `json:"key"`
	Kind        string   `json:"kind"`
	Affects     string   `json:"affects"`
	Constraints string   `json:"constraints"`
	Options     []string `json:"options,omitempty"`
}

var fontStacks = map[string]string{
	"system":    `system-ui, -apple-system, "Segoe UI", sans-serif`,
	"serif":     `"Iowan Old Style", Georgia, "Times New Roman", serif`,
	"rounded":   `"Avenir Next", "Trebuchet MS", system-ui, sans-serif`,
	"mono":      `ui-monospace, "SF Mono", Menlo, Consolas, monospace`,
	"slab":      `Rockwell, "Copperplate", Georgia, serif`,
	"condensed": `"Avenir Next Condensed", "Arial Narrow", system-ui, sans-serif`,
}

func Fonts() map[string]string {
	out := make(map[string]string, len(fontStacks))
	for key, value := range fontStacks {
		out[key] = value
	}
	return out
}

var tokenTypes = map[string]string{
	"color": `bg ink ink-2 muted faint line line-strong accent accent-ink accent-soft accent-ring on-accent on-gradient
		rec rec-bg ok ok-bg warn warn-bg fyi fyi-bg todo todo-bg decision-bg decision-text task-bg task-text
		key-line queued-line tab-line selected-line recommended-line control-line reason-line reason-text
		mark-text on-rec code-text command-text comment-bg comment-line delete-bg delete-line tooltip-text tooltip-line
		focus-color rail-ink rail-text rail-muted rail-faint rail-marker chrome-ink chrome-text chrome-muted
		chrome-line chrome-control chrome-link rail-focus chrome-focus button-text`,
	"fill": `surface surface-2 hover chrome phone-chrome toolbar-bg rail-bg dialog-bg sheet-bg backdrop button-bg button-hover
		option-bg folded-bg flight-bg input-bg command-bg inverse-hover tooltip-bg selection rail-current-bg
		drawer-bg tally-bg progress-control-bg`,
	"font": "display body mono",
	"length": `body-size h1-size h2-size hero-size card-size bar-h card-max board-gutter card-gap card-margin button-height
		rail-row-height card-border r-sm r r-lg pill-radius small-radius key-radius focus-size selectable-focus`,
	"tracking": "hero-tracking card-tracking label-tracking eyebrow-tracking next-tag-top",
	"spacing":  "lede-space phone-lede-space card-space phone-card-space option-space",
	"opacity":  "waiting-opacity waiting-hover-opacity deferred-opacity resolved-opacity zero-opacity",
	"weight":   "hero-weight",
}

var enums = map[string][]string{
	"scheme": {"light", "dark"}, "label-case": {"none", "uppercase", "lowercase", "capitalize"},
	"label-caps": {"normal", "small-caps", "all-small-caps"}, "card-border-style": {"solid", "double", "dashed", "dotted"},
}

var (
	blockPattern  = regexp.MustCompile(`(?s)\[data-preview="([a-z]+)"\]\s*\{([^{}]+)\}`)
	tokenPattern  = regexp.MustCompile(`(--[a-z][a-z0-9-]*)\s*:\s*([^;]+);`)
	refPattern    = regexp.MustCompile(`var\(--([a-z][a-z0-9-]*)\)`)
	colorPattern  = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	lengthPattern = regexp.MustCompile(`^(-?(?:\d{1,4}(?:\.\d{1,3})?|\.\d{1,3}))(px|rem|em|%)?$`)
	numberPattern = regexp.MustCompile(`^\d?(?:\.\d{1,3})?$`)
)

var palettes = readPalettes()
var tokens = describeTokens()

func readPalettes() map[string]map[string]string {
	out := make(map[string]map[string]string)
	for _, block := range blockPattern.FindAllStringSubmatch(stylesheet, -1) {
		values := make(map[string]string)
		for _, match := range tokenPattern.FindAllStringSubmatch(block[2], -1) {
			values[strings.TrimPrefix(match[1], "--")] = strings.TrimSpace(match[2])
		}
		out[block[1]] = values
	}
	return out
}

func describeTokens() map[string]Token {
	out := make(map[string]Token)
	for key := range palettes[Default] {
		out[key] = Token{Key: key, Kind: "preset"}
	}
	for kind, keys := range tokenTypes {
		for _, key := range strings.Fields(keys) {
			out[key] = Token{Key: key, Kind: kind}
		}
	}
	for key, options := range enums {
		out[key] = Token{Key: key, Kind: "choice", Options: options}
	}
	for key, token := range out {
		token.Affects = tokenPurpose(key)
		token.Constraints = tokenConstraints[token.Kind] + " Use preset:<built-in> to copy the same token from a built-in style."
		out[key] = token
	}
	return out
}

var tokenConstraints = map[string]string{
	"color":    "Hex color #RGB, #RRGGBB, or #RRGGBBAA.",
	"fill":     "Hex color #RGB, #RRGGBB, or #RRGGBBAA; use a preset for a complex fill.",
	"font":     "A named safe font stack from font_stacks.",
	"choice":   "One of the options listed for this token.",
	"length":   "A nonnegative length with px, rem, em, or % units, or zero.",
	"tracking": "A signed length with px, rem, em, or % units, or zero.",
	"spacing":  "One to four nonnegative lengths with px, rem, em, or % units, or zero.",
	"opacity":  "A number between 0 and 1 inclusive.",
	"weight":   "An integer from 100 through 900.",
	"preset":   "A built-in preset name is required for this effect.",
}

func tokenPurpose(key string) string {
	switch key {
	case "bg":
		return "Page background behind cards and chrome."
	case "ink":
		return "Primary text and control labels."
	case "ink-2":
		return "Secondary text and decision option bodies."
	case "surface":
		return "Default backgrounds for settings rows, panels, and notices."
	case "surface-2":
		return "Raised neutral surfaces such as status labels and hover states."
	case "muted", "faint":
		return "Supporting labels and metadata at successively lower emphasis."
	case "display", "body", "mono":
		return map[string]string{"display": "Headlines and the brand mark.", "body": "Body text and controls.", "mono": "Code, counts, and shortcut keys."}[key]
	case "r-sm", "r", "r-lg":
		return "Corner radius on small controls, rows, or large cards respectively."
	case "grad":
		return "Primary action fill, selected count badges, and progress indicators."
	case "rec", "rec-bg", "on-rec":
		return "Recommended options, their explanations, and badges."
	case "scheme":
		return "Browser-native light or dark controls and scrollbars."
	case "chrome", "phone-chrome":
		return "Sticky header and footer surfaces, including focused mobile review."
	case "lede-space", "phone-lede-space":
		return "Space around the board heading on desktop or phone."
	case "card-max":
		return "Maximum width of the board content column."
	}
	words := strings.NewReplacer("-bg", " background", "-ink", " text", "-fg", " foreground",
		"-fill", " fill", "-line", " border", "-blur", " blur", "-shadow", " shadow", "-", " ").Replace(key)
	return strings.ToUpper(words[:1]) + words[1:] + "."
}

func Tokens() []Token {
	out := make([]Token, 0, len(tokens))
	for _, token := range tokens {
		out = append(out, token)
	}
	slices.SortFunc(out, func(a, b Token) int { return strings.Compare(a.Key, b.Key) })
	return out
}

func preset(id, key string, depth int) string {
	return resolveCSS(palettes[id], key, depth)
}

func resolveCSS(values map[string]string, key string, depth int) string {
	value := values[key]
	if depth == 0 {
		return value
	}
	return refPattern.ReplaceAllStringFunc(value, func(ref string) string {
		name := refPattern.FindStringSubmatch(ref)[1]
		if values[name] == "" {
			return ref
		}
		return resolveCSS(values, name, depth-1)
	})
}

// cssValue returns a normalized value from the allowed grammar or a trusted
// built-in preset. Custom input cannot introduce CSS references or functions.
func cssValue(key, input string) (string, error) {
	token, ok := tokens[key]
	if !ok {
		return "", fmt.Errorf("unknown token %q", key)
	}
	input = strings.TrimSpace(input)
	if builtin, ok := strings.CutPrefix(input, "preset:"); ok && isBuiltin(builtin) {
		return preset(builtin, key, 8), nil
	}
	switch token.Kind {
	case "color", "fill":
		if colorPattern.MatchString(input) {
			input = strings.ToLower(input)
			if len(input) == 4 {
				return fmt.Sprintf("#%c%c%c%c%c%c", input[1], input[1], input[2], input[2], input[3], input[3]), nil
			}
			return input, nil
		}
	case "font":
		if value := fontStacks[input]; value != "" {
			return value, nil
		}
	case "choice":
		if slices.Contains(token.Options, input) {
			return input, nil
		}
	case "length", "tracking", "spacing":
		values := strings.Fields(input)
		if token.Kind != "spacing" && len(values) != 1 || len(values) == 0 || len(values) > 4 {
			break
		}
		for _, value := range values {
			matches := lengthPattern.FindStringSubmatch(value)
			if matches == nil {
				return "", fmt.Errorf("%s needs lengths with px, rem, em or %% units", key)
			}
			n, _ := strconv.ParseFloat(matches[1], 64)
			if (n != 0 && matches[2] == "") || (n < 0 && token.Kind != "tracking") {
				return "", fmt.Errorf("invalid length for %s", key)
			}
		}
		return strings.Join(values, " "), nil
	case "opacity":
		if n, err := strconv.ParseFloat(input, 64); err == nil && n >= 0 && n <= 1 && numberPattern.MatchString(input) {
			return strconv.FormatFloat(n, 'f', -1, 64), nil
		}
	case "weight":
		if n, err := strconv.Atoi(input); err == nil && n >= 100 && n <= 900 {
			return strconv.Itoa(n), nil
		}
	}
	return "", fmt.Errorf("invalid %s value for %s", token.Kind, key)
}
