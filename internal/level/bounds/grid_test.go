package bounds

import (
	"math"
	"reflect"
	"testing"

	"github.com/McReaper/t7_companion/internal/level/geom"
)

func planesSolid(planes ...geom.Plane) *solid {
	s := &solid{planes: planes}
	for _, v := range geom.Vertices(planes) {
		s.box.Add(v)
	}
	return s
}

// cube is 10 a side from the origin.
func cube(more ...geom.Plane) *solid {
	return planesSolid(append([]geom.Plane{{N: vec{1, 0, 0}}, {N: vec{0, 1, 0}}, {N: vec{0, 0, 1}},
		{N: vec{-1, 0, 0}, D: -10}, {N: vec{0, -1, 0}, D: -10}, {N: vec{0, 0, -1}, D: -10}}, more...)...)
}

// slant is a plane whose normal is along n.
func slant(n, through vec) geom.Plane {
	l := math.Sqrt(geom.Dot(n, n))
	n = vec{n[0] / l, n[1] / l, n[2] / l}
	return geom.Plane{N: n, D: geom.Dot(n, through)}
}

func TestWhatASolidFillsOfAColumn(t *testing.T) {
	for name, c := range map[string]struct {
		s      *solid
		at     column
		lo, hi float64
		steep  bool
	}{
		"a box":                  {cube(), column{0, 4}, 0, 10, false},
		"beside it":              {cube(), column{5, 0}, 1, 0, false},
		"beside it, further":     {cube(), column{-1, 0}, 1, 0, false},
		"under a gentle slope":   {cube(slant(vec{-1, 0, -2}, vec{0, 0, 8})), column{1, 0}, 0, 7, false},                                    // z ≤ 8 - x/2, 2 the column's highest
		"under a steep slope":    {cube(slant(vec{-2, 0, -1}, vec{4, 0, 0})), column{0, 0}, 0, 8, true},                                     // z ≤ 8 - 2x
		"over a slope":           {cube(slant(vec{0, 1, 2}, vec{0, 0, 8})), column{0, 2}, 5, 10, false},                                     // z ≥ 8 - y/2, 6 the column's lowest
		"under a ridge":          {cube(slant(vec{-2, 0, -1}, vec{5, 0, 8}), slant(vec{2, 0, -1}, vec{5, 0, 8})), column{2, 0}, 0, 8, true}, // its top at x 5
		"past the slope's foot":  {cube(slant(vec{-2, 0, -1}, vec{4, 0, 0})), column{2, 0}, 0, 0, true},                                     // they meet at x 4
		"well past it":           {cube(slant(vec{-2, 0, -1}, vec{4, 0, 0})), column{3, 0}, 1, 0, false},
		"a sheet that goes up":   {&solid{tri: [3]vec{{0, 0, 0}, {8, 0, 8}, {0, 8, 0}}}, column{1, 0}, 2, 4, false},
		"one that goes up north": {&solid{tri: [3]vec{{0, 0, 0}, {8, 0, 0}, {0, 8, 8}}}, column{0, 1}, 2, 4, false},
		"its far corner":         {&solid{tri: [3]vec{{0, 0, 0}, {8, 0, 8}, {0, 8, 0}}}, column{3, 0}, 6, 8, false},
		"cut across by its side": {&solid{tri: [3]vec{{0, 0, 0}, {8, 0, 8}, {0, 8, 0}}}, column{1, 2}, 2, 4, false},
		"past its side":          {&solid{tri: [3]vec{{0, 0, 0}, {8, 0, 8}, {0, 8, 0}}}, column{3, 3}, 1, 0, false},
		"a sheet too steep":      {&solid{tri: [3]vec{{0, 0, 0}, {4, 0, 8}, {0, 8, 0}}}, column{0, 1}, 0, 4, true},
		"a sheet upright":        {&solid{tri: [3]vec{{1, 0, 0}, {1, 8, 0}, {1, 0, 8}}}, column{0, 1}, 0, 6, true},
		"lying, wound back":      {&solid{tri: [3]vec{{0, 0, 3}, {0, 8, 3}, {8, 0, 3}}}, column{0, 0}, 3, 3, false},
	} {
		got, ok := c.s.in(c.at)
		if c.lo > c.hi {
			if ok {
				t.Errorf("%s: %+v, want nothing", name, got)
			}
			continue
		}
		if !ok || math.Abs(got.lo-c.lo) > 1e-9 || math.Abs(got.hi-c.hi) > 1e-9 || got.steep != c.steep {
			t.Errorf("%s: %+v %v, want %g to %g, steep %v", name, got, ok, c.lo, c.hi, c.steep)
		}
	}
}

