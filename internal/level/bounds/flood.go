package bounds

import (
	"cmp"
	"maps"
	"math"
	"runtime"
	"slices"
	"sync"

	"github.com/McReaper/t7_companion/internal/level/geom"
)

// A player's sizes, in units: the engine's hull is 30 wide, the rest is from
// Treyarch's scale standards (t7kb docs-bo3::bo3-docs-scale-standards).
const (
	radius = 15.0
	prone  = 32.0 // the least height they fit under
	crouch = 52.0 // the least they land under from a jump
	stand  = 72.0
	step   = 18.0  // what they walk up
	leap   = 50.0  // what they jump up while sprinting; it is 39 from a stand
	across = 220.0 // how far that jump takes them, back at the height it began
)

// maxPlaces bounds the flood: 32 million square units of floor, some six times
// zm_giant's. A variable so a test can reach it.
var maxPlaces = 8_000_000

// place is somewhere a player stands: the column under their middle, and the
// height of their feet.
type place struct {
	column
	z float64
}

// footing is what a player meets moving to a column.
type footing int

const (
	stopped footing = iota // by a wall, a ceiling or too high a step
	stands
	falls   // out of the map: on the sky, or for ever
	guarded // where a trigger takes care of them
	unzoned // where they stand, but the zombies' script kills them
)

// leak is a place where a player leaves the map.
type leak struct {
	place
	jumping bool
	what    footing // falls or unzoned
	over    *column // where a jump over an edge comes down, place being where it begins; nil for a step off
}

// flood finds everywhere a player gets to.
type flood struct {
	*scene
	grid   grid
	under  []column // the columns under a body, from its middle one
	leaks  []leak
	left   map[column][]float64 // the heights of the leaks in a column
	places int
}

func newFlood(s *scene) *flood {
	f := &flood{scene: s, grid: grid{solids: s.solids, tiles: map[column]*tile{}}, left: map[column][]float64{}}
	nearest := func(d int) float64 { return max(math.Abs(float64(d))*cell-cell/2, 0) }
	n := int(math.Ceil(radius / cell))
	for y := -n; y <= n; y++ {
		for x := -n; x <= n; x++ {
			if math.Hypot(nearest(x), nearest(y)) < radius {
				f.under = append(f.under, column{x, y})
			}
		}
	}
	return f
}

// to is what a player whose feet are at z meets moving to c, and where their
// feet are then, when they may climb up to climb.
func (f *flood) to(c column, z, climb float64) (footing, float64) {
	floor, over := f.around(c, z+climb)
	x, y := c.middle()
	switch {
	case over < max(z, floor.hi)+headroom(z, floor.hi):
		return stopped, z
	case math.IsInf(floor.hi, -1) || floor.sky:
		if f.guard(x, y, floor.hi, z) {
			return guarded, z
		}
		return falls, z
	case f.guard(x, y, floor.hi, max(z, floor.hi)+stand): // on the way down too
		return guarded, z
	case floor.steep && floor.hi > z:
		return f.zoned(x, y, z), z // no footing there: they climb no higher from it than from where they were
	}
	return f.zoned(x, y, floor.hi), floor.hi
}

// around is the highest thing under a body whose feet are at z, and the height
// of the lowest that isn't under them.
func (f *flood) around(c column, z float64) (floor span, over float64) {
	floor, over = span{hi: math.Inf(-1)}, math.Inf(1)
	columns := reader{grid: &f.grid}
	for _, d := range f.under {
		t, i := columns.at(column{c.x + d.x, c.y + d.y})
		for _, s := range t.spans[i] {
			if s.hi > z {
				over = min(over, s.lo)
			} else if s.hi > floor.hi {
				floor = s
			}
		}
	}
	return floor, over
}

// guard tells whether a body between two heights meets a trigger meant for it.
func (f *flood) guard(x, y, lo, hi float64) bool {
	return slices.ContainsFunc(f.guards, func(s solid) bool { return s.touches(x, y, lo, hi) })
}

// zoned is stands where a zone holds the player, or in a map without zones.
func (f *flood) zoned(x, y, z float64) footing {
	in := len(f.zones) == 0
	for _, v := range f.zones {
		if v.touches(x, y, z, z+stand) {
			in = true
			v.entered.Store(true)
		}
	}
	if in {
		return stands
	}
	return unzoned
}

// touches tells whether a body's box, between two heights, is in a brush.
func (s *solid) touches(x, y, lo, hi float64) bool {
	b := &s.box
	if x+radius < b.Min[0] || x-radius > b.Max[0] || y+radius < b.Min[1] || y-radius > b.Max[1] || hi < b.Min[2] || lo > b.Max[2] {
		return false
	}
	lo, hi = max(lo, b.Min[2]), min(hi, b.Max[2])
	for _, p := range s.planes {
		z := hi // the end that is deepest behind the plane
		if p.N[2] < 0 {
			z = lo
		}
		if p.N[0]*x+p.N[1]*y+p.N[2]*z+radius*(math.Abs(p.N[0])+math.Abs(p.N[1])) < p.D-geom.Eps {
			return false
		}
	}
	return true
}

