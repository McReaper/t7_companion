package bounds

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
)

// Opening is a way out of the map.
type Opening struct {
	At      mapfile.Vec3 // a player's feet as they leave, at its middle
	Width   float64
	Jumping bool            // nobody gets there walking
	Unzoned bool            // they still stand, but in no zone: the script kills them
	Near    []mapsrc.Placed // the nearest brushes, two at most
}

// Report is what Check found.
type Report struct {
	Openings  []Opening    // the widest first
	Min, Max  mapfile.Vec3 // the box of the floor players reach
	Floor     float64      // its area, in square units
	Unvisited []string     // the zones no player enters, by name
	Models    int          // models whose own collision isn't read
	Missing   []mapsrc.Missing
	Partial   bool // the map is too big: the flood stopped before its end
}

// ErrNoStart is a map with nowhere for a player to start.
var ErrNoStart = errors.New("no player spawn to start from")

// Check walks, then jumps, everywhere a player gets to in the .map at path,
// from the points given or else from its spawns, and finds where they leave
// it.
func Check(mapSource, path string, from []mapfile.Vec3, materials func(string) Material) (*Report, error) {
	f, missing, err := walk(mapSource, path, from, materials)
	if err != nil {
		return nil, err
	}
	f.run(f.all(), true)
	r := &Report{Openings: f.openings(), Models: f.models, Missing: missing, Partial: f.places >= maxPlaces, Floor: float64(f.places) * cell * cell}
	r.reached(f)
	return r, nil
}

// Floor is where players walk to from the spawns of the .map at path: a point
// every so many units each way, on whole multiples of them.
func Floor(mapSource, path string, every int, materials func(string) Material) ([]mapfile.Vec3, error) {
	f, _, err := walk(mapSource, path, nil, materials)
	if err != nil {
		return nil, err
	}
	var out []mapfile.Vec3
	for _, p := range f.all() {
		if n := every / cell; p.x%n == 0 && p.y%n == 0 {
			out = append(out, mapfile.Vec3{float64(p.x) * cell, float64(p.y) * cell, p.z})
		}
	}
	return out, nil
}

// walk walks everywhere a player gets to without a jump.
func walk(mapSource, path string, from []mapfile.Vec3, materials func(string) Material) (*flood, []mapsrc.Missing, error) {
	s, missing, err := readScene(mapSource, path, materials)
	if err != nil {
		return nil, nil, err
	}
	if len(from) == 0 {
		from = s.starts
	}
	if len(from) == 0 {
		return nil, nil, ErrNoStart
	}
	var starts []place
	for _, p := range from {
		starts = append(starts, place{columnAt(p), p[2]})
	}
	f := newFlood(s)
	if starts = f.start(starts); len(starts) == 0 {
		return nil, nil, fmt.Errorf("a player stands at none of the %d points to start from, %.0f the first: a wall is there, or no floor or no zone is", len(from), from[0])
	}
	f.run(starts, false)
	return f, missing, nil
}

// reached is the box players get to, and the zones they don't.
func (r *Report) reached(f *flood) {
	var box geom.Box
	for _, p := range f.all() {
		x, y := p.middle()
		box.Add(mapfile.Vec3{x, y, p.z})
	}
	r.Min, r.Max = box.Min, box.Max
	entered := map[string]bool{}
	for _, z := range f.zones {
		entered[z.name] = entered[z.name] || z.entered.Load()
	}
	for name, ok := range entered {
		if !ok && name != "" {
			r.Unvisited = append(r.Unvisited, name)
		}
	}
	slices.Sort(r.Unvisited)
}

// openings makes one of the leaks that touch, and are alike.
func (f *flood) openings() []Opening {
	f.leaks = slices.DeleteFunc(slices.Clone(f.leaks), f.plain)
	at := map[column][]int{}
	for i, l := range f.leaks {
		at[l.column] = append(at[l.column], i)
	}
	done := make([]bool, len(f.leaks))
	var out []Opening
	for i := range f.leaks {
		if done[i] {
			continue
		}
		done[i] = true
		group := []leak{f.leaks[i]}
		for n := 0; n < len(group); n++ {
			for _, j := range f.beside(group[n], at) {
				if !done[j] {
					done[j] = true
					group = append(group, f.leaks[j])
				}
			}
		}
		out = append(out, f.opening(group))
	}
	slices.SortStableFunc(out, func(a, b Opening) int { return cmp.Compare(b.Width, a.Width) })
	return out
}

// beside are the leaks like this one that touch it, or almost.
func (f *flood) beside(l leak, at map[column][]int) []int {
	var out []int
	for y := -2; y <= 2; y++ {
		for x := -2; x <= 2; x++ {
			for _, i := range at[column{l.x + x, l.y + y}] {
				if o := f.leaks[i]; o.what == l.what && o.jumping == l.jumping && math.Abs(o.z-l.z) <= leap {
					out = append(out, i)
				}
			}
		}
	}
	return out
}

func (f *flood) opening(group []leak) Opening {
	var box geom.Box
	for _, l := range group {
		x, y := l.middle()
		box.Add(mapfile.Vec3{x, y, l.z})
	}
	size, middle := geom.Sub(box.Max, box.Min), box.Centre()
	o := Opening{Width: math.Hypot(size[0], size[1]) + 2*radius, Jumping: group[0].jumping, Unzoned: group[0].what == unzoned}
	least := math.Inf(1)
	for _, l := range group {
		x, y := l.middle()
		if d := math.Hypot(x-middle[0], y-middle[1]); d < least {
			least, o.At = d, mapfile.Vec3{x, y, l.z}
		}
	}
	o.Near = f.near(mapfile.Vec3{o.At[0], o.At[1], o.At[2] + stand/2})
	return o
}

// near are the two brushes nearest a point.
func (f *flood) near(at mapfile.Vec3) []mapsrc.Placed {
	type far struct {
		*solid
		d float64
	}
	var best []far
	for i := range f.solids {
		s := &f.solids[i]
		d := s.box.Distance(at)
		if j := slices.IndexFunc(best, func(b far) bool { return b.from.Brush == s.from.Brush }); j >= 0 {
			best[j].d = min(best[j].d, d)
		} else {
			best = append(best, far{s, d})
		}
		slices.SortStableFunc(best, func(a, b far) int { return cmp.Compare(a.d, b.d) })
		best = best[:min(len(best), 2)]
	}
	var out []mapsrc.Placed
	for _, b := range best {
		out = append(out, b.from)
	}
	return out
}