func TestSpansThatTouchAreOne(t *testing.T) {
	got := join([]span{{lo: 20, hi: 21}, {lo: 3, hi: 8, steep: true}, {lo: 0, hi: 5, sky: true}, {lo: 10, hi: 12, sky: true}, {lo: 11, hi: 11.5, steep: true}, {lo: 8, hi: 9}})
	want := []span{{lo: 0, hi: 9}, {lo: 10, hi: 12, sky: true}, {lo: 20, hi: 21}} // each its top's
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
}

func TestATileReadsItsOwnColumns(t *testing.T) {
	s := *cube()
	for _, move := range []vec{{}, {500, 0, 0}, {-500, 300, 0}, {-128, -128, 0}, {-130, -2, 0}} {
		m := s
		m.planes = nil
		for _, p := range s.planes {
			m.planes = append(m.planes, geom.Plane{N: p.N, D: p.D + geom.Dot(p.N, move)})
		}
		m.box = geom.Box{Min: vec{move[0], move[1], 0}, Max: vec{move[0] + 10, move[1] + 10, 10}, Ok: true}
		r := reader{grid: &grid{solids: []solid{m}, tiles: map[column]*tile{}}}
		at, n := columnAt(move), 0
		for y := at.y - 70; y < at.y+75; y++ {
			for x := at.x - 70; x < at.x+75; x++ {
				tl, i := r.at(column{x, y})
				in := x >= at.x && x < at.x+5 && y >= at.y && y < at.y+5
				if (len(tl.spans[i]) == 1) != in {
					n++
				}
			}
		}
		if n > 0 {
			t.Errorf("moved by %v: %d columns wrong", move, n)
		}
	}
}

func TestABodyIsInABrushItsBoxMeets(t *testing.T) {
	corner := cube(slant(vec{1, 1, 0}, vec{10, 0, 0})) // cut from its corner at the origin: x + y ≥ 10
	under := cube(slant(vec{1, 0, -1}, vec{0, 0, 0}))  // z ≤ x
	for name, c := range map[string]struct {
		s            *solid
		x, y, lo, hi float64
		want         bool
	}{
		"inside":             {cube(), 5, 5, 2, 74, true},
		"west of it":         {cube(), -15.5, 5, 2, 74, false},
		"at its west side":   {cube(), -14.5, 5, 2, 74, true},
		"east of it":         {cube(), 25.5, 5, 2, 74, false},
		"at its east side":   {cube(), 24.5, 5, 2, 74, true},
		"south of it":        {cube(), 5, -15.5, 2, 74, false},
		"at its south side":  {cube(), 5, -14.5, 2, 74, true},
		"north of it":        {cube(), 5, 25.5, 2, 74, false},
		"at its north side":  {cube(), 5, 24.5, 2, 74, true},
		"over it":            {cube(), 5, 5, 10.5, 82, false},
		"on it":              {cube(), 5, 5, 9.5, 82, true},
		"under it":           {cube(), 5, 5, -80, -0.5, false},
		"its head in it":     {cube(), 5, 5, -71, 0.5, true},
		"by the cut corner":  {corner, -11, -11, 2, 74, false}, // its own corner at 4, 4
		"in the cut corner":  {corner, -9, -9, 2, 74, true},
		"over the slope":     {under, -12, 5, 4, 76, false}, // its east side at 3, where the brush goes up to 3
		"through the slope":  {under, -12, 5, 2, 74, true},
		"falling through it": {under, -12, 5, math.Inf(-1), 74, true},
	} {
		if got := c.s.touches(c.x, c.y, c.lo, c.hi); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestACurveGoesHalfwayToItsMiddlePoint(t *testing.T) {
	got := bendLine([]vec{{0, 0, 0}, {4, 8, 0}, {8, 0, 0}, {12, 0, 8}, {16, 0, 0}})
	want := []vec{{0, 0, 0}, {2, 3, 0}, {4, 4, 0}, {6, 3, 0}, {8, 0, 0}, {10, 0, 3}, {12, 0, 4}, {14, 0, 3}, {16, 0, 0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v\nwant %v", got, want)
	}
	flat := func(rows, columns int) (out [][]vec) {
		for i := range rows {
			var row []vec
			for j := range columns {
				row = append(row, vec{float64(i), float64(j), 0})
			}
			out = append(out, row)
		}
		return out
	}
	for _, c := range [][4]int{{3, 5, 5, 9}, {5, 3, 9, 5}, {3, 4, 3, 4}, {4, 3, 4, 3}} { // the last two aren't curves both ways
		rows := bend(flat(c[0], c[1]))
		if len(rows) != c[2] || len(rows[0]) != c[3] || len(rows[len(rows)-1]) != c[3] {
			t.Errorf("%d by %d points: %d by %d, want %d by %d", c[0], c[1], len(rows), len(rows[0]), c[2], c[3])
		}
	}
}
