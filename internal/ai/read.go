package ai

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Set names the files an AI runs on, each in its own folder, "" for none.
type Set struct {
	Tree, Machine, Selector string
	Mappings                []string
}

// XAnim is what an xanim's asset says of it.
type XAnim struct {
	Name    string `json:"xanim"`
	Type    string `json:"type,omitempty"` // "" when no GDT defines it
	Looping bool   `json:"looping,omitempty"`
	Stock   bool   `json:"stock,omitempty"` // a stock list names it, GDT or not
}

// Install is where the files and what they name are looked up.
type Install struct {
	Dirs  []string // the folders that hold behavior/, animtables/ and the others, the first one winning
	XAnim func(name string) XAnim
}

// File is one of the AI's files.
type File struct {
	Path    string `json:"file"`                 // behavior/zm_a.ai_bt when none of the folders has it
	Missing bool   `json:"missing,omitempty"`    // none has
	LF      int    `json:"lf_lines,omitempty"`   // the lines that end in LF alone
	Error   string `json:"unreadable,omitempty"` // why it isn't the JSON it should be
}

// State is a substate, as a tree names it: substate@state.
type State struct {
	Name      string         `json:"state"`
	InTree    bool           `json:"in_tree"`
	InMachine bool           `json:"in_machine"`
	Sets      map[string]any `json:"sets,omitempty"` // its own flags: loopsync, terminal…
	Selectors []Selector     `json:"selectors,omitempty"`
}

// Selector is a selector table a substate, or a transition from it, takes its
// anims from.
type Selector struct {
	Kind  string `json:"kind"`
	Table string `json:"table"`
	To    string `json:"to,omitempty"`   // the substate a transition goes to
	Rows  *int   `json:"rows,omitempty"` // nil when no .ai_ast read has such a table
}

// Table is a selector table with its aliases followed to their anims.
type Table struct {
	Name    string   `json:"table"`
	Line    int      `json:"line"`
	Columns []string `json:"columns"`
	Rows    []Row    `json:"rows"`
}

// Row is a line of a selector table.
type Row struct {
	Line  int      `json:"line"`
	Cells []string `json:"cells"` // one a column
}

// Alias is an entry of a mapping table.
type Alias struct {
	Name  string  `json:"alias"`
	File  string  `json:"file,omitempty"` // "" when no mapping table holds it
	Line  int     `json:"line,omitempty"`
	Anims []XAnim `json:"xanims,omitempty"`
}

// AI is what an AI's files say, read together.
type AI struct {
	Files     []File
	States    []State  // by name
	Functions []string // those the tree calls, by name

	in      Install
	tables  map[string]table
	aliases map[string][]entry // in every mapping table that holds it
	values  map[string][]string
}

type entry struct {
	alias
	file string
}

const (
	behavior = "behavior"
	machines = "animstatemachines"
	tables   = "animtables"
)

// the selectors a substate has, each a table of the .ai_ast
var selectors = []string{"animation_selector", "aim_selector", "shoot_selector"}

// Read reads an AI's files.
func Read(in Install, s Set) (*AI, error) {
	a := &AI{in: in, aliases: map[string][]entry{}}
	tree, err := a.read(behavior, s.Tree)
	if err != nil {
		return nil, err
	}
	machine, err := a.read(machines, s.Machine)
	if err != nil {
		return nil, err
	}
	selector, err := a.read(tables, s.Selector)
	if err != nil {
		return nil, err
	}
	if selector != nil {
		a.tables = selector.tables()
	}
	for _, name := range s.Mappings {
		f, err := a.read(tables, name)
		if err != nil {
			return nil, err
		}
		if f == nil {
			continue
		}
		for _, e := range f.aliases() {
			key := strings.ToLower(e.name)
			a.aliases[key] = append(a.aliases[key], entry{e, name})
		}
	}
	a.states(a.object(tree), a.object(machine))
	return a, a.definitions()
}

