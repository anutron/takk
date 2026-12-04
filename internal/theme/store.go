package theme

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

const (
	customPrefix = "custom-"
	maxThemeSize = 32 << 10
)

var (
	customID = regexp.MustCompile(`^custom-[a-z0-9][a-z0-9-]{0,59}$`)
	baseLine = regexp.MustCompile(`(?m)^\s*extends\s*=\s*(?:"([a-z]+)"|'([a-z]+)')\s*(?:#.*)?$`)
)

func IsCustom(id string) bool { return customID.MatchString(id) }

type Definition struct {
	Name    string            `toml:"name" json:"name"`
	Extends string            `toml:"extends" json:"extends"`
	Tokens  map[string]string `toml:"tokens" json:"tokens"`
}

type Custom struct {
	ID string `json:"id"`
	Definition
	Error    string            `json:"error,omitempty"`
	Warnings []ContrastWarning `json:"warnings,omitempty"`
	values   map[string]string
}

type Store struct{ DataDir string }

func validate(def Definition) (map[string]string, error) {
	if def.Name != strings.TrimSpace(def.Name) || def.Name == "" ||
		utf8.RuneCountInString(def.Name) > 80 || strings.ContainsFunc(def.Name, unicode.IsControl) {
		return nil, errors.New("name must contain 1 to 80 characters and no control characters")
	}
	if !isBuiltin(def.Extends) {
		return nil, errors.New("extends must name a built-in theme")
	}
	values := make(map[string]string, len(def.Tokens))
	for _, key := range slices.Sorted(maps.Keys(def.Tokens)) {
		value, err := cssValue(key, def.Tokens[key])
		if err != nil {
			return nil, err
		}
		values[key] = value
	}
	return values, nil
}

func Parse(raw string) (Custom, error) {
	if len(raw) > maxThemeSize {
		return Custom{}, errors.New("theme file is too large")
	}
	var def Definition
	meta, err := toml.Decode(raw, &def)
	entry := Custom{Definition: def}
	if err != nil {
		header, _, _ := strings.Cut(raw, "\n[")
		if match := baseLine.FindStringSubmatch(header); match != nil && isBuiltin(match[1]+match[2]) {
			entry.Extends = match[1] + match[2]
		}
		return entry, fmt.Errorf("invalid TOML: %w", err)
	}
	if unknown := meta.Undecoded(); len(unknown) != 0 {
		return entry, fmt.Errorf("unknown theme field %q", unknown[0])
	}
	entry.values, err = validate(def)
	if err == nil {
		entry.Warnings = contrast(def.Extends, entry.values, 4.5)
	}
	return entry, err
}

func (s Store) folder(create bool) (*os.Root, error) {
	if s.DataDir == "" {
		return nil, os.ErrNotExist
	}
	data, err := os.OpenRoot(s.DataDir)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	if create {
		if err := data.Mkdir("themes", 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	info, err := data.Lstat("themes")
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("themes must be a directory")
	}
	return data.OpenRoot("themes")
}

func filename(id string) string { return strings.TrimPrefix(id, customPrefix) + ".toml" }

func load(root *os.Root, id string) Custom {
	entry := Custom{ID: id, Definition: Definition{Name: strings.TrimSuffix(filename(id), ".toml"), Extends: Default}}
	info, err := root.Lstat(filename(id))
	if errors.Is(err, os.ErrNotExist) {
		return Custom{}
	}
	if err != nil || !info.Mode().IsRegular() {
		entry.Error = "theme must be a readable regular file"
		return entry
	}
	if info.Size() > maxThemeSize {
		entry.Error = "theme file is too large"
		return entry
	}
	file, err := root.Open(filename(id))
	if err != nil {
		entry.Error = "could not open theme"
		return entry
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxThemeSize+1))
	if err != nil || len(raw) > maxThemeSize {
		entry.Error = "could not read theme"
		return entry
	}
	parsed, err := Parse(string(raw))
	if isBuiltin(parsed.Extends) {
		entry.Extends = parsed.Extends
	}
	if parsed.Name != "" {
		entry.Name = parsed.Name
	}
	if err != nil {
		entry.Error = err.Error()
		return entry
	}
	parsed.ID = id
	return parsed
}

func (s Store) Get(id string) Custom {
	if !IsCustom(id) {
		return Custom{}
	}
	root, err := s.folder(false)
	if err != nil {
		return Custom{}
	}
	defer root.Close()
	return load(root, id)
}

func (s Store) List() []Custom {
	root, err := s.folder(false)
	if err != nil {
		return nil
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return nil
	}
	defer dir.Close()
	files, err := dir.ReadDir(-1)
	if err != nil {
		return nil
	}
	var themes []Custom
	for _, file := range files {
		stem, ok := strings.CutSuffix(file.Name(), ".toml")
		id := customPrefix + stem
		if ok && IsCustom(id) {
			if entry := load(root, id); entry.ID != "" {
				themes = append(themes, entry)
			}
		}
	}
	slices.SortFunc(themes, func(a, b Custom) int {
		if order := strings.Compare(a.Name, b.Name); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return themes
}

func (s Store) CSS() string {
	var css strings.Builder
	for _, entry := range s.List() {
		if len(entry.values) == 0 {
			continue
		}
		fmt.Fprintf(&css, ":is(:root, .theme-sample)[data-custom-theme=%q] {\n", entry.ID)
		for _, key := range slices.Sorted(maps.Keys(entry.values)) {
			fmt.Fprintf(&css, "  --%s: %s;\n", key, entry.values[key])
		}
		css.WriteString("}\n")
	}
	return css.String()
}

var ErrThemeExists = errors.New("that theme already exists; set replace to update it")

func (s Store) Install(slug, source string, replace bool) (Custom, error) {
	id := customPrefix + slug
	if !IsCustom(id) {
		return Custom{}, errors.New("theme filename must be 1 to 60 lowercase ASCII letters, digits, or hyphens and start with a letter or digit")
	}
	entry, err := Parse(source)
	if err != nil {
		return Custom{}, err
	}
	root, err := s.folder(true)
	if err != nil {
		return Custom{}, err
	}
	defer root.Close()
	var raw bytes.Buffer
	if err := toml.NewEncoder(&raw).Encode(entry.Definition); err != nil {
		return Custom{}, err
	}
	if raw.Len() > maxThemeSize {
		return Custom{}, errors.New("theme file is too large")
	}
	name := ".theme-" + rand.Text()
	temp, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return Custom{}, err
	}
	defer root.Remove(name)
	_, err = temp.Write(raw.Bytes())
	if err := errors.Join(err, temp.Close()); err != nil {
		return Custom{}, err
	}
	if replace {
		err = root.Rename(name, filename(id))
	} else {
		err = root.Link(name, filename(id))
		if errors.Is(err, os.ErrExist) {
			return Custom{}, ErrThemeExists
		}
	}
	entry.ID = id
	return entry, err
}

func (s Store) Delete(id string) error {
	if !IsCustom(id) {
		return os.ErrNotExist
	}
	root, err := s.folder(false)
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := root.Lstat(filename(id))
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("theme is a directory")
	}
	return root.Remove(filename(id))
}
