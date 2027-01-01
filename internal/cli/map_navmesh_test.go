package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/d3dbsp/d3dbsptest"
	"github.com/McReaper/t7_companion/internal/format/hkt/hkttest"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

// navmeshRoot is an install with the map zm_a and its compiled navmesh: two
// rooms, a third a traversal joins to the first, and a seed.
func navmeshRoot(t *testing.T) (root, compiled string) {
	t.Helper()
	root = radiantRoot(t)
	rooms := [][2]mapfile.Vec3{{{300, 0, 0}, {400, 100, 0}}, {{0, 0, 0}, {100, 100, 0}}, {{0, 0, 200}, {100, 100, 200}}}
	compiled = filepath.Join(root, "share", "raw", "maps", "zm", "zm_a_navmesh.hkt")
	for p, b := range map[string][]byte{compiled: hkttest.Mesh(rooms, [][2]int{{1, 2}}, mapfile.Vec3{50, 50, 4}), filepath.Join(root, "map_source", "zm", "zm_a.map"): []byte("iwmap 4\n")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, compiled
}

// Both surfaces read the mesh, with no Radiant.
func TestMapNavmeshOnBothSurfaces(t *testing.T) {
	root, compiled := navmeshRoot(t)
	onMachine(t)
	c, _ := mcpClient(t)
	low, high := [][]float64{{0, 0, 0}, {100, 100, 0}}, [][]float64{{0, 0, 200}, {100, 100, 200}}
	base := mapNavmeshOut{Map: "zm_a.map", Compiled: savedAt(compiled), Saved: savedAt(filepath.Join(root, "map_source", "zm", "zm_a.map")), Faces: 3, Traversals: 1, Seeds: 1}
	whole, near, wide := base, base, base
	whole.Pieces = []navPiece{{1, 2, [][]float64{{0, 0, 0}, {100, 100, 200}}}, {2, 1, [][]float64{{300, 0, 0}, {400, 100, 0}}}}
	face := navFace{1, 20, -10, [][]float64{{0, 0, 0}, {100, 0, 0}, {100, 100, 0}, {0, 100, 0}}}
	near.Near = &navNear{Faces: []navFace{face}, Traversals: [][][][]float64{{low, high}}}
	wide.Near = &navNear{Faces: []navFace{face, {2, 180, -10, [][]float64{{300, 0, 0}, {400, 0, 0}, {400, 100, 0}, {300, 100, 0}}}, {1, 20, 190, [][]float64{{0, 0, 200}, {100, 0, 200}, {100, 100, 200}, {0, 100, 200}}}},
		Traversals: near.Near.Traversals, Seeds: [][]float64{{50, 50, 4}}}
	for name, tc := range map[string]struct {
		near   string
		radius float64
		want   mapNavmeshOut
	}{"the pieces": {"", 0, whole}, "near a point": {"120,50,10", 30, near}, "at the default radius": {"120 50 10", 0, wide}} {
		args, flags := map[string]any{"map": "zm_a", "tools_path": root}, []string{"navmesh", "--tools-path", root, "zm_a"}
		if tc.near != "" {
			args["near"], flags = tc.near, append(flags, "--near", tc.near)
		}
		if tc.radius != 0 {
			args["radius"], flags = tc.radius, append(flags, "--radius", "30")
		}
		text, isErr := call(t, c, "map_navmesh", args)
		var got mapNavmeshOut
		if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: map_navmesh: %v\n got %s\nwant %+v", name, err, text, tc.want)
		}
		cmd := newMapCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs(flags)
		got = mapNavmeshOut{}
		if err := cmd.Execute(); err != nil || json.Unmarshal([]byte(out.String()), &got) != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: map navmesh: %v\n%s", name, err, out.String())
		}
	}
}

