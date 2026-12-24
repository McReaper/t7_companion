package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/bounds"
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
)

// slab is a brush 256 a side and 16 high around the origin, its top at z.
func slab(guid, material string, z int) string {
	s := "{\nguid \"{" + guid + "-0000-0000-0000-000000000000}\"\n"
	for _, p := range []string{"( -128 0 0 ) ( -128 1 0 ) ( -128 0 1 )", "( 128 0 0 ) ( 128 0 1 ) ( 128 1 0 )", "( 0 -128 0 ) ( 0 -128 1 ) ( 1 -128 0 )", "( 0 128 0 ) ( 1 128 0 ) ( 0 128 1 )",
		fmt.Sprintf("( 0 0 %d ) ( 1 0 %[1]d ) ( 0 1 %[1]d )", z-16), fmt.Sprintf("( 0 0 %d ) ( 0 1 %[1]d ) ( 1 0 %[1]d )", z)} {
		s += " " + p + " " + material + " 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0\n"
	}
	return s + "}\n"
}

// boundsRoot is an install with zm_edge, a floor in a prefab with nothing
// around it; zm_safe, the same over a trigger_hurt; and zm_bare, with no spawn.
func boundsRoot(t *testing.T) string {
	t.Helper()
	root := radiantRoot(t)
	if err := os.MkdirAll(filepath.Join(root, "share", "raw", "techsetdefs_stable"), 0o755); err != nil {
		t.Fatal(err)
	}
	floor := "{\n\"classname\" \"misc_prefab\"\n\"model\" \"_prefabs/floor.map\"\n}\n"
	spawn := "{\n\"classname\" \"info_player_start\"\n\"origin\" \"0 0 8\"\n}\n"
	for rel, text := range map[string]string{
		"_prefabs/floor.map": "{\n\"classname\" \"worldspawn\"\n" + slab("5EC8DE46", "caulk", 0) + "}\n",
		"zm/zm_edge.map":     floor + spawn,
		"zm/zm_safe.map":     floor + spawn + "{\n\"classname\" \"trigger_hurt\"\n\"dmg\" \"1000\"\n" + strings.ReplaceAll(slab("5EC8DE47", "trigger", -100), "128", "900") + "}\n",
		"zm/zm_bare.map":     floor,
	} {
		p := filepath.Join(root, "map_source", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("iwmap 4\n"+text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// Both surfaces say where a player leaves the map; the command fails on an
// opening, for a script.
func TestMapBoundsOnBothSurfaces(t *testing.T) {
	root := boundsRoot(t)
	onMachine(t) // no Radiant
	c, _ := mcpClient(t)
	text, isErr := call(t, c, "map_bounds", map[string]any{"map": "zm_edge", "tools_path": root})
	var got *mapBoundsOut
	if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || got.Map != "zm_edge.map" || len(got.Openings) != 1 {
		t.Fatalf("map_bounds: %v\n%s", err, text)
	}
	o := got.Openings[0]
	want := mapOpening{At: o.At, Width: o.Width, By: "walking", Then: "falls out of the map", Near: []mapBrush{{ID: "5ec8de46", In: "_prefabs/floor.map"}}}
	if !reflect.DeepEqual(o, want) || o.Width < 400 || !reflect.DeepEqual(got.Reached, [][]float64{{-141, -141, 0}, {141, 141, 0}}) {
		t.Errorf("the edge of the floor: %+v, reached %v", o, got.Reached)
	}

	run := func(args ...string) (string, error) {
		cmd := newMapCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"bounds", "--tools-path", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("zm_edge")
	var same *mapBoundsOut
	if json.Unmarshal([]byte(out[:strings.LastIndex(out, "}\n")+2]), &same) != nil || !reflect.DeepEqual(got, same) || err == nil || !strings.Contains(err.Error(), "a player can leave the map") {
		t.Errorf("map bounds: %v\n%s", err, out)
	}
	if out, err := run("zm_safe"); err != nil || !strings.Contains(out, `"openings": []`) {
		t.Errorf("a map with no way out: %v\n%s", err, out)
	}
	if out, err := run("zm_bare", "--from", "0,0,8"); err == nil || !strings.Contains(out, "falls out of the map") {
		t.Errorf("from a point: %v\n%s", err, out)
	}
}

func TestMapBoundsSaysWhyItCantLook(t *testing.T) {
	root := boundsRoot(t)
	for want, a := range map[string][3]string{"no mod-tools path": {"", "zm_edge", ""}, "no map at": {root, "zm_nope", ""}, "give a point as x y z": {root, "zm_edge", "0 0"},
		"zm_bare.map: no player spawn to start from: give a point": {root, "zm_bare", ""}, "a player stands at none of": {root, "zm_bare", "500 0 0"}} {
		if _, err := mapBounds(a[0], a[1], a[2]); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", a, err, want)
		}
	}
}

func TestMapBoundsAnswerSaysWhatItLeavesOut(t *testing.T) {
	r := &bounds.Report{Models: 3, Partial: true, Unvisited: []string{"roof_zone"}, Missing: []mapsrc.Missing{{Model: "_prefabs/gone.map"}}}
	for i := range maxOpenings + 2 {
		r.Openings = append(r.Openings, bounds.Opening{Width: 64.4, Jumping: i == 0, Unzoned: i == 1})
	}
	out := mapBoundsAnswer(r, "a.map", "zm/a.map")
	if len(out.Openings) != maxOpenings || out.More != "2 more" || len(out.Notes) != 3 || !reflect.DeepEqual(out.Unvisited, []string{"roof_zone"}) {
		t.Errorf("%d openings, %q, notes %q, %v", len(out.Openings), out.More, out.Notes, out.Unvisited)
	}
	if a, b, c := out.Openings[0], out.Openings[1], out.Openings[2]; a.By != "jumping" || a.Width != 64 || !strings.HasPrefix(b.Then, "stands in no zone") || c.By != "walking" || !strings.HasPrefix(c.Then, "falls") {
		t.Errorf("%+v\n%+v\n%+v", a, b, c)
	}
	brush := &mapfile.Brush{Body: []string{"guid \"{5EC8DE46-0000-0000-0000-000000000000}\"\n"}}
	r = &bounds.Report{Openings: []bounds.Opening{{Near: []mapsrc.Placed{{Brush: brush, File: "zm/a.map"}}}}}
	out = mapBoundsAnswer(r, "a.map", "zm/a.map")
	if !reflect.DeepEqual(out.Openings[0].Near, []mapBrush{{ID: "5ec8de46"}}) || out.More != "" || out.Notes != nil {
		t.Errorf("a brush of the map itself: %+v", out)
	}
}
