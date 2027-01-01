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
	Name     string `json:"xanim"`
	Type     string `json:"type,omitempty"` // "" when no GDT defines it
	Looping  bool   `json:"looping,omitempty"`
	LoopSync bool   `json:"loopsync,omitempty"`
	Stock    bool   `json:"stock,omitempty"` // a stock list names it, GDT or not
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
	BOM     bool   `json:"bom,omitempty"`        // it starts with a byte order mark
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
	columns map[string]column  // nil with no ast_definitions.json
	sources
}

// sources are the files as read, for Check; nil for one that isn't there, or
// isn't what it should be.
type sources struct {
	trees    []tree
	machine  *parsed
	selector *file
	mappings []mapping
}

type parsed struct {
	*file
	*object
}

// tree is the behavior tree, or one a link_node of it names.
type tree struct {
	parsed
	broken []Finding // its link_nodes that lead nowhere
}

// mapping is a mapping table.
type mapping struct {
	*file
	name string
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

const mocomp = "_animation_mocomp"

// the selectors a substate has, each a table of the .ai_ast
var selectors = []string{"animation_selector", "transition_decorator", "aim_selector", "shoot_selector"}

// Read reads an AI's files.
func Read(in Install, s Set) (*AI, error) {
	a := &AI{in: in, aliases: map[string][]entry{}}
	if err := a.readTree(s.Tree); err != nil {
		return nil, err
	}
	machine, err := a.read(machines, s.Machine)
	if err != nil {
		return nil, err
	}
	a.machine = a.object(machine)
	if a.selector, err = a.read(tables, s.Selector); err != nil {
		return nil, err
	}
	if a.selector != nil {
		a.tables = map[string]table{}
		for _, t := range a.selector.tables() {
			a.tables[strings.ToLower(strings.TrimSpace(t.name))] = t
		}
	}
	for i, name := range s.Mappings {
		if slices.Contains(s.Mappings[:i], name) { // an aitype can name one twice
			continue
		}
		f, err := a.read(tables, name)
		if err != nil {
			return nil, err
		}
		a.mappings = append(a.mappings, mapping{f, name})
		if f == nil {
			continue
		}
		for _, e := range f.aliases() {
			key := strings.ToLower(e.name)
			a.aliases[key] = append(a.aliases[key], entry{e, name})
		}
	}
	a.states()
	return a, a.definitions()
}

// readTree reads a behavior tree, and those its link_nodes name.
func (a *AI) readTree(name string) error {
	seen := map[string]bool{}
	for todo := []string{name}; len(todo) > 0; todo = todo[1:] {
		if seen[strings.ToLower(todo[0])] {
			continue
		}
		seen[strings.ToLower(todo[0])] = true
		f, err := a.read(behavior, todo[0])
		if err != nil {
			return err
		}
		p := a.object(f)
		if p == nil {
			continue
		}
		t := tree{parsed: *p}
		objects(p.object, func(o *object) {
			if !strings.EqualFold(o.text("type"), "link_node") {
				return
			}
			if linked, ok := linkedTree(o.text("fileName")); ok {
				todo = append(todo, linked)
				return
			}
			t.broken = append(t.broken, Finding{Error, f.path, o.line, fmt.Sprintf("the link_node %q has the fileName %q, which isn't in a behavior/ folder", o.text("id"), o.text("fileName"))})
		})
		a.trees = append(a.trees, t)
	}
	return nil
}

// linkedTree is the name, under behavior/, of the tree a link_node's fileName
// gives: ${TA_GAME_PATH}/share/raw/behavior/zombie/a.json. Neither its drive
// nor its root counts: a map's own copy still comes first.
func linkedTree(fileName string) (string, bool) {
	p := "/" + strings.ReplaceAll(fileName, `\`, "/")
	i := strings.Index(strings.ToLower(p), "/"+behavior+"/")
	if i < 0 {
		return "", false
	}
	return p[i+len(behavior)+2:], true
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
	text, marked := bytes.CutPrefix(b, []byte("\xef\xbb\xbf"))
	a.Files = append(a.Files, File{Path: found, LF: bytes.Count(b, []byte("\n")) - bytes.Count(b, []byte("\r\n")), BOM: marked})
	return &file{found, text}, nil
}

// object is a JSON file's, nil when it isn't one, which its File then says.
func (a *AI) object(f *file) *parsed {
	if f == nil {
		return nil
	}
	o, line, err := f.object()
	if err == nil && o == nil {
		err = errors.New("no JSON object")
	}
	if err == nil {
		return &parsed{f, o}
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
func (a *AI) states() {
	all := map[string]*State{}
	for _, sub := range a.substates() {
		s := &State{Name: sub.name, InMachine: true}
		for k, v := range sub.value {
			switch v.(type) {
			case *object, []any:
				continue
			}
			if !slices.Contains(selectors, k) {
				if s.Sets == nil {
					s.Sets = map[string]any{}
				}
				s.Sets[k] = v
			}
		}
		a.selectorsOf(s, sub.object, "")
		slices.SortFunc(s.Selectors, func(x, y Selector) int {
			return cmp.Or(cmp.Compare(x.To, y.To), cmp.Compare(x.Kind, y.Kind), cmp.Compare(x.Table, y.Table))
		})
		all[strings.ToLower(sub.name)] = s
	}
	functions := map[string]string{}
	for _, t := range a.trees {
		objects(t.object, func(o *object) {
			if name := o.text("ASMStateName"); name != "" {
				key := strings.ToLower(name)
				if all[key] == nil {
					all[key] = &State{Name: name}
				}
				all[key].InTree = true
			}
			for _, key := range calls {
				if n := o.text(key); n != "" {
					functions[strings.ToLower(n)] = n
				}
			}
		})
	}
	for _, k := range slices.Sorted(maps.Keys(all)) {
		a.States = append(a.States, *all[k])
	}
	for _, k := range slices.Sorted(maps.Keys(functions)) {
		a.Functions = append(a.Functions, functions[k])
	}
}

func (a *AI) substates() []substate {
	if a.machine == nil {
		return nil
	}
	return substates(a.machine.object)
}

// selectorsOf adds the selectors an object of a substate names, and those of
// what it holds: a transition is there under the name of the substate it goes to.
func (a *AI) selectorsOf(s *State, o *object, to string) {
	for _, kind := range selectors {
		name := o.text(kind)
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
	for _, to := range o.object("transitions").keys {
		a.selectorsOf(s, o.object("transitions").object(to), to)
	}
}

// definitions reads what ast_definitions.json says of the columns.
func (a *AI) definitions() error {
	found, err := a.in.Find(tables, "ast_definitions.json")
	if err != nil || found == "" {
		return err
	}
	b, err := os.ReadFile(found)
	if err != nil {
		return err
	}
	a.columns, err = (&file{found, b}).columns()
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
			for i, column := range t.columns {
				if listed := a.columns[strings.ToLower(column)].listed(); listed != nil {
					values[column] = listed
				}
				if !a.isAlias(column) {
					continue
				}
				for _, r := range t.rows {
					if v := r.Cells[i]; v != "" {
						named[strings.ToLower(v)] = v
					}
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

// isAlias says whether a column of a selector table names aliases.
func (a *AI) isAlias(name string) bool {
	if a.columns == nil {
		return strings.Contains(strings.ToLower(name), "alias")
	}
	return a.columns[strings.ToLower(name)].Alias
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