// Find is the path of an AI's file, "" when none of the folders has it.
func (in Install) Find(kind, name string) (string, error) {
	for _, dir := range in.Dirs {
		p := filepath.Join(dir, kind, filepath.FromSlash(name))
		if _, err := os.Stat(p); err == nil {
			return p, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	return "", nil
}

// read reads one of the files, nil when it has no name or isn't there.
func (a *AI) read(kind, name string) (*file, error) {
	if name == "" {
		return nil, nil
	}
	found, err := a.in.Find(kind, name)
	if err != nil {
		return nil, err
	}
	if found == "" {
		a.Files = append(a.Files, File{Path: kind + "/" + name, Missing: true})
		return nil, nil
	}
	b, err := os.ReadFile(found)
	if err != nil {
		return nil, err
	}
	a.Files = append(a.Files, File{Path: found, LF: bytes.Count(b, []byte("\n")) - bytes.Count(b, []byte("\r\n"))})
	return &file{found, b}, nil
}

// object is a JSON file's, nil when it isn't one, which its File then says.
func (a *AI) object(f *file) map[string]any {
	if f == nil {
		return nil
	}
	o, line, err := f.object()
	if err == nil {
		return o
	}
	i := slices.IndexFunc(a.Files, func(x File) bool { return x.Path == f.path })
	a.Files[i].Error = err.Error()
	if line > 0 {
		a.Files[i].Error = fmt.Sprintf("line %d: %v", line, err)
	}
	return nil
}

// states puts the substates the tree names beside those the machine has, and
// lists the functions the tree calls.
func (a *AI) states(tree, machine map[string]any) {
	all := map[string]*State{}
	for name, sub := range substates(machine) {
		s := &State{Name: name, InMachine: true}
		for k, v := range sub {
			switch v.(type) {
			case map[string]any, []any:
				continue
			}
			if !slices.Contains(selectors, k) {
				if s.Sets == nil {
					s.Sets = map[string]any{}
				}
				s.Sets[k] = v
			}
		}
		a.selectorsOf(s, sub, "")
		slices.SortFunc(s.Selectors, func(x, y Selector) int {
			return cmp.Or(cmp.Compare(x.To, y.To), cmp.Compare(x.Kind, y.Kind), cmp.Compare(x.Table, y.Table))
		})
		all[strings.ToLower(name)] = s
	}
	functions := map[string]string{}
	objects(tree, func(o map[string]any) {
		if name := text(o, "ASMStateName"); name != "" {
			key := strings.ToLower(name)
			if all[key] == nil {
				all[key] = &State{Name: name}
			}
			all[key].InTree = true
		}
		for _, key := range calls {
			if n := text(o, key); n != "" {
				functions[strings.ToLower(n)] = n
			}
		}
	})
	for _, k := range slices.Sorted(maps.Keys(all)) {
		a.States = append(a.States, *all[k])
	}
	for _, k := range slices.Sorted(maps.Keys(functions)) {
		a.Functions = append(a.Functions, functions[k])
	}
}

// selectorsOf adds the selectors an object of a substate names, and those of
// what it holds: a transition is there under the name of the substate it goes to.
func (a *AI) selectorsOf(s *State, o map[string]any, to string) {
	for _, kind := range selectors {
		name := text(o, kind)
		if name == "" {
			continue
		}
		sel := Selector{Kind: kind, Table: name, To: to}
		if t, ok := a.tables[strings.ToLower(name)]; ok {
			n := len(t.rows)
			sel.Rows = &n
		}
		s.Selectors = append(s.Selectors, sel)
	}
	for k, v := range o {
		if inner, ok := v.(map[string]any); ok {
			if strings.Contains(k, "@") {
				a.selectorsOf(s, inner, k)
			} else {
				a.selectorsOf(s, inner, to)
			}
		}
	}
}

// definitions reads the values ast_definitions.json lists for a column.
func (a *AI) definitions() error {
	found, err := a.in.Find(tables, "ast_definitions.json")
	if err != nil || found == "" {
		return err
	}
	b, err := os.ReadFile(found)
	if err != nil {
		return err
	}
	a.values, err = (&file{found, b}).values()
	return err
}

// Like are the states whose name matches a pattern, * matching any run of
// characters, whatever the case.
func (a *AI) Like(pattern string) []State {
	var out []State
	for _, s := range a.States {
		if ok, _ := path.Match(strings.ToLower(pattern), strings.ToLower(s.Name)); ok {
			out = append(out, s)
		}
	}
	return out
}

// Follow is what the states given take their anims from: their tables, the
// aliases those name, each in every mapping table that holds it, and the values
// ast_definitions.json lists for the tables' columns.
func (a *AI) Follow(states []State) ([]Table, []Alias, map[string][]string) {
	var out []Table
	seen, named, values := map[string]bool{}, map[string]string{}, map[string][]string{}
	for _, s := range states {
		for _, sel := range s.Selectors {
			key := strings.ToLower(sel.Table)
			t, ok := a.tables[key]
			if !ok || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, Table{Name: sel.Table, Line: t.line, Columns: t.columns, Rows: t.rows})
			for _, v := range t.aliases() {
				named[strings.ToLower(v)] = v
			}
			for _, column := range t.columns {
				if a.values[column] != nil {
					values[column] = a.values[column]
				}
			}
		}
	}
	aliases := []Alias{}
	for _, k := range slices.Sorted(maps.Keys(named)) {
		aliases = append(aliases, a.alias(named[k])...)
	}
	return out, aliases, values
}

// alias is an alias in each mapping table that holds it, alone when none does.
func (a *AI) alias(name string) []Alias {
	var out []Alias
	for _, e := range a.aliases[strings.ToLower(name)] {
		al := Alias{Name: e.name, File: e.file, Line: e.line}
		for _, x := range e.anims {
			al.Anims = append(al.Anims, a.in.XAnim(x))
		}
		out = append(out, al)
	}
	if out == nil {
		return []Alias{{Name: name}}
	}
	return out
}
