package ai

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Level says what the linker does with what was found.
type Level string

// The levels of a finding, the worst first. Every rule of Error or Warning was
// seen on a link made to break it; a Note's case links without a word.
const (
	Error   Level = "error"   // it refuses it
	Warning Level = "warning" // it says it, and links
	Note    Level = "note"    // it says nothing
)

// Finding is something the files don't agree on.
type Finding struct {
	Level Level  `json:"level"`
	File  string `json:"file"` // behavior/zm_a.ai_bt for one that isn't there
	Line  int    `json:"line,omitempty"`
	Found string `json:"found"`
}

// checker is one Check under way.
type checker struct {
	*AI
	findings  []Finding
	base      map[string]bool // the aliases of the first mapping table, nil when it can't be read
	untyped   map[string]bool // the anims a state plays that only a stock list has
	subs      map[string]bool // the substates, nil when there is no state machine to read
	motionful []string        // the states that need anims that move tag_origin
}

// Checked is what Check found, and what it couldn't look at.
type Checked struct {
	Findings []Finding // the errors first, then as the files come
	Motion   []string  // the states whose anims have to move tag_origin, which their GDT doesn't say
}

// Check says where the files don't hold what the others ask of them.
func (a *AI) Check() Checked {
	c := &checker{AI: a, untyped: map[string]bool{}}
	c.files()
	c.mappingTables()
	if a.selector != nil {
		c.selectorTable()
	}
	if a.machine != nil {
		c.stateMachine()
	}
	for _, m := range c.mappings {
		if m.file != nil {
			c.list(m, "in a stock list but no GDT, and the linker can't tell that a state may play one", func(x XAnim) bool { return c.untyped[strings.ToLower(x.Name)] })
		}
	}
	for _, t := range a.trees {
		c.findings = append(c.findings, t.broken...)
		objects(t.object, func(o *object) { c.node(t.path, o) })
	}
	order, levels := map[string]int{}, []Level{Error, Warning, Note}
	for i, f := range a.Files {
		order[f.Path] = i
	}
	slices.SortStableFunc(c.findings, func(x, y Finding) int {
		return cmp.Or(cmp.Compare(slices.Index(levels, x.Level), slices.Index(levels, y.Level)), cmp.Compare(order[x.File], order[y.File]), cmp.Compare(x.Line, y.Line))
	})
	return Checked{c.findings, c.motionful}
}

func (c *checker) add(level Level, path string, line int, format string, args ...any) {
	c.findings = append(c.findings, Finding{level, path, line, fmt.Sprintf(format, args...)})
}

// files finds those that aren't there, or aren't text the linker reads.
func (c *checker) files() {
	for _, f := range c.Files {
		if f.BOM {
			c.add(Error, f.Path, 1, "the file starts with a UTF-8 byte order mark, which the linker reads as text")
		}
		switch {
		case f.Missing:
			c.add(Error, f.Path, 0, "the file isn't there")
		case f.Error != "":
			c.add(Error, f.Path, 0, "not JSON: %s", f.Error)
		case f.LF > 0 && c.selector != nil && f.Path == c.selector.path:
			c.add(Error, f.Path, 0, "%s in LF alone, not CRLF: the linker asserts (q_string.cpp:455)", count(f.LF, "line ends", "lines end"))
		}
	}
}

// mappingTables looks at the entries of the mapping tables. The first is the
// base: the others only replace the anims of its aliases.
func (c *checker) mappingTables() {
	for i, m := range c.mappings {
		if m.file == nil {
			continue
		}
		own := map[string]int{}
		for _, e := range m.aliases() {
			key := strings.ToLower(e.name)
			if first := own[key]; first > 0 {
				c.add(Error, m.path, e.line, "the alias %q is already on line %d", e.name, first)
			} else {
				own[key] = e.line
			}
			if len(e.anims) == 0 {
				c.add(Error, m.path, e.line, "the alias %q has no xanim", e.name)
			}
			if i > 0 && c.base != nil && !c.base[key] {
				c.add(Error, m.path, e.line, "the alias %q isn't in %s, the first mapping table, whose aliases are all this one can replace", e.name, c.mappings[0].name)
			}
		}
		c.list(m, "in no GDT and no stock list that counts", func(x XAnim) bool { return x.Type == "" && !x.Stock })
		if i == 0 {
			c.base = map[string]bool{}
			for key := range own {
				c.base[key] = true
			}
		}
		c.mappingLines(m)
	}
}

