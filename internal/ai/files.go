package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// file is one of an AI's files.
type file struct {
	path string
	text []byte
}

// lineAt is the line of an offset in the file, from 1.
func (f *file) lineAt(offset int) int { return bytes.Count(f.text[:offset], []byte("\n")) + 1 }

// object is a JSON object that knows where its keys are. The linker doesn't
// mind their case, so neither does it.
type object struct {
	line  int
	keys  []string // in order, as the file has them
	lines map[string]int
	value map[string]any // *object for an object, []any for a list
}

func (o *object) at(key string) int  { return o.lines[strings.ToLower(key)] }
func (o *object) get(key string) any { return o.value[strings.ToLower(key)] }

// object reads the file as a JSON object, or says on which line it isn't one.
func (f *file) object() (*object, int, error) {
	var out map[string]any
	err := json.Unmarshal(f.text, &out)
	var bad *json.SyntaxError
	if errors.As(err, &bad) {
		return nil, f.lineAt(int(bad.Offset)), err
	}
	if err != nil || out == nil {
		return nil, 0, err
	}
	r := &reader{Decoder: json.NewDecoder(bytes.NewReader(f.text)), text: f.text, line: 1}
	return r.value().(*object), 0, nil
}

// reader reads JSON known to be sound, counting its lines.
type reader struct {
	*json.Decoder
	text     []byte
	at, line int
}

func (r *reader) next() (json.Token, int) {
	t, _ := r.Token()
	end := int(r.InputOffset())
	r.line += bytes.Count(r.text[r.at:end], []byte("\n"))
	r.at = end
	return t, r.line
}

func (r *reader) value() any {
	t, line := r.next()
	switch t {
	case json.Delim('['):
		list := []any{}
		for r.More() {
			list = append(list, r.value())
		}
		r.next()
		return list
	case json.Delim('{'):
		o := &object{line: line, lines: map[string]int{}, value: map[string]any{}}
		for r.More() {
			k, line := r.next()
			name := k.(string)
			key := strings.ToLower(name)
			if _, twice := o.value[key]; !twice {
				o.keys = append(o.keys, name)
			}
			o.lines[key], o.value[key] = line, r.value()
		}
		r.next()
		return o
	}
	return t
}

// objects visits every object of a JSON value, the outermost first, in the
// file's order.
func objects(v any, visit func(*object)) {
	switch v := v.(type) {
	case *object:
		if v == nil {
			return
		}
		visit(v)
		for _, k := range v.keys {
			objects(v.get(k), visit)
		}
	case []any:
		for _, x := range v {
			objects(x, visit)
		}
	}
}

func (o *object) text(key string) string {
	s, _ := o.get(key).(string)
	return s
}

// object is the one under a key, an empty one when there is none.
func (o *object) object(key string) *object {
	if o != nil {
		if inner, ok := o.get(key).(*object); ok {
			return inner
		}
	}
	return &object{}
}

// substate is one of the state machine's.
type substate struct {
	name string // as a tree names it: substate@state
	line int
	*object
}

// states are the state machine's. Of all keys, the linker takes this one in
// lower case only.
func states(machine *object) *object {
	if machine == nil || !slices.Contains(machine.keys, "states") {
		return &object{}
	}
	return machine.object("states")
}

// substates are the state machine's, in order.
func substates(machine *object) []substate {
	var out []substate
	states := states(machine)
	for _, state := range states.keys {
		subs := states.object(state).object("substates")
		for _, name := range subs.keys {
			out = append(out, substate{name + "@" + state, subs.at(name), subs.object(name)})
		}
	}
	return out
}

// table is one of a selector table file's.
type table struct {
	name    string // spaces and all
	line    int
	columns []string
	rows    []Row
	raw     [][]string // the cells of its rows as the file has them, spaces and all
	blank   int        // the line of an empty line inside it, which ends nothing for the linker
}

// tables are a selector table file's, in order: each its name, its columns, its
// rows, then a line of commas alone.
func (f *file) tables() []table {
	var out []table
	var t *table
	for i, raw := range f.raw() {
		cells := trimmed(raw)
		switch {
		case strings.Join(cells, "") == "":
			if t != nil && len(cells) == 1 {
				t.blank = i + 1
			}
			t = nil
		case t == nil:
			out = append(out, table{name: raw[0], line: i + 1, rows: []Row{}})
			t = &out[len(out)-1]
		case t.columns == nil:
			t.columns = trimEnd(cells)
		default:
			r := Row{Line: i + 1, Cells: make([]string, len(t.columns))}
			copy(r.Cells, cells)
			t.raw = append(t.raw, raw)
			t.rows = append(t.rows, r)
		}
	}
	return out
}

// trimEnd drops the empty cells at the end: a comma ends most lines.
func trimEnd(cells []string) []string {
	for len(cells) > 0 && cells[len(cells)-1] == "" {
		cells = cells[:len(cells)-1]
	}
	return cells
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
	for i, raw := range f.raw() {
		cells := trimmed(raw)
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

// raw are the cells of each line, with the spaces around them.
func (f *file) raw() [][]string {
	var out [][]string
	for line := range strings.Lines(string(f.text)) {
		out = append(out, strings.Split(strings.TrimRight(line, "\r\n"), ","))
	}
	return out
}

func trimmed(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = strings.TrimSpace(c)
	}
	return out
}

// column is what ast_definitions.json says of a selector table's column.
type column struct {
	Name   string
	Type   string
	Values []string `json:"possibleValues"`
	Alias  bool     // it names an alias
}

// columns reads ast_definitions.json, by name in lower case.
func (f *file) columns() (map[string]column, error) {
	var defs struct{ Definitions []column }
	if err := json.Unmarshal(f.text, &defs); err != nil {
		return nil, fmt.Errorf("%s: %w", f.path, err)
	}
	out := map[string]column{}
	for _, d := range defs.Definitions {
		out[strings.ToLower(d.Name)] = d
	}
	return out, nil
}

// listed are the values a column can hold, nil when it has no list of them or
// the list isn't all of them: scripts register more mocomps.
func (c column) listed() []string {
	if c.Type != "enum" || c.Name == mocomp {
		return nil
	}
	return c.Values
}
