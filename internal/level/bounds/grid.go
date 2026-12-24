package bounds

import (
	"math"
	"slices"
	"sync"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

const (
	cell = 2.0 // a column's side, in units
	side = 64  // columns along a tile
	// flat is the least a floor's normal points up for a player to stand on it.
	flat = 0.7
)

// span is a stretch of a column with something solid in it.
type span struct {
	lo, hi float64
	steep  bool // nobody stands on its top
	sky    bool
}

// column is a column's place in the grid.
type column struct{ x, y int }

func columnAt(v mapfile.Vec3) column {
	return column{int(math.Floor(v[0] / cell)), int(math.Floor(v[1] / cell))}
}

// middle is the column's middle, in units.
func (c column) middle() (x, y float64) {
	return (float64(c.x) + 0.5) * cell, (float64(c.y) + 0.5) * cell
}

// reach is a height players stand at in a column.
type reach struct {
	z       float64
	jumping bool // they only get there jumping
}

type tile struct {
	once    sync.Once
	spans   [side * side][]span
	reached [side * side][]reach
}

// grid is the map's columns, read a tile at a time as they are asked for.
type grid struct {
	solids []solid
	mu     sync.RWMutex
	tiles  map[column]*tile
}

// reader reads columns near one another: it asks the grid for a tile only when
// it leaves the one it is on.
type reader struct {
	*grid
	on   column
	tile *tile
}

// at is the tile that holds a column, and the column's place in it.
func (r *reader) at(c column) (*tile, int) {
	k := column{floorDiv(c.x, side), floorDiv(c.y, side)}
	if r.tile == nil || r.on != k {
		r.on, r.tile = k, r.load(k)
	}
	return r.tile, (c.y-k.y*side)*side + c.x - k.x*side
}

// load is a tile, read when it is asked for the first time.
func (g *grid) load(k column) *tile {
	g.mu.RLock()
	t := g.tiles[k]
	g.mu.RUnlock()
	if t == nil {
		g.mu.Lock()
		if t = g.tiles[k]; t == nil {
			t = &tile{}
			g.tiles[k] = t
		}
		g.mu.Unlock()
	}
	t.once.Do(func() { t.fill(k, g.solids) })
	return t
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

// fill reads the tile's columns.
func (t *tile) fill(k column, solids []solid) {
	x0, y0 := k.x*side, k.y*side
	for i := range solids {
		s := &solids[i]
		lox, hix := within(s.box.Min[0], s.box.Max[0], x0)
		loy, hiy := within(s.box.Min[1], s.box.Max[1], y0)
		for y := loy; y <= hiy; y++ {
			for x := lox; x <= hix; x++ {
				if sp, ok := s.in(column{x0 + x, y0 + y}); ok {
					t.spans[y*side+x] = append(t.spans[y*side+x], sp)
				}
			}
		}
	}
	for i, s := range t.spans {
		t.spans[i] = join(s)
	}
}

// within are the columns of a tile, first at from, that lo to hi touches.
func within(lo, hi float64, from int) (int, int) {
	return max(int(math.Floor(lo/cell))-from, 0), min(int(math.Floor(hi/cell))-from, side-1)
}

// join makes one span of those that touch.
func join(s []span) []span {
	slices.SortFunc(s, func(a, b span) int {
		if a.lo < b.lo {
			return -1
		}
		return 1
	})
	out := s[:0]
	for _, x := range s {
		if n := len(out); n > 0 && x.lo <= out[n-1].hi {
			if x.hi > out[n-1].hi {
				x.lo = out[n-1].lo
				out[n-1] = x
			}
			continue
		}
		out = append(out, x)
	}
	return out
}

// in is what the solid fills of a column, any part of it counting: a clip
// thinner than a column is not missed.
func (s *solid) in(c column) (span, bool) {
	x, y := c.middle()
	if s.planes == nil {
		return s.triangleIn(x, y)
	}
	out := span{lo: s.box.Min[2], hi: math.Inf(1), sky: s.sky}
	for _, p := range s.planes {
		// how far under the plane the column's nearest corner is
		d := p.D - p.N[0]*x - p.N[1]*y - cell/2*(math.Abs(p.N[0])+math.Abs(p.N[1]))
		switch {
		case p.N[2] > 1e-6:
			out.lo = max(out.lo, d/p.N[2])
		case p.N[2] < -1e-6:
			if z := d / p.N[2]; z < out.hi {
				out.hi, out.steep = z, -p.N[2] < flat
			}
		case d > -geom.Eps: // beside it, or only touching
			return span{}, false
		}
	}
	out.hi = min(out.hi, s.box.Max[2]) // two slopes meet lower than either goes in the column
	return out, out.lo <= out.hi+geom.Eps
}

// triangleIn is the heights of the part of a triangle that is in a column.
func (s *solid) triangleIn(x, y float64) (span, bool) {
	var a, b [7]mapfile.Vec3 // a corner more for each cut
	poly := cut(s.tri[:], 0, x-cell/2, 1, a[:0])
	poly = cut(poly, 0, x+cell/2, -1, b[:0])
	poly = cut(poly, 1, y-cell/2, 1, a[:0])
	poly = cut(poly, 1, y+cell/2, -1, b[:0])
	if len(poly) == 0 {
		return span{}, false
	}
	out := span{lo: math.Inf(1), hi: math.Inf(-1), sky: s.sky}
	for _, v := range poly {
		out.lo, out.hi = min(out.lo, v[2]), max(out.hi, v[2])
	}
	out.steep = math.Abs(geom.PlaneOf(s.tri).N[2]) < flat
	return out, true
}

// cut appends to out the part of a polygon on one side of at along an axis:
// above it for keep 1, below for -1.
func cut(poly []mapfile.Vec3, axis int, at, keep float64, out []mapfile.Vec3) []mapfile.Vec3 {
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		da, db := (a[axis]-at)*keep, (b[axis]-at)*keep
		if da >= 0 {
			out = append(out, a)
		}
		if da*db < 0 {
			t := da / (da - db)
			var v mapfile.Vec3
			for k := range v {
				v[k] = a[k] + t*(b[k]-a[k])
			}
			out = append(out, v)
		}
	}
	return out
}