// list names, in one finding, the xanims of a mapping table that are so.
func (c *checker) list(m mapping, what string, so func(XAnim) bool) {
	var names []string
	told, line := map[string]bool{}, 0
	for _, e := range m.aliases() {
		for _, x := range e.anims {
			if key := strings.ToLower(x); !told[key] && so(c.in.XAnim(x)) {
				told[key], line = true, cmp.Or(line, e.line)
				names = append(names, fmt.Sprintf("%s (line %d)", x, e.line))
			}
		}
	}
	if len(names) > 0 {
		c.add(Error, m.path, line, "%s %s: %s", count(len(names), "xanim is", "xanims are"), what, few(names))
	}
}

// mappingLines finds the lines of a mapping table the linker reads as others
// than they look: to it, only a comma or the end of an entry's line ends a name.
func (c *checker) mappingLines(m mapping) {
	for i, cells := range m.raw() {
		n := i + 1
		switch first := strings.TrimSpace(cells[0]); {
		case len(cells) == 1 && first == "":
			c.add(Error, m.path, n, "an empty line, which the linker reads as an xanim's name")
		case first == "" && len(trimEnd(trimmed(cells))) > 0, strings.HasPrefix(first, "#") && len(trimEnd(trimmed(cells))) > 1:
			c.add(Error, m.path, n, "the line doesn't start with an alias, so the linker takes its next name for one; no comment goes here")
		default:
			c.spaces(m.path, n, cells)
		}
	}
}

// spaces finds the names with a space around them, which the linker keeps.
func (c *checker) spaces(path string, line int, names []string) {
	for _, n := range names {
		if t := strings.TrimSpace(n); t != n && t != "" {
			c.add(Error, path, line, "%q has a space around it, which the linker takes as part of the name", n)
		}
	}
}

// selectorTable looks at the tables of the .ai_ast, used or not: so does the linker.
func (c *checker) selectorTable() {
	path, seen := c.selector.path, map[string]int{}
	for _, t := range c.selector.tables() {
		c.spaces(path, t.line, []string{t.name})
		name := strings.TrimSpace(t.name)
		if first := seen[strings.ToLower(name)]; first > 0 {
			c.add(Note, path, t.line, "the table %q is already on line %d", name, first)
		}
		seen[strings.ToLower(name)] = t.line
		if t.blank > 0 {
			c.add(Error, path, t.blank, "an empty line inside the table %q: only a line with a comma alone ends a table, so the linker reads on", name)
		}
		if len(t.rows) == 0 {
			c.add(Error, path, t.line, "the table %q has no rows", name)
		}
		if !slices.ContainsFunc(t.columns, c.isAlias) {
			c.add(Error, path, t.line, "the table %q has no alias column", name)
		}
		for i := range t.columns {
			c.column(path, t, i)
		}
		for i, raw := range t.raw {
			if given := len(trimEnd(trimmed(raw))); given != len(t.columns) {
				c.add(Note, path, t.rows[i].Line, "the row has %s, its table %s", count(given, "cell", "cells"), count(len(t.columns), "column", "columns"))
			}
		}
	}
}

// column looks at a column of a selector table, and at what its rows hold there.
func (c *checker) column(path string, t table, i int) {
	name := t.columns[i]
	d, known := c.columns[strings.ToLower(name)]
	if c.columns != nil && !known {
		c.add(Note, path, t.line+1, "the column %q isn't in ast_definitions.json", name)
	}
	listed := d.listed()
	for n, r := range t.rows {
		v := r.Cells[i]
		switch {
		case c.isAlias(name) && v == "":
			c.add(Error, path, r.Line, "no alias in the column %s", name)
		case c.isAlias(name):
			c.spaces(path, r.Line, t.raw[n][i:i+1])
			if c.base != nil && !c.base[strings.ToLower(v)] {
				c.add(Error, path, r.Line, "the alias %q (%s) isn't in %s, the first mapping table", v, name, c.mappings[0].name)
			}
		case v == "*" || v == "":
		case listed != nil && !slices.ContainsFunc(listed, func(x string) bool { return strings.EqualFold(x, v) }):
			c.add(Note, path, r.Line, "%s is %q, which ast_definitions.json doesn't list: %s", name, v, few(listed))
		case strings.HasPrefix(d.Type, "float") || d.Type == "int":
			if _, err := strconv.ParseFloat(v, 64); err != nil {
				c.add(Note, path, r.Line, "%s is %q, and ast_definitions.json makes it a number (%s)", name, v, d.Type)
			}
		}
	}
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

const maxNames = 8

// few lists names, the first ones when there are many.
func few(names []string) string {
	if n := len(names) - maxNames; n > 0 {
		return strings.Join(names[:maxNames], ", ") + fmt.Sprintf(" and %d more", n)
	}
	return strings.Join(names, ", ")
}
