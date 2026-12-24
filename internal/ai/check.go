package ai

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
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
	Type    string // "" when no GDT defines it
	Looping bool
	Stock   bool // the game ships it, GDT or not
}

// Install is where the files and what they name are looked up.
type Install struct {
	Dirs  []string // the folders that hold behavior/, animtables/ and the others, the first one winning
	XAnim func(name string) XAnim
}

// Problem is something wrong in one of the files.
type Problem struct {
	Error bool
	File  string // its path, "" for a file that isn't there
	Line  int    // 0 when it is the whole file's
	Text  string
}

// Report is what Check read and found.
type Report struct {
	Files    []string
	Problems []Problem // the errors first, then as the files come
}

const (
	behavior = "behavior"
	machines = "animstatemachines"
	tables   = "animtables"
)

// the selectors a substate has, each a table of the .ai_ast
var selectors = []string{"animation_selector", "aim_selector", "shoot_selector"}

// checker is one Check under way.
type checker struct {
	Install
	report  Report
	subs    map[string]map[string]any // nil when there is no state machine to read
	tables  map[string][]row          // nil when there is no selector table to read
	aliases map[string][]string       // nil when a mapping table is missing, or there is none
}

// Check reads an AI's files and finds where they don't fit together.
func Check(in Install, s Set) (*Report, error) {
	c := &checker{Install: in}
	tree, err := c.read(behavior, s.Tree)
	if err != nil {
		return nil, err
	}
	machine, err := c.read(machines, s.Machine)
	if err != nil {
		return nil, err
	}
	selector, err := c.read(tables, s.Selector)
	if err != nil {
		return nil, err
	}
	mappings := make([]*file, len(s.Mappings))
	for i, name := range s.Mappings {
		if mappings[i], err = c.read(tables, name); err != nil {
			return nil, err
		}
	}
	c.mappings(mappings)
	if selector != nil {
		c.tables = selector.tables()
		if err := c.selector(selector); err != nil {
			return nil, err
		}
	}
	if machine != nil {
		c.machine(machine)
	}
	if tree != nil {
		c.tree(tree)
	}
	order := map[string]int{"": -1}
	for i, f := range c.report.Files {
		order[f] = i
	}
	slices.SortStableFunc(c.report.Problems, func(a, b Problem) int {
		if a.Error != b.Error {
			if a.Error {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(order[a.File], order[b.File]), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Text, b.Text))
	})
	return &c.report, nil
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
func (c *checker) read(kind, name string) (*file, error) {
	if name == "" {
		return nil, nil
	}
	path, err := c.Find(kind, name)
	if err != nil {
		return nil, err
	}
	if path == "" {
		c.err("", 0, "%s/%s isn't there", kind, name)
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c.report.Files = append(c.report.Files, path)
	if lf := bytes.Count(b, []byte("\n")) - bytes.Count(b, []byte("\r\n")); lf > 0 {
		c.err(path, 0, "%d lines end in LF alone, and the linker asserts on them (q_string.cpp:455): save the file with CRLF", lf)
	}
	return &file{path, b}, nil
}

func (c *checker) err(path string, line int, format string, args ...any) {
	c.report.Problems = append(c.report.Problems, Problem{true, path, line, fmt.Sprintf(format, args...)})
}

func (c *checker) warn(path string, line int, format string, args ...any) {
	c.report.Problems = append(c.report.Problems, Problem{false, path, line, fmt.Sprintf(format, args...)})
}

// mappings reads the mapping tables.
func (c *checker) mappings(files []*file) {
	all := map[string][]string{}
	for _, f := range files {
		if f == nil {
			continue
		}
		own, nowhere := map[string]bool{}, []string{}
		for _, a := range f.aliases() {
			key := strings.ToLower(a.name)
			if own[key] {
				c.err(f.path, a.line, "the alias %q is there twice", a.name)
			}
			if own[key] = true; len(a.anims) == 0 {
				c.err(f.path, a.line, "the alias %q has no anim", a.name)
			}
			for _, x := range a.anims {
				if known := c.XAnim(x); known.Type == "" && !known.Stock && !slices.Contains(nowhere, x) {
					nowhere = append(nowhere, x)
				}
			}
			if all[key] == nil {
				all[key] = a.anims
			}
		}
		if len(nowhere) > 0 {
			c.warn(f.path, 0, "%s in no GDT and in no stock list, so the linker won't find them: %s", count(len(nowhere), "xanim"), Few(nowhere))
		}
	}
	if len(files) > 0 && !slices.Contains(files, nil) {
		c.aliases = all
	}
}

// selector checks the rows of the selector table.
func (c *checker) selector(f *file) error {
	values := map[string]map[string]bool{}
	path, err := c.Find(tables, "ast_definitions.json")
	if err != nil {
		return err
	}
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if values, err = (&file{path, b}).values(); err != nil {
			return err
		}
	}
	for _, rows := range c.tables {
		for _, r := range rows {
			for column, v := range r.cells {
				_, mapped := c.aliases[strings.ToLower(v)]
				switch {
				case v != "" && c.aliases != nil && !mapped && strings.Contains(strings.ToLower(column), "alias"):
					c.err(f.path, r.line, "the alias %q (%s) is in no mapping table", v, column)
				case values[column] != nil && !values[column][strings.ToUpper(v)]:
					c.warn(f.path, r.line, "%s is never %q (ast_definitions.json lists its values), so the row is never picked", column, v)
				}
			}
		}
	}
	return nil
}

// machine checks the selectors of the state machine, and the anims they give.
func (c *checker) machine(f *file) {
	o, line, err := f.object()
	if err != nil {
		c.err(f.path, line, "not JSON: %v", err)
		return
	}
	c.subs = substates(o)
	if c.tables == nil {
		return
	}
	for name, sub := range c.subs {
		objects(sub, func(o map[string]any) {
			for _, key := range selectors {
				table := text(o, key)
				if _, ok := c.tables[strings.ToLower(table)]; !ok && table != "" {
					c.err(f.path, f.lineOf(key, table), "%s: its %s %q is no table of the .ai_ast", name, key, table)
				}
			}
		})
		c.anims(f, name, sub)
	}
}

// anims checks that the anims a substate plays move the way it needs.
func (c *checker) anims(f *file, name string, sub map[string]any) {
	table := text(sub, "animation_selector")
	sync, _ := sub["loopsync"].(bool)
	var still, once []string
	for _, r := range c.tables[strings.ToLower(table)] {
		for _, x := range c.aliases[strings.ToLower(r.cells["_animation_alias"])] {
			a := c.XAnim(x)
			if a.Type == "" || strings.EqualFold(x, "void") {
				continue
			}
			if !strings.HasPrefix(a.Type, "delta") {
				still = append(still, x)
			}
			if sync && !a.Looping {
				once = append(once, x)
			}
		}
	}
	if still = distinct(still); len(still) > 0 {
		c.err(f.path, f.lineOf("animation_selector", table), "%s: its animation_selector needs anims whose type is delta or delta3d, not %s", name, Few(still))
	}
	if once = distinct(once); len(once) > 0 {
		c.err(f.path, f.lineOf("animation_selector", table), "%s: loopsync needs looping anims, not %s", name, Few(once))
	}
}

// tree checks the substates the behavior tree's actions play.
func (c *checker) tree(f *file) {
	o, line, err := f.object()
	if err != nil {
		c.err(f.path, line, "not JSON: %v", err)
		return
	}
	if c.subs == nil {
		return
	}
	missing := map[string]bool{}
	objects(o, func(o map[string]any) {
		s := text(o, "ASMStateName")
		if _, ok := c.subs[strings.ToLower(s)]; !ok && s != "" {
			missing[s] = true
		}
	})
	for s := range missing {
		c.err(f.path, f.lineOf("ASMStateName", s), "the ASMStateName %q is no substate of the .ai_asm", s)
	}
}

func distinct(names []string) []string {
	seen := map[string]bool{}
	for _, n := range names {
		seen[n] = true
	}
	return slices.Sorted(maps.Keys(seen))
}

const maxNames = 8

// Few lists names, the first ones when there are many.
func Few(names []string) string {
	if n := len(names) - maxNames; n > 0 {
		return strings.Join(names[:maxNames], ", ") + fmt.Sprintf(" and %d more", n)
	}
	return strings.Join(names, ", ")
}

func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