// compiledMap writes zm_a's compiled map, with the entities its lines give: a
// classname, an origin and the rest as written.
func compiledMap(t *testing.T, root string, lines ...string) string {
	t.Helper()
	var all strings.Builder
	all.WriteString("{\n\"classname\" \"worldspawn\"\n}\n")
	for _, l := range lines {
		f := strings.SplitN(l, "|", 3)
		fmt.Fprintf(&all, "{\n\"classname\" %q\n\"origin\" %q\n%s}\n", f[0], f[1], f[2])
	}
	p := filepath.Join(root, "share", "raw", "maps", "zm", "zm_a.d3dbsp")
	if err := os.WriteFile(p, d3dbsptest.Map(all.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const respawn = "script_struct|%s|\"targetname\" \"initial_spawn_points\"\n\"guid\" \"0F00A1BC\"\n"

func TestMapNavmeshLaysTheSpawnsOnBothSurfaces(t *testing.T) {
	root, _ := navmeshRoot(t)
	bsp := compiledMap(t, root, "info_player_start|50 50 40|", fmt.Sprintf(respawn, "430 50 10"), fmt.Sprintf(respawn, "9000 0 0"))
	num := func(x float64) *float64 { return &x }
	want := []navGroup{
		{Kind: "initial_spawn_points", None: 30.5, Count: 1, Places: []navPlace{{At: []float64{430, 50, 10}, ID: "0f00a1bc", Name: "initial_spawn_points"}}},
		{Kind: "info_player_start", Piece: 1, Count: 1, Places: []navPlace{{At: []float64{50, 50, 40}, Off: num(0), Up: num(-40)}}},
	}
	all := []navGroup{
		{Kind: "initial_spawn_points", None: 256, Count: 1, Places: []navPlace{{At: []float64{9000, 0, 0}, ID: "0f00a1bc", Name: "initial_spawn_points"}}}, want[1],
		{Kind: "initial_spawn_points", Piece: 2, Count: 1, Places: []navPlace{{At: []float64{430, 50, 10}, Off: num(30), Up: num(-10), ID: "0f00a1bc", Name: "initial_spawn_points"}}},
	}
	c, _ := mcpClient(t)
	text, isErr := call(t, c, "map_navmesh", map[string]any{"map": "zm_a", "tools_path": root, "spawns": true})
	var got mapNavmeshOut
	if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || !reflect.DeepEqual(got.Spawns, all) || len(got.Pieces) != 2 || got.Entities != savedAt(bsp) || got.Near != nil {
		t.Errorf("map_navmesh: %v\n%s", err, text)
	}
	cmd := newMapCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"navmesh", "--tools-path", root, "zm_a", "--spawns", "--radius", "40.5"})
	got = mapNavmeshOut{}
	want[0].Places[0].At, want[0].None = []float64{9000, 0, 0}, 40.5
	want = append(want, all[2])
	if err := cmd.Execute(); err != nil || json.Unmarshal([]byte(out.String()), &got) != nil || !reflect.DeepEqual(got.Spawns, want) {
		t.Errorf("map navmesh --spawns: %v\n%s", err, out.String())
	}
}

func TestMapNavmeshKeepsManySpawnsShort(t *testing.T) {
	root, _ := navmeshRoot(t)
	var lines []string
	for i := range maxNavmeshLines + 2 {
		lines = append(lines, fmt.Sprintf(respawn, fmt.Sprintf("50 50 %d", i)), fmt.Sprintf(respawn, "9000 0 0"))
	}
	compiledMap(t, root, lines...)
	out, err := mapNavmesh(root, "zm_a", "", true, 0)
	if err != nil || len(out.Spawns) != 2 || out.MoreSpawns != "" {
		t.Fatalf("%v %+v", err, out)
	}
	none, on := out.Spawns[0], out.Spawns[1]
	if none.Count != maxNavmeshLines+2 || len(none.Places) != maxNavmeshLines || on.Count != maxNavmeshLines+2 || len(on.Places) != spawnPlaces || *on.Places[0].Up != -(maxNavmeshLines+1) {
		t.Errorf("%+v", out.Spawns)
	}
	lines = nil
	for i := range maxSpawnGroups + 3 {
		lines = append(lines, fmt.Sprintf("mp_%02d_spawn|50 50 0|", i))
	}
	compiledMap(t, root, lines...)
	if out, err = mapNavmesh(root, "zm_a", "", true, 0); err != nil || len(out.Spawns) != maxSpawnGroups || out.MoreSpawns != "3 more groups" {
		t.Errorf("%v %d %q", err, len(out.Spawns), out.MoreSpawns)
	}
	compiledMap(t, root)
	if out, err = mapNavmesh(root, "zm_a", "", true, 0); err != nil || out.Spawns == nil || len(out.Spawns) != 0 {
		t.Errorf("a map with no spawn: %v %+v", err, out)
	}
}

func TestMapNavmeshSaysWhyItCantReadTheSpawns(t *testing.T) {
	root, _ := navmeshRoot(t)
	if _, err := mapNavmesh(root, "zm_a", "0 0 0", true, 0); err == nil || !strings.Contains(err.Error(), "give one") {
		t.Errorf("near and spawns: %v", err)
	}
	if _, err := mapNavmesh(root, "zm_a", "", true, 0); err == nil || !strings.Contains(err.Error(), "the spawns are read from the compiled map") {
		t.Errorf("no compiled map: %v", err)
	}
	if err := os.WriteFile(compiledMap(t, root), []byte("no map"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mapNavmesh(root, "zm_a", "", true, 0); err == nil || !strings.Contains(err.Error(), "zm_a.d3dbsp: d3dbsp: not a compiled map") {
		t.Errorf("another file in its place: %v", err)
	}
}

func TestMapNavmeshStopsAtTwentyLines(t *testing.T) {
	root, compiled := navmeshRoot(t)
	var rooms [][2]mapfile.Vec3
	for i := range maxNavmeshLines + 3 {
		x := float64(200 * i)
		rooms = append(rooms, [2]mapfile.Vec3{{x, 0, 0}, {x + 100, 100, 0}})
	}
	if err := os.WriteFile(compiled, hkttest.Mesh(rooms, nil), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := mapNavmesh(root, "zm_a", "", false, 0); err != nil || len(out.Pieces) != maxNavmeshLines || out.More != "3 more pieces, none with more faces" {
		t.Errorf("%v %+v", err, out)
	}
	if out, err := mapNavmesh(root, "zm_a", "0 0 0", false, 1e6); err != nil || len(out.Near.Faces) != maxNavmeshLines || out.More != "3 more: give a smaller radius" {
		t.Errorf("%v %+v", err, out)
	}
	if out, err := mapNavmesh(root, "zm_a", "0 0 9000", false, 0); err != nil || out.Near.Faces == nil || len(out.Near.Faces) != 0 || out.More != "" {
		t.Errorf("no mesh there: %v %+v", err, out)
	}
}

func TestMapNavmeshSaysWhyItCantRead(t *testing.T) {
	root, compiled := navmeshRoot(t)
	for want, a := range map[string][3]string{"no mod-tools path": {"", "zm_a", ""}, "no map at": {root, "zm_nope", ""}, "test.map has no compiled navmesh": {root, "test.map", ""}, `near "here"`: {root, "zm_a", "here"}} {
		if _, err := mapNavmesh(a[0], a[1], a[2], false, 0); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", a, err, want)
		}
	}
	if err := os.WriteFile(compiled, []byte("no mesh"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mapNavmesh(root, "zm_a", "", false, 0); err == nil || !strings.Contains(err.Error(), "zm_a_navmesh.hkt: navmesh: not a Havok binary tag file") {
		t.Errorf("a file that holds no mesh: %v", err)
	}
	if err := os.Remove(compiled); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(compiled, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := mapNavmesh(root, "zm_a", "", false, 0); err == nil {
		t.Error("a folder in its place: no error")
	}
	if got := savedAt(filepath.Join(root, "gone")); got != "" {
		t.Errorf("a file that isn't there was saved at %q", got)
	}
}
