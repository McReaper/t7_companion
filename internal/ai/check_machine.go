package ai

import (
	"fmt"
	"slices"
	"strings"
)

// the keys of a substate or a transition that are true or false
var flags = []string{"loopsync", "cleanloop", "multipledelta", "terminal", "parametric2d", "animdrivenlocomotion", "coderate", "speedblend",
	"allow_transdec_aim", "force_fire", "requires_ragdoll_notetrack", "delta_requires_translation"}

// its other keys, but for the selectors
var others = []string{"transitions", "delta_layer_function", "transdec_layer_function", "asm_client_notify"}

// The alias columns whose anims the linker looks at: the first ones those of an
// animation_selector, the second ones those of an aim_selector, and both those
// of a shoot_selector. It lets any anim by in the others.
var (
	played = []string{"_animation_alias", "_animation_alias_semi", "_animation_alias_param_f"}
	added  = []string{"_aim_up_alias", "_aim_down_alias", "_aim_left_alias", "_aim_right_alias", "_animation_alias_singleshot", "_animation_alias_burst3",
		"_animation_alias_burst4", "_animation_alias_burst5", "_animation_alias_param_b", "_animation_alias_param_l", "_animation_alias_param_r", "_animation_alias_param_balance"}
)

// stateMachine looks at each substate and its transitions.
func (c *checker) stateMachine() {
	path, subs := c.machine.path, c.substates()
	c.subs = map[string]bool{}
	known := map[string]bool{}
	for _, s := range subs {
		c.subs[strings.ToLower(s.name)] = true
	}
	for _, s := range states(c.machine.object).keys {
		known[strings.ToLower(s)] = true
	}
	for _, s := range subs {
		c.state(path, s.name, s.line, s.object)
		transitions := s.object.object("transitions")
		for _, to := range transitions.keys {
			key, line := strings.ToLower(to), transitions.at(to)
			_, state, _ := strings.Cut(key, "@")
			switch {
			case c.subs[key] || known[key]:
			case known[state]:
				c.add(Note, path, line, "%s: a transition goes to %q, a substate the state doesn't have", s.name, to)
			default:
				c.add(Error, path, line, "%s: a transition goes to %q, which is no state and no substate@state", s.name, to)
			}
			c.state(path, s.name+">"+to, line, transitions.object(to))
		}
	}
}

// state looks at the keys of a substate, or of a transition. Only an AI with a
// tree needs motion compensators: a vehicle has none.
func (c *checker) state(path, name string, line int, o *object) {
	for _, as := range o.keys {
		k := strings.ToLower(as)
		if slices.Contains(flags, k) {
			switch o.get(k).(type) {
			case bool, string:
			default:
				c.add(Error, path, o.at(k), "%s: %s is %v, neither true nor false: the linker asserts", name, k, o.get(k))
			}
		} else if _, isText := o.get(k).(string); k == "asm_client_notify" && !isText {
			c.add(Error, path, o.at(k), "%s: %s is %v, not text: the linker asserts", name, k, o.get(k))
		} else if !slices.Contains(selectors, k) && !slices.Contains(others, k) {
			c.add(Note, path, o.at(k), "%s: %q is a key no stock state machine has", name, as)
		}
	}
	if o.text("animation_selector") == "" {
		c.add(Error, path, line, "%s: no animation_selector", name)
	}
	if c.tables == nil {
		return
	}
	for _, kind := range selectors {
		selector := o.text(kind)
		if selector == "" {
			continue
		}
		t, ok := c.tables[strings.ToLower(selector)]
		if !ok {
			c.add(Error, path, o.at(kind), "%s: its %s %q is no table of the .ai_ast", name, kind, selector)
			continue
		}
		if kind == "animation_selector" && c.trees != nil && len(t.columns) > 0 && indexFold(t.columns, mocomp) < 0 {
			c.add(Error, path, o.at(kind), "%s: its animation_selector %q (line %d of the .ai_ast) has no %s column", name, selector, t.line, mocomp)
		}
		c.anims(path, name, kind, o)
		if kind == "aim_selector" {
			c.aimTable(path, name, o, t)
		}
	}
}