// known tells whether players stand in a column already, near enough in height.
func (f *flood) known(at *reader, c column, z float64) bool {
	t, i := at.at(c)
	return slices.ContainsFunc(t.reached[i], func(r reach) bool { return math.Abs(r.z-z) < 1 })
}

func (f *flood) stand(at *reader, p place, jumping bool) {
	t, i := at.at(p.column)
	t.reached[i] = append(t.reached[i], reach{p.z, jumping})
	f.places++
}

// start puts a player at a point, and tells whether they stand there.
func (f *flood) start(at []place) []place {
	var out []place
	r := reader{grid: &f.grid}
	for _, p := range at {
		what, z := f.to(p.column, p.z, step)
		switch p.z = z; what {
		case stands:
			if !f.known(&r, p.column, z) {
				f.stand(&r, p, false)
				out = append(out, p)
			}
		case falls, unzoned:
			f.leave(leak{place: p, what: what})
		}
	}
	return out
}

// all are the places reached, in an order that doesn't change.
func (f *flood) all() []place {
	var out []place
	keys := slices.SortedFunc(maps.Keys(f.grid.tiles), func(a, b column) int {
		return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y))
	})
	for _, k := range keys {
		for i, list := range f.grid.tiles[k].reached {
			for _, r := range list {
				out = append(out, place{column{k.x*side + i%side, k.y*side + i/side}, r.z})
			}
		}
	}
	return out
}

// arrival is what a move leads to.
type arrival struct {
	place
	what footing
	over *column // for a jump that leaves the map, as a leak's
}

// next are the moves from a place that lead somewhere new.
func (f *flood) next(p place, climb float64) []arrival {
	var out []arrival
	at := reader{grid: &f.grid}
	for _, d := range [4]column{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		c := column{p.x + d.x, p.y + d.y}
		if f.known(&at, c, p.z) {
			continue
		}
		a := f.move(p, c, climb)
		if climb > step && (a.what == stopped || a.z > p.z+step) { // what they climb on may be what they also pass under
			if b := f.move(p, c, step); f.isNew(&at, b) {
				out = append(out, b)
			}
		}
		if f.isNew(&at, a) {
			out = append(out, a)
		}
	}
	if climb == leap {
		out = append(out, f.jumps(p)...)
	}
	return out
}

// isNew tells whether a move leads out of the map, or to a floor not known yet.
func (f *flood) isNew(at *reader, a arrival) bool {
	return a.what == falls || a.what == unzoned || a.what == stands && !f.known(at, a.column, a.z)
}

// move is what a player meets moving from a place to a column beside it. They
// rise before they move, so nothing may be over them where they come from.
func (f *flood) move(p place, c column, climb float64) arrival {
	what, z := f.to(c, p.z, climb)
	if what != stopped && z > p.z {
		if _, over := f.around(p.column, p.z+step); over < z+headroom(p.z, z) {
			what = stopped
		}
	}
	return arrival{place: place{c, z}, what: what}
}

// headroom is the least height a player fits in on a floor they get to from z.
func headroom(z, floor float64) float64 {
	if floor > z+step {
		return crouch
	}
	return prone
}

// run spreads from the places given until nothing new is reached.
func (f *flood) run(from []place, jumping bool) {
	climb := step
	if jumping {
		climb = leap
	}
	at := reader{grid: &f.grid}
	for len(from) > 0 && f.places < maxPlaces {
		var on []place
		for _, list := range f.spread(from, climb) {
			for _, a := range list {
				if a.what != stands {
					f.leave(leak{a.place, jumping, a.what, a.over})
				} else if !f.known(&at, a.column, a.z) {
					f.stand(&at, a.place, jumping)
					on = append(on, a.place)
				}
			}
		}
		from = on
	}
}

// leave notes a leak, once for a column and a storey.
func (f *flood) leave(l leak) {
	if !slices.ContainsFunc(f.left[l.column], func(z float64) bool { return math.Abs(z-l.z) <= leap }) {
		f.left[l.column] = append(f.left[l.column], l.z)
		f.leaks = append(f.leaks, l)
	}
}

// spread is next for every place, on every processor.
func (f *flood) spread(from []place, climb float64) [][]arrival {
	out := make([][]arrival, len(from))
	n := runtime.GOMAXPROCS(0)
	if len(from) < 64 {
		n = 1
	}
	var wg sync.WaitGroup
	for w := range n {
		wg.Go(func() {
			for i := w; i < len(from); i += n {
				out[i] = f.next(from[i], climb)
			}
		})
	}
	wg.Wait()
	return out
}
