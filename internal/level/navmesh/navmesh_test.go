package navmesh

import (
	"math"
	"reflect"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

type vec = mapfile.Vec3

// square is a flat face, 100 a side from x, y.
func square(x, y, z float64, beside ...int) hkt.Face {
	return hkt.Face{Corners: []vec{{x, y, z}, {x + 100, y, z}, {x + 100, y + 100, z}, {x, y + 100, z}}, Beside: beside}
}

func box(lo, hi vec) geom.Box { return geom.Box{Min: lo, Max: hi, Ok: true} }

// Faces beside one another are one piece, those a traversal joins too, and the
// piece with the most of them comes first.
func TestPieces(t *testing.T) {
	m := New(&hkt.Mesh{Links: []hkt.Link{{A: 4, B: 1}}, Faces: []hkt.Face{
		square(0, 0, 0), square(200, 0, 0, 2), square(300, 0, 10, 1), square(0, 500, 0), square(900, 0, 50)}})
	want := []Piece{{3, box(vec{200, 0, 0}, vec{1000, 100, 50})}, {1, box(vec{0, 0, 0}, vec{100, 100, 0})}, {1, box(vec{0, 500, 0}, vec{100, 600, 0})}}
	if !reflect.DeepEqual(m.Pieces, want) {
		t.Errorf("%+v\nwant %+v", m.Pieces, want)
	}
	if got := m.Around(vec{950, 50, 50}, 1); len(got) != 1 || got[0].Piece != 0 {
		t.Errorf("the face a traversal joins: %+v", got)
	}
	if got := New(&hkt.Mesh{}); got.Pieces == nil || len(got.Pieces) != 0 {
		t.Errorf("no face: %+v", got.Pieces)
	}
}

func TestAround(t *testing.T) {
	m := New(&hkt.Mesh{Seeds: []vec{{50, 50, 4}, {50, 50, 200}}, Links: []hkt.Link{{A: 0, B: 2}, {A: 1, B: 2}},
		Faces: []hkt.Face{square(130, 0, 40), square(0, 0, -20), square(0, 0, 500)}})
	p := vec{100, 50, 0}
	got := m.Around(p, 50)
	if len(got) != 2 || got[0].Off != 0 || got[0].Up != -20 || got[1].Off != 30 || got[1].Up != 40 || !reflect.DeepEqual(got[1].Corners, m.Faces[0].Corners) {
		t.Errorf("the nearest first, one 50 away kept: %+v", got)
	}
	if got := m.Around(p, 49.9); len(got) != 1 {
		t.Errorf("within 49.9: %+v", got)
	}
	above := box(vec{0, 0, 500}, vec{100, 100, 500})
	if got, want := m.Crossings(p, 20), []Crossing{{box(vec{0, 0, -20}, vec{100, 100, -20}), above}}; !reflect.DeepEqual(got, want) {
		t.Errorf("traversals: %+v, want %+v", got, want)
	}
	if got := m.Crossings(vec{50, 50, 500}, 1); len(got) != 2 {
		t.Errorf("from their other face: %+v", got)
	}
	if got := m.SeedsNear(vec{50, 50, 0}, 4); !reflect.DeepEqual(got, []vec{{50, 50, 4}}) {
		t.Errorf("seeds: %v", got)
	}
}

func TestReach(t *testing.T) {
	faces := [][]vec{
		{{0, 0, 0}, {100, 0, 50}, {100, 100, 50}, {0, 100, 0}},                   // goes up along x
		{{0, 300, 0}, {0, 200, 0}, {50, 200, 0}},                                 // the other way round
		{{500, 0, 0}, {500, 0, 0}, {600, 0, 0}},                                  // no area
		{{1000, 1000, 10}, {1100, 1000, 60}, {1100, 1100, 90}, {1000, 1100, 40}}, // goes up both ways
		{{2000, 0, 0}, {2100, 0, 0}, {2000, 100, 0}},
	}
	for _, c := range []struct {
		face int
		p    vec
		d, z float64
	}{
		{0, vec{50, 50, 9}, 0, 25}, {0, vec{90, 50, 0}, 0, 45}, {0, vec{111, 50, 0}, 11, 50}, {0, vec{-3, -4, 0}, 5, 0}, {0, vec{90, -5, 0}, 5, 45},
		{1, vec{10, 210, 0}, 0, 0}, {2, vec{550, 11, 0}, 11, 0}, {2, vec{620, 0, 0}, 20, 0}, {3, vec{1030, 1060, 0}, 0, 43}, {4, vec{2040, 40, 0}, 0, 0}, {4, vec{2060, 60, 0}, math.Sqrt(200), 0},
	} {
		if d, z := reach(faces[c.face], c.p); math.Abs(d-c.d) > 1e-9 || math.Abs(z-c.z) > 1e-9 {
			t.Errorf("face %d from %v: %g off at %g, want %g at %g", c.face, c.p, d, z, c.d, c.z)
		}
	}
	if d, _ := reach(nil, vec{}); !math.IsInf(d, 1) {
		t.Errorf("a face with no corner is %g off", d)
	}
}