// aimTable looks at the aim table each row of an aim_selector's table names.
// With none the linker stops, without a word of where.
func (c *checker) aimTable(path, name string, o *object, t table) {
	const column = "_aim_table"
	const stops = "the linker stops on \"No valid aim table entry\""
	i, listed := indexFold(t.columns, column), c.columns[column].listed()
	if i < 0 {
		c.add(Error, path, o.at("aim_selector"), "%s: its aim_selector %q (line %d of the .ai_ast) has no %s column: %s", name, o.text("aim_selector"), t.line, column, stops)
		return
	}
	for _, r := range t.rows {
		if v := r.Cells[i]; listed != nil && !slices.ContainsFunc(listed, func(x string) bool { return strings.EqualFold(x, v) }) {
			c.add(Error, c.selector.path, r.Line, "%s is %q, and %s aims with this table: %s", column, v, name, stops)
		}
	}
}

// anims looks at whether the anims of a selector are of the kind it plays.
func (c *checker) anims(path, name, kind string, o *object) {
	want := "delta"
	if kind == "aim_selector" || kind == "shoot_selector" {
		want = "additive"
	}
	c.playedBy(path, name, kind, o, want+" anims", func(x XAnim) bool { return strings.HasPrefix(x.Type, want) })
	// a substate's own anims and its aim loop as its flags say, all others never
	own := kind == "animation_selector" && !strings.Contains(name, ">")
	sync := o.on("loopsync") && !strings.Contains(name, ">") && (own || kind == "aim_selector")
	if sync || own && o.on("cleanloop") {
		c.playedBy(path, name, kind, o, "anims with looping set", func(x XAnim) bool { return x.Looping })
	}
	if sync && own {
		c.playedBy(path, name, kind, o, "anims with loopsync set", func(x XAnim) bool { return x.LoopSync })
	}
	if !sync {
		c.playedBy(path, name, kind, o, "anims with looping and loopsync not set", func(x XAnim) bool { return !x.Looping && !x.LoopSync })
	}
	if own && o.on("delta_requires_translation") {
		c.motionful = append(c.motionful, name)
	}
}

// on says whether a flag is set: the linker takes true and "true".
func (o *object) on(flag string) bool {
	return o.get(flag) == true || strings.EqualFold(o.text(flag), "true")
}

// playedBy finds the anims a selector can play that aren't what it needs. The
// linker takes void anywhere; those no GDT defines are kept for one finding.
func (c *checker) playedBy(path, name, kind string, o *object, what string, fits func(XAnim) bool) {
	t := c.tables[strings.ToLower(o.text(kind))]
	var bad []string
	looked := played
	switch kind {
	case "aim_selector":
		looked = added
	case "shoot_selector":
		looked = slices.Concat(played, added)
	}
	seen := map[string]bool{}
	for i, column := range t.columns {
		if indexFold(looked, column) < 0 {
			continue
		}
		for _, r := range t.rows {
			for _, e := range c.aliases[strings.ToLower(r.Cells[i])] {
				for _, x := range e.anims {
					known, key := c.in.XAnim(x), strings.ToLower(x)
					if known.Type == "" {
						c.untyped[key] = known.Stock && key != "void"
					} else if key != "void" && !seen[key] && !fits(known) {
						seen[key] = true
						bad = append(bad, fmt.Sprintf("%s (%s:%d)", x, e.file, e.line))
					}
				}
			}
		}
	}
	if len(bad) > 0 {
		c.add(Error, path, o.at(kind), "%s: its %s %q needs %s, not %s", name, kind, o.text(kind), what, few(bad))
	}
}

// indexFold is where a list has a string, in any case, -1 if it doesn't.
func indexFold(list []string, s string) int {
	return slices.IndexFunc(list, func(x string) bool { return strings.EqualFold(x, s) })
}
