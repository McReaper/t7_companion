package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// file is one of an AI's files.
type file struct {
	path string
	text []byte
}

// lineAt is the line of an offset in the file, from 1.
func (f *file) lineAt(offset int) int { return bytes.Count(f.text[:offset], []byte("\n")) + 1 }

// lineOf is the first line that gives a key that value, 0 when it is written
// another way (an escape).
func (f *file) lineOf(key, value string) int {
	at := regexp.MustCompile(`"` + regexp.QuoteMeta(key) + `"\s*:\s*"` + regexp.QuoteMeta(value) + `"`).FindIndex(f.text)
	if at == nil {
		return 0
	}
	return f.lineAt(at[0])
}

// object reads the file as a JSON object, or says on which line it isn't one.
func (f *file) object() (map[string]any, int, error) {
	var out map[string]any
	err := json.Unmarshal(f.text, &out)
	var bad *json.SyntaxError
	if errors.As(err, &bad) {
		return nil, f.lineAt(int(bad.Offset)), err
	}
	return out, 0, err
}

// objects visits every object of a JSON value, the outermost first.
func objects(v any, visit func(map[string]any)) {
	switch v := v.(type) {
	case map[string]any:
		visit(v)
		for _, x := range v {
			objects(x, visit)
		}
	case []any:
		for _, x := range v {
			objects(x, visit)
		}
	}
}

func text(o map[string]any, key string) string {
	s, _ := o[key].(string)
	return s
}

// substates are the state machine's, by the name a tree gives them, in lower
// case: substate@state.
func substates(machine map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	states, _ := machine["states"].(map[string]any)
	for state, v := range states {
		s, _ := v.(map[string]any)
		subs, _ := s["substates"].(map[string]any)
		for name, v := range subs {
			sub, _ := v.(map[string]any)
			out[strings.ToLower(name+"@"+state)] = sub
		}
	}
	return out
}

// row is a line of a selector table.
type row struct {
	line  int
	cells map[string]string // by column
}

// tables are a selector table file's, by name in lower case: blocks between
// empty lines, each its name, its columns, then its rows.
func (f *file) tables() map[string][]row {
	out := map[string][]row{}
	name, columns := "", []string(nil)
	for i, cells := range f.csv() {
		switch {
		case strings.Join(cells, "") == "":
			name, columns = "", nil
		case name == "":
			name = strings.ToLower(cells[0])
			out[name] = []row{}
		case columns == nil:
			columns = cells
		default:
			r := row{line: i + 1, cells: map[string]string{}}
			for k, c := range cells[:min(len(cells), len(columns))] {
				r.cells[columns[k]] = c
			}
			out[name] = append(out[name], r)
		}
	}
	return out
}

// alias is an entry of a mapping table.
type alias struct {
	name  string
	line  int
	anims []string
}

// aliases are a mapping table file's entries, in order.
func (f *file) aliases() []alias {
	var out []alias
	for i, cells := range f.csv() {
		if cells[0] == "" || strings.HasPrefix(cells[0], "#") {
			continue
		}
		a := alias{name: cells[0], line: i + 1}
		for _, c := range cells[1:] {
			if c != "" {
				a.anims = append(a.anims, c)
			}
		}
		out = append(out, a)
	}
	return out
}

func (f *file) csv() [][]string {
	var out [][]string
	for line := range strings.Lines(string(f.text)) {
		cells := strings.Split(strings.TrimRight(line, "\r\n"), ",")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		out = append(out, cells)
	}
	return out
}

// values reads which values ast_definitions.json allows in each column that
// has a list of them.
func (f *file) values() (map[string]map[string]bool, error) {
	var defs struct {
		Definitions []struct {
			Name   string
			Type   string
			Values []string `json:"possibleValues"`
		}
	}
	if err := json.Unmarshal(f.text, &defs); err != nil {
		return nil, fmt.Errorf("%s: %w", f.path, err)
	}
	out := map[string]map[string]bool{}
	for _, d := range defs.Definitions {
		if d.Type != "enum" || d.Name == "_animation_mocomp" {
			continue
		}
		out[d.Name] = map[string]bool{"": true, "*": true}
		for _, v := range d.Values {
			out[d.Name][strings.ToUpper(v)] = true
		}
	}
	return out, nil
}
