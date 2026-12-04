package config

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/pelletier/go-toml/v2/unstable"
)

// SaveSettings replaces only changed TOML values and atomically publishes the
// resulting file. The settings controller serializes this with onboarding.
func SaveSettings(path string, changes map[string]any) error {
	if len(changes) == 0 {
		return nil
	}
	source, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated, err := editTOML(source, changes)
	if err != nil {
		return err
	}
	var check Config
	if _, err := toml.Decode(string(updated), &check); err != nil {
		return errors.New("could not update the configuration file")
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(updated); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

type tomlEdit struct {
	start, end int
	text       string
}

type tomlTable struct {
	offset int
	inline bool
	empty  bool
}

type tomlEditor struct {
	source   []byte
	values   map[string]string
	tables   map[string]tomlTable
	implicit map[string]bool
	edits    []tomlEdit
}

func editTOML(source []byte, changes map[string]any) ([]byte, error) {
	editor := tomlEditor{source: source, values: make(map[string]string), tables: make(map[string]tomlTable), implicit: make(map[string]bool)}
	for key, value := range changes {
		var encoded bytes.Buffer
		if err := toml.NewEncoder(&encoded).Encode(map[string]any{"value": value}); err != nil {
			return nil, err
		}
		editor.values[key] = strings.TrimSpace(strings.TrimPrefix(encoded.String(), "value = "))
	}
	var parser unstable.Parser
	parser.KeepComments = true
	parser.Reset(source)
	var section string
	rootEnd := len(source)
	for parser.NextExpression() {
		node := parser.Expression()
		switch node.Kind {
		case unstable.Table, unstable.ArrayTable:
			key := node.Key()
			key.Next()
			offset := int(key.Node().Raw.Offset)
			lineStart := bytes.LastIndexByte(source[:offset], '\n') + 1
			rootEnd = min(rootEnd, lineStart)
			section = keyPath(node)
			if node.Kind == unstable.Table {
				editor.tables[section] = tomlTable{offset: nextLine(source, offset)}
			}
		case unstable.KeyValue:
			editor.visit(section, node)
		}
	}
	if parser.Error() != nil {
		return nil, errors.New("could not read the configuration file")
	}
	editor.addMissing(rootEnd)
	slices.SortStableFunc(editor.edits, func(a, b tomlEdit) int { return a.start - b.start })
	var out bytes.Buffer
	offset := 0
	for _, e := range editor.edits {
		out.Write(source[offset:e.start])
		out.WriteString(e.text)
		offset = e.end
	}
	out.Write(source[offset:])
	return out.Bytes(), nil
}

func nextLine(source []byte, offset int) int {
	if n := bytes.IndexByte(source[offset:], '\n'); n >= 0 {
		return offset + n + 1
	}
	return len(source)
}

func keyPath(node *unstable.Node) string {
	var parts []string
	key := node.Key()
	for key.Next() {
		part := string(key.Node().Data)
		if strings.ContainsAny(part, ".\"") {
			part = strconv.Quote(part)
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ".")
}

func (e *tomlEditor) visit(section string, node *unstable.Node) {
	key := keyPath(node)
	if parent, _, ok := strings.Cut(key, "."); section == "" && ok {
		e.implicit[parent] = true
	}
	if section != "" {
		key = section + "." + key
	}
	value := node.Value()
	if value.Kind == unstable.InlineTable {
		children := value.Children()
		e.tables[key] = tomlTable{offset: int(value.Raw.Offset) + 1, inline: true, empty: !children.Next()}
		for children = value.Children(); children.Next(); {
			if child := children.Node(); child.Kind == unstable.KeyValue {
				e.visit(key, child)
			}
		}
		return
	}
	replacement, ok := e.values[key]
	if !ok {
		return
	}
	r := value.Raw
	if value.Kind == unstable.Array {
		keys := node.Key()
		for keys.Next() {
			r = keys.Node().Raw
		}
		start := int(r.Offset + r.Length)
		start += bytes.IndexByte(e.source[start:], '=') + 1
		start += bytes.IndexByte(e.source[start:], '[')
		end := start + 1
		children := value.Children()
		for children.Next() {
			child := children.Node().Raw
			end = max(end, int(child.Offset+child.Length))
		}
		for ; end < len(e.source); end++ {
			if e.source[end] == '#' {
				end = nextLine(e.source, end) - 1
			} else if e.source[end] == ']' {
				break
			}
		}
		r = unstable.Range{Offset: uint32(start), Length: uint32(end + 1 - start)}
	}
	e.edits = append(e.edits, tomlEdit{int(r.Offset), int(r.Offset + r.Length), replacement})
	delete(e.values, key)
}

func (e *tomlEditor) addMissing(rootEnd int) {
	groups := make(map[string][]string)
	for _, key := range slices.Sorted(maps.Keys(e.values)) {
		value := e.values[key]
		section, name, nested := strings.Cut(key, ".")
		if !nested || e.implicit[section] {
			groups[""] = append(groups[""], fmt.Sprintf("%s = %s", key, value))
		} else {
			groups[section] = append(groups[section], fmt.Sprintf("%s = %s", name, value))
		}
	}
	var additions strings.Builder
	for _, section := range slices.Sorted(maps.Keys(groups)) {
		lines := groups[section]
		switch table, exists := e.tables[section]; {
		case section == "":
			e.insertLines(rootEnd, strings.Join(lines, "\n")+"\n")
		case exists && table.inline:
			text := " " + strings.Join(lines, ", ")
			if !table.empty {
				text += ","
			}
			e.edits = append(e.edits, tomlEdit{table.offset, table.offset, text})
		case exists:
			e.insertLines(table.offset, strings.Join(lines, "\n")+"\n")
		default:
			fmt.Fprintf(&additions, "\n[%s]\n%s\n", section, strings.Join(lines, "\n"))
		}
	}
	if additions.Len() > 0 {
		e.insertLines(len(e.source), additions.String())
	}
}

func (e *tomlEditor) insertLines(offset int, lines string) {
	if offset > 0 && e.source[offset-1] != '\n' {
		lines = "\n" + lines
	}
	e.edits = append(e.edits, tomlEdit{offset, offset, lines})
}
