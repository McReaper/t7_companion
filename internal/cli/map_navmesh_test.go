package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/format/hkt/hkttest"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
	"github.com/McReaper/t7_companion/internal/level/navmesh"
)

// navmeshRoot is boundsRoot with a navmesh compiled for zm_edge, after it was
// saved: the left of its floor, and a strip at its right.
func navmeshRoot(t *testing.T) (root, compiled string) {
	t.Helper()
	root = boundsRoot(t)
	if err := os.MkdirAll(filepath.Join(root, "deffiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	compiled = filepath.Join(root, "share", "raw", "maps", "zm", "zm_edge_navmesh.hkt")
	if err := os.MkdirAll(filepath.Dir(compiled), 0o755); err != nil {
		t.Fatal(err)
	}
	rooms := [][2]mapfile.Vec3{{{-141, -141, 0}, {-20, 141, 0}}, {{100, -141, 0}, {141, 141, 0}}}
	if err := os.WriteFile(compiled, hkttest.Mesh(rooms, nil), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(compiled, later, later); err != nil {
		t.Fatal(err)
	}
	return root, compiled
}

// Both surfaces say what a compiled navmesh leaves out.
func TestMapNavmeshOnBothSurfaces(t *testing.T) {
	root, compiled := navmeshRoot(t)
	onMachine(t) // no Radiant
	c, _ := mcpClient(t)
	text, isErr := call(t, c, "map_navmesh", map[string]any{"map": "zm_edge", "tools_path": root})
	var got *mapNavmeshOut
	if err := json.Unmarshal([]byte(text), &got); err != nil || isErr {
		t.Fatalf("map_navmesh: %v\n%s", err, text)
	}
	gap := 120.0
	want := &mapNavmeshOut{Map: "zm_edge.map", Covered: got.Covered, NoMesh: []navBare{{At: got.NoMesh[0].At, Width: 88, Box: [][]float64{{-8, -136, 0}, {80, 136, 0}}}},
		CutOff: []navIsland{{Box: [][]float64{{88, -136, 0}, {136, 136, 0}}, Gap: &gap, GapAt: got.CutOff[0].GapAt}}, Lost: []navSpawn{}}
	if !reflect.DeepEqual(got, want) || got.Covered < 60 || got.Covered > 70 || got.NoMesh[0].At[0] < 32 || got.NoMesh[0].At[0] > 40 {
		t.Errorf("map_navmesh: %s", text)
	}

	run := func(args ...string) (string, error) {
		cmd := newMapCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"navmesh", "--tools-path", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("zm_edge")
	var same *mapNavmeshOut
	if json.Unmarshal([]byte(out), &same) != nil || !reflect.DeepEqual(got, same) || err != nil {
		t.Errorf("map navmesh: %v\n%s", err, out)
	}

	// a prefab saved since: the two don't tell of the same map
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(compiled, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(root, "map_source", "zm", "zm_edge.map"), old, old); err != nil {
		t.Fatal(err)
	}
	if out, err := run("zm/zm_edge.map"); err != nil || !strings.Contains(out, "_prefabs/floor.map was saved after this navmesh was compiled") {
		t.Errorf("a prefab saved since the compile: %v\n%s", err, out)
	}

	// a spawn point off the mesh, of the map itself: no prefab to name
	f, err := os.OpenFile(filepath.Join(root, "map_source", "zm", "zm_edge.map"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("{\n\"classname\" \"script_struct\"\n\"script_noteworthy\" \"riser_location\"\n\"origin\" \"0 0 900\"\n}\n")
	if err := errors.Join(err, f.Close()); err != nil {
		t.Fatal(err)
	}
	var lost *mapNavmeshOut
	if out, err := run("zm_edge"); err != nil || json.Unmarshal([]byte(out), &lost) != nil || len(lost.Lost) != 1 || lost.Lost[0].In != "" {
		t.Errorf("a spawn point of the map itself: %v\n%s", err, out)
	}
}

func TestMapNavmeshSaysWhyItCantLook(t *testing.T) {
	root, compiled := navmeshRoot(t)
	file := func(name string) string { return strings.Replace(compiled, "zm_edge", name, 1) }
	if err := os.WriteFile(file("zm_safe"), []byte("no mesh"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(compiled)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file("zm_bare"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file("zm_b"), 0o755); err != nil {
		t.Fatal(err)
	}
	for want, a := range map[string][2]string{"no mod-tools path": {"", "zm_edge"}, "no map at": {root, "zm_nope"}, "test.map has no compiled navmesh": {root, "test.map"},
		"zm_safe_navmesh.hkt: navmesh: not a Havok binary tag file": {root, "zm_safe"}, "zm_bare.map: no player spawn": {root, "zm_bare"}, "zm_b_navmesh.hkt": {root, "zm_b"}} {
		if _, err := mapNavmesh(a[0], a[1]); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", a, err, want)
		}
	}
}

func TestMapNavmeshAnswerSaysWhatItLeavesOut(t *testing.T) {
	// one spawn point in the map, one in the prefab it places
	root := t.TempDir()
	point := "{\nguid \"{5EC8DE46-0000-0000-0000-000000000000}\"\n\"classname\" \"script_struct\"\n\"origin\" \"8 0 0\"\n}\n"
	for file, text := range map[string]string{"a.map": point + "{\n\"classname\" \"misc_prefab\"\n\"model\" \"b.map\"\n}\n", "b.map": point} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("iwmap 4\n"+text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	at := map[string]mapsrc.Placed{}
	if _, err := mapsrc.Walk(root, filepath.Join(root, "a.map"), func(p mapsrc.Placed) {
		if p.Entity.Class() == "script_struct" {
			at[p.File] = p
		}
	}); err != nil {
		t.Fatal(err)
	}
	r := &navmesh.Report{Spawns: 9, Missing: []mapsrc.Missing{{Model: "_prefabs/gone.map"}}, Lost: []navmesh.Spawn{
		{From: at["a.map"], Kind: "riser_location", Off: 47.6}, {From: at["b.map"], Cut: true}, {From: at["a.map"]}}}
	for range maxNavmeshLines + 2 {
		r.Bare = append(r.Bare, navmesh.Bare{Seeded: true})
		r.Islands = append(r.Islands, navmesh.Island{Spawns: 2})
	}
	out := mapNavmeshAnswer(r, "a.map", "a.map")
	if len(out.NoMesh) != maxNavmeshLines || len(out.CutOff) != maxNavmeshLines || out.More != "4 more" || out.Covered != 0 || out.Spawns != 9 || len(out.Notes) != 1 || !out.NoMesh[0].Seeded || out.CutOff[0].Spawns != 2 || out.CutOff[0].Gap != nil {
		t.Errorf("%+v", out)
	}
	want := []navSpawn{{ID: "5ec8de46", At: []float64{8, 0, 0}, Kind: "riser_location", Why: "off the mesh, 48 units from it"},
		{ID: "5ec8de46", In: "b.map", At: []float64{8, 0, 0}, Why: "its piece of the mesh joins no floor players walk"},
		{ID: "5ec8de46", At: []float64{8, 0, 0}, Why: "no mesh anywhere near"}}
	if !reflect.DeepEqual(out.Lost, want) {
		t.Errorf("%+v\nwant %+v", out.Lost, want)
	}
}
