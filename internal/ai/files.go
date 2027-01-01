package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// file is one of an AI's files.
type file struct {
	path string
	text []byte
}

// lineAt is the line of an offset in the file, from 1.
func (f *file) lineAt(offset int) int { return bytes.Count(f.text[:offset], []byte("\n")) + 1 }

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

// substates are the state machine's, by the name a tree gives them:
// substate@state.
func substates(machine map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	states, _ := machine["states"].(map[string]any)
	for state, v := range states {
		s, _ := v.(map[string]any)
		subs, _ := s["substates"].(map[string]any)
		for name, v := range subs {
			sub, _ := v.(map[string]any)
			out[name+"@"+state] = sub
		}
	}
	return out
}

// table is one of a selector table file's.
type table struct {
	line    int
	columns []string
	rows    []Row
}

// tables are a selector table file's, by name in lower case: blocks between
// empty lines, each its name, its columns, then its rows.
func (f *file) tables() map[string]table {
	out := map[string]table{}
	name := ""
	for i, cells := range f.csv() {
		t := out[name]
		switch {
		case strings.Join(cells, "") == "":
			name = ""
			continue
		case name == "":
			name = strings.ToLower(cells[0])
			t = table{line: i + 1, rows: []Row{}}
		case t.columns == nil:
			for len(cells) > 0 && cells[len(cells)-1] == "" { // a comma ends most lines
				cells = cells[:len(cells)-1]
			}
			t.columns = cells
		default:
			r := Row{Line: i + 1, Cells: make([]string, len(t.columns))}
			copy(r.Cells, cells)
			t.rows = append(t.rows, r)
		}
		out[name] = t
	}
	return out
}

// aliases are those the table's rows name, in any of its alias columns.
func (t table) aliases() []string {
	var out []string
	for i, column := range t.columns {
		if !strings.Contains(strings.ToLower(column), "alias") {
			continue
		}
		for _, r := range t.rows {
			if r.Cells[i] != "" {
				out = append(out, r.Cells[i])
			}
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

// values reads which values ast_definitions.json lists for each column that has
// a list of them, but for _animation_mocomp: scripts register theirs.
func (f *file) values() (map[string][]string, error) {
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
	out := map[string][]string{}
	for _, d := range defs.Definitions {
		if d.Type == "enum" && d.Name != "_animation_mocomp" {
			out[d.Name] = d.Values
		}
	}
	return out, nil
}
