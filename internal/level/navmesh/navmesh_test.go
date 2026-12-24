package navmesh

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/hkt/hkttest"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/bounds"
)

type vec = mapfile.Vec3

// room is a rectangle of mesh.
func room(x1, y1, x2, y2, z float64) [2]vec { return [2]vec{{x1, y1, z}, {x2, y2, z}} }

func meshOf(t *testing.T, links [][2]int, seeds []vec, rooms ...[2]vec) *hkt.Mesh {
	t.Helper()
	m, err := hkt.Read(hkttest.Mesh(rooms, links, seeds...))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// brush is a box of a material.
func brush(material string, lo, hi vec) string {
	s := "{\nguid \"{5EC8DE46-0000-0000-0000-000000000000}\"\n"
	for axis := range 3 {
		for side, at := range []float64{lo[axis], hi[axis]} {
			var p [3]vec
			for i := range p {
				p[i][axis] = at
			}
			p[1+side][(axis+1)%3], p[2-side][(axis+2)%3] = 1, 1
			s += fmt.Sprintf(" ( %g %g %g ) ( %g %g %g ) ( %g %g %g ) %s 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0\n",
				p[0][0], p[0][1], p[0][2], p[1][0], p[1][1], p[1][2], p[2][0], p[2][1], p[2][2], material)
		}
	}
	return s + "}\n"
}

// hall is a floor from -400 -200 to 400 200 at 0, walled in, the players' start
// at its left, and the entities given, "key=value key=value" each.
func hall(t *testing.T, entities ...string) (mapSource, path string) {
	t.Helper()
	s := "iwmap 4\n{\n\"classname\" \"worldspawn\"\n" + brush("caulk", vec{-416, -216, -16}, vec{416, 216, 0}) +
		brush("clip", vec{-416, -216, 0}, vec{-400, 216, 128}) + brush("clip", vec{400, -216, 0}, vec{416, 216, 128}) +
		brush("clip", vec{-416, -216, 0}, vec{416, -200, 128}) + brush("clip", vec{-416, 200, 0}, vec{416, 216, 128}) + "}\n"
	for _, e := range entities {
		s += "{\n"
		for _, kv := range strings.Split(e, ",") {
			k, v, _ := strings.Cut(kv, "=")
			s += fmt.Sprintf("%q %q\n", k, v)
		}
		s += "}\n"
	}
	root := t.TempDir()
	p := filepath.Join(root, "zm_a.map")
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, p
}

const start = "classname=info_player_start,origin=-200 0 8"

func riser(at, way string) string {
	return "classname=script_struct,script_noteworthy=riser_location,script_string=" + way + ",origin=" + at
}

func solid(string) bounds.Material { return bounds.Material{Stops: true} }

func check(t *testing.T, m *hkt.Mesh, entities ...string) *Report {
	t.Helper()
	src, path := hall(t, append([]string{start}, entities...)...)
	r, err := Check(src, path, m, solid)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAWholeMeshHasNothingToSay(t *testing.T) {
	r := check(t, meshOf(t, nil, nil, room(-400, -200, 400, 200, 0)), riser("300 0 0", "find_flesh"))
	if r.Floor < 280000 || r.Floor > 300000 || r.Covered != r.Floor || r.Bare != nil || r.Islands != nil || r.Lost != nil || r.Spawns != 1 || !reflect.DeepEqual(r.Files, []string{"zm_a.map"}) {
		t.Errorf("%+v", r)
	}
}

func TestFloorWithNoMesh(t *testing.T) {
	rooms := [][2]vec{room(-400, -200, 0, 200, 0), room(24, -200, 200, 200, 0)} // a strip 24 wide between them is no stretch
	for name, c := range map[string]struct {
		seeds []vec
		want  bool
	}{"no seed": {nil, false}, "a seed": {[]vec{{304, 8, 4}}, true}, "a seed under the floor": {[]vec{{304, 8, -30}}, false}, "a seed on the mesh": {[]vec{{-200, 0, 0}}, false}} {
		r := check(t, meshOf(t, [][2]int{{0, 1}}, c.seeds, rooms...))
		if len(r.Bare) != 1 {
			t.Fatalf("%s: %+v", name, r.Bare)
		}
		b := r.Bare[0]
		// from 12 past the mesh to a body's radius from the wall
		if b.Seeded != c.want || b.Box.Min != (vec{216, -184, 0}) || b.Box.Max != (vec{384, 184, 0}) || b.Width != 168 || b.Area != 22*47*64 || b.At[0] < 288 || b.At[0] > 312 {
			t.Errorf("%s: %+v", name, b)
		}
		if share := r.Covered / r.Floor; share < 0.75 || share > 0.79 || r.Islands != nil {
			t.Errorf("%s: %g of the floor, islands %v", name, share, r.Islands)
		}
	}
}

func TestRoomsNothingJoins(t *testing.T) {
	left, right := room(-400, -200, 0, 200, 0), room(40, -200, 400, 200, 0)
	risers := []string{riser("200 0 0", "find_flesh"), riser("300 0 0", "a_window"), riser("-300 0 0", "find_flesh")}
	r := check(t, meshOf(t, nil, nil, left, right), risers...)
	if len(r.Islands) != 1 || r.Lost != nil || r.Spawns != 3 {
		t.Fatalf("%+v", r)
	}
	if i := r.Islands[0]; i.Spawns != 2 || !i.Near || math.Round(i.Gap) != 40 || math.Abs(i.At[0]-20) < 19 || math.Abs(i.At[0]-20) > 21 || i.Box.Min[0] != 32 || i.Box.Max[0] != 384 {
		t.Errorf("the smaller room: %+v", i)
	}
	if r := check(t, meshOf(t, [][2]int{{1, 0}}, nil, left, right), risers...); r.Islands != nil {
		t.Errorf("a traversal joins them: %+v", r.Islands)
	}
	if r := check(t, meshOf(t, nil, nil, left, room(140, -200, 400, 200, 0), room(90, -40, 140, 40, 400))); len(r.Islands) != 1 || r.Islands[0].Near {
		t.Errorf("140 apart: %+v", r.Islands)
	}
	// the nearest is a corner of the larger piece, by the side of the smaller
	r = check(t, meshOf(t, [][2]int{{0, 1}}, nil, room(-400, -200, -80, 200, 0), room(-80, 0, 0, 40, 0), right))
	if len(r.Islands) != 1 || math.Round(r.Islands[0].Gap) != 40 || math.Round(r.Islands[0].At[0]) != 0 {
		t.Errorf("a corridor that stops at the right room's side: %+v", r.Islands)
	}
	// the piece between them is too small to count, and is no room the gap leads to
	r = check(t, meshOf(t, nil, nil, left, right, room(8, 0, 32, 24, 0)))
	if len(r.Islands) != 1 || math.Round(r.Islands[0].Gap) != 40 {
		t.Errorf("a pocket between the rooms: %+v", r.Islands)
	}
}

func TestSpawnsWhoseZombiesDoNotCome(t *testing.T) {
	r := check(t, meshOf(t, nil, nil, room(-400, -200, 200, 200, 0), room(1000, 0, 1100, 100, 0)),
		riser("250 0 0", "find_flesh"), riser("-300 0 21", "find_flesh"), riser("-300 0 19", "find_flesh"), riser("0 0 900", "find_flesh"),
		riser("1050 50 0", "find_flesh"), riser("1050 50 0", "a_window"),
		"classname=script_struct,script_noteworthy=dog_location red_zone,origin=211 0 0",
		"classname=script_struct,script_noteworthy=dog_location,origin=213 0 0",
		"classname=script_struct,script_noteworthy=faller_location,origin=0 0 900", "classname=script_struct,script_noteworthy=wasp_location,origin=0 0 900",
		"classname=script_struct,script_noteworthy=red_zone,origin=0 0 900", "classname=script_origin,script_noteworthy=riser_location,origin=0 0 900")
	var got []string
	for _, l := range r.Lost {
		got = append(got, fmt.Sprintf("%s %.0f: %.0f %v", l.Kind, l.From.Origin()[0], l.Off, l.Cut))
	}
	want := []string{"riser_location 250: 50 false", "riser_location -300: 0 false", "riser_location 0: 0 false", "riser_location 1050: 0 true", "dog_location 213: 13 false"}
	if !reflect.DeepEqual(got, want) || r.Spawns != 8 {
		t.Errorf("%d spawns, lost %q\nwant %q", r.Spawns, got, want)
	}
}

func TestPlayersOnNoMeshAtAll(t *testing.T) {
	r := check(t, meshOf(t, nil, nil, room(1000, 0, 1100, 100, 0), room(1200, 0, 1300, 100, 0)), riser("1250 50 0", "find_flesh"))
	if r.Covered != 0 || len(r.Bare) != 1 || r.Bare[0].Width != 376 || r.Islands != nil || len(r.Lost) != 1 || !r.Lost[0].Cut {
		t.Errorf("%+v", r)
	}
	src, path := hall(t)
	if _, err := Check(src, path, meshOf(t, nil, nil), solid); !errors.Is(err, bounds.ErrNoStart) {
		t.Errorf("a map with no spawn: %v", err)
	}
}

func TestUnder(t *testing.T) {
	m := New(&hkt.Mesh{Faces: []hkt.Face{
		{Corners: []vec{{0, 0, 0}, {100, 0, 50}, {100, 100, 50}, {0, 100, 0}}}, // goes up along x
		{Corners: []vec{{0, 300, 0}, {0, 200, 0}, {50, 200, 0}}},               // the other way round
		{Corners: []vec{{500, 0, 0}, {500, 0, 0}, {600, 0, 0}}},                // no area
		{},
		{Corners: []vec{{1000, 1000, 10}, {1100, 1000, 60}, {1100, 1100, 90}, {1000, 1100, 40}}}, // goes up both ways
		{Corners: []vec{{2000, 0, 0}, {2100, 0, 0}, {2000, 100, 0}}},
	}})
	for p, want := range map[vec]int{
		{50, 50, 25}: 0, {50, 50, 45}: 0, {50, 50, 46}: -1, {50, 50, 5}: 0, {50, 50, 4}: -1, {90, 50, 45}: 0,
		{111, 50, 50}: 0, {112, 50, 50}: -1, {111, 50, 71}: -1, {-11, -4, 0}: 0, {-11, -11, 0}: -1,
		{10, 210, 0}: 1, {40, 290, 0}: -1, {550, 11, 0}: 2, {550, 0, 0}: 2, {620, 0, 0}: -1,
		{90, -5, 45}: 0, {1030, 1060, 62}: 4, {1030, 1060, 64}: -1, {1030, 1060, 24}: 4, {1030, 1060, 22}: -1, {2040, 40, 0}: 5, {2060, 60, 0}: -1,
	} {
		if got := m.under(p); got != want {
			t.Errorf("under %v is %d, want %d", p, got, want)
		}
	}
}

// The way between two pieces can start from a corner of either, up a step or two.
func TestGapFromACornerOfThePieceApart(t *testing.T) {
	m := New(&hkt.Mesh{Faces: []hkt.Face{
		{Corners: []vec{{0, 0, 0}, {100, 0, 0}, {100, 100, 0}, {0, 100, 0}}},
		{Corners: []vec{{130, 50, 30}, {230, 0, 30}, {230, 100, 30}}},
	}})
	for part := range 2 {
		if width, at, ok := m.gap(part, map[int]bool{0: true, 1: true}); !ok || width != 30 || at != (vec{130, 50, 30}) {
			t.Errorf("from piece %d: %g at %v, %v", part, width, at, ok)
		}
	}
}

// Floors one above another are stretches of their own, and those a step apart
// one.
func TestUncoveredTellsStoreysApart(t *testing.T) {
	var floor []vec
	square := func(n int, z float64) {
		for x := range n {
			for y := range n {
				floor = append(floor, vec{float64(x * Every), float64(y * Every), z})
			}
		}
	}
	square(5, 0)
	square(3, 200)
	square(3, 220)
	got := New(&hkt.Mesh{}).uncovered(floor, []vec{{8, 8, 240}})
	if len(got) != 2 || got[0].Width != 40 || got[0].Area != 25*64 || got[0].At != (vec{16, 16, 0}) || got[0].Seeded || got[1].Width != 24 || got[1].Area != 18*64 || got[1].At[0] != 8 || !got[1].Seeded {
		t.Errorf("%+v", got)
	}
}
