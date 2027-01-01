package radiant

import (
	"fmt"
	"regexp"
	"strings"
)

// problem begins a line of Radiant's console that says something is wrong.
var problem = regexp.MustCompile(`^(?i:error|warning)(?:!+|:)\s`)

// BakeEnd begins the line of the console that ends a bake of Radiant's own.
const BakeEnd = "All Probes Done"

// noise are the problems Radiant prints whatever the map, Treyarch's own
// included, and the .led that a map never lit before its first bake hasn't got.
var noise = regexp.MustCompile(`^ERROR: Can't find xmodel '' in gdtDB|^WARNING: Environment variable 'TA_ASSET_CACHE' not set|^WARNING: Failed to open file .*\.led$`)

// IsProblem reports whether a line of Radiant's console says that something is
// wrong with what it loads, draws or bakes.
func IsProblem(line string) bool { return problem.MatchString(line) && !noise.MatchString(line) }

// The parts of a message that change from one line to the next: a name it
// quotes, or a number that stands alone (the 02 of lamp_02 is its name's). An
// apostrophe within a word opens no quote. A number of Radiant's can be no
// number: 1.#QNAN.
const (
	quoted = `\B'[^']*'|"[^"]*"`
	number = `-?\b\d+(?:\.(?:\d+|#\w+))?(?:e[-+]?\d+)?\b`
)

var (
	varies = regexp.MustCompile(quoted + "|" + number)
)

// Subject is what a problem is about, whatever its numbers: two lines on the
// same material have one, two positions of the same warning too.
func Subject(line string) string {
	return varies.ReplaceAllStringFunc(line, func(s string) string {
		if s[0] == '\'' || s[0] == '"' {
			return s
		}
		return "#"
	})
}

// Problems are the problems a Radiant printed, each once, with how many times.
// The zero value holds none.
type Problems struct {
	lines []string
	times map[string]int
}

// Add adds a line printed that many times.
func (p *Problems) Add(line string, times int) {
	if p.times == nil {
		p.times = map[string]int{}
	}
	if p.times[line] == 0 {
		p.lines = append(p.lines, line)
	}
	p.times[line] += times
}

// Printed is how many lines Radiant printed in all.
func (p *Problems) Printed() int {
	n := 0
	for _, t := range p.times {
		n += t
	}
	return n
}

// Except are the problems whose subject isn't in the set.
func (p *Problems) Except(subjects map[string]bool) *Problems {
	out := &Problems{}
	for _, l := range p.lines {
		if !subjects[Subject(l)] {
			out.Add(l, p.times[l])
		}
	}
	return out
}

// Subjects adds the subject of each problem to the set.
func (p *Problems) Subjects(set map[string]bool) {
	for _, l := range p.lines {
		set[Subject(l)] = true
	}
}

// How many more examples a kind of problem gets: each name is a thing to fix,
// where a few positions say where to look.
const (
	moreNames   = 7
	moreNumbers = 2
)

// Kinds are the problems in the order they came, those that differ only by
// their names and numbers as one line: 270 lights that lose their shadow are
// the first one, how many there are, and where two more are.
func (p *Problems) Kinds() []string {
	var order []string
	kinds := map[string][]string{}
	for _, l := range p.lines {
		k := varies.ReplaceAllString(l, "\x00") // no line holds one: a kind's lines have as many parts
		if kinds[k] == nil {
			order = append(order, k)
		}
		kinds[k] = append(kinds[k], l)
	}
	out := make([]string, len(order))
	for i, k := range order {
		out[i] = p.kind(kinds[k])
	}
	return out
}

// kind is the line of a kind of problem: "Can't find xmodel 'a' in gdtDB (3
// like it: 'b'; 'c')".
func (p *Problems) kind(lines []string) string {
	printed := 0
	for _, l := range lines {
		printed += p.times[l]
	}
	if len(lines) == 1 {
		if printed == 1 {
			return lines[0]
		}
		return fmt.Sprintf("%s (printed %d times)", lines[0], printed)
	}
	named, more := false, []string(nil)
	for _, l := range lines[1:] {
		d := differs(lines[0], l)
		named = named || strings.ContainsAny(d, `'"`)
		more = append(more, d)
	}
	most := moreNumbers
	if named {
		most = moreNames
	}
	s := fmt.Sprintf("%s (and %d more like it: %s", lines[0], len(more), strings.Join(more[:min(len(more), most)], "; "))
	if len(more) > most {
		s += "; …"
	}
	if printed > len(lines) {
		s += fmt.Sprintf("; %d lines in all", printed)
	}
	return s + ")"
}

// differs is what of a line isn't the same as in the first of its kind: its
// names if they differ, else its numbers.
func differs(first, line string) string {
	a, b := varies.FindAllString(first, -1), varies.FindAllString(line, -1)
	var names, nums []string
	for i := range b {
		switch {
		case strings.ContainsAny(b[i][:1], `'"`):
			if a[i] != b[i] {
				names = append(names, b[i])
			}
		default:
			nums = append(nums, b[i])
		}
	}
	if len(names) > 0 {
		return strings.Join(names, " ")
	}
	return strings.Join(nums, " ")
}
