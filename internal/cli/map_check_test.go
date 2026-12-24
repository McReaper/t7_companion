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
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
)

const openBrush = `{
guid "{5EC8DE46-0000-0000-0000-000000000000}"
 ( 0 0 0 ) ( 0 1 0 ) ( 0 0 1 ) caulk 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0
 ( 0 0 0 ) ( 0 0 1 ) ( 1 0 0 ) caulk 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0
 ( 0 0 0 ) ( 1 0 0 ) ( 0 1 0 ) caulk 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0
}
`

// checkRoot is an install whose zm_b places a prefab with an open brush twice.
func checkRoot(t *testing.T) string {
	t.Helper()
	root := radiantRoot(t)
	at := func(x int) string {
		return fmt.Sprintf("{\n\"classname\" \"misc_prefab\"\n\"model\" \"_prefabs/p.map\"\n\"origin\" \"%d 0 0\"\n}\n", x)
	}
	for rel, text := range map[string]string{"zm/zm_b.map": at(100) + at(200), "_prefabs/p.map": "{\n\"classname\" \"worldspawn\"\n" + openBrush + "}\n"} {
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

// Both surfaces name the brush, its prefab and where it stands; the command
// fails on an error, for a script.
func TestMapCheckOnBothSurfaces(t *testing.T) {
	root := checkRoot(t)
	onMachine(t) // no Radiant
	want := &mapCheckOut{Map: "zm_b.map", Brushes: 2, Files: 1, Planes: 4, Errors: 1, Problems: []mapProblem{{Level: "error",
		Problem: "open: its 3 planes leave a side without end, and cod2map can stop on it (Winding point limit)",
		ID:      "5ec8de46", In: "_prefabs/p.map", At: []float64{100.5, 0.5, 0.5}, Times: 2}}}
	c, _ := mcpClient(t)
	text, isErr := call(t, c, "map_check", map[string]any{"map": "zm_b", "tools_path": root})
	var got *mapCheckOut
	if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || !reflect.DeepEqual(got, want) {
		t.Errorf("map_check: %v\n got %s\nwant %+v", err, text, want)
	}

	run := func(arg string) (string, error) {
		cmd := newMapCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"check", arg, "--tools-path", root})
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("zm_b")
	got = nil
	if json.Unmarshal([]byte(out[:strings.LastIndex(out, "}\n")+2]), &got) != nil || !reflect.DeepEqual(got, want) || err == nil || err.Error() != `1 error(s) (see "problems")` {
		t.Errorf("map check: %v\n%s", err, out)
	}
	if out, err := run("_prefabs/p.map"); err == nil || strings.Contains(out, `"in"`) || !strings.Contains(out, "5ec8de46") {
		t.Errorf("a brush of the file itself is in no prefab: %v\n%s", err, out)
	}
	if out, err := run("test.map"); err != nil || !strings.Contains(out, `"problems": []`) {
		t.Errorf("a clean map: %v\n%s", err, out)
	}
}

func TestMapCheckSaysWhyItCantRead(t *testing.T) {
	root := radiantRoot(t)
	broken := filepath.Join(root, "map_source", "zm", "zm_broken.map")
	if err := os.WriteFile(broken, []byte("{\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for want, a := range map[string][2]string{"no mod-tools path": {"", "zm_b"}, "no map at": {root, "zm_nope"}, "zm_broken.map": {root, "zm_broken"}} {
		if _, err := mapCheck(a[0], a[1]); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err = %v, want %q", a, err, want)
		}
	}
}

func TestMapCheckAnswerStopsAtItsLimits(t *testing.T) {
	r := &mapsrc.Report{Planes: 118522}
	for i := range maxMapProblems + 2 {
		r.Problems = append(r.Problems, mapsrc.Problem{Level: "warning", Text: "a sliver", File: "zm/a.map", At: mapfile.Vec3{float64(i)}, Placed: 1})
	}
	for i := range maxPlaneShares + 1 {
		r.Shares = append(r.Shares, mapsrc.PlaneShare{File: fmt.Sprintf("p%d.map", i), Planes: 100 - i})
	}
	out := mapCheckAnswer(r, "a.map", "zm/a.map")
	if len(out.Problems) != maxMapProblems+1 || out.More != "2 more" || out.Warnings != maxMapProblems+3 || out.Errors != 0 {
		t.Errorf("%d problems, %q, %d warnings, %d errors", len(out.Problems), out.More, out.Warnings, out.Errors)
	}
	if p := out.Problems[0]; p.In != "" || p.Times != 0 {
		t.Errorf("a problem of the map itself, there once: %+v", p)
	}
	if last := out.Problems[maxMapProblems]; !strings.HasPrefix(last.Problem, "118522 distinct planes") {
		t.Errorf("the planes: %+v", last)
	}
	if len(out.PlanesBy) != maxPlaneShares || out.PlanesBy[0] != (planesShare{"p0.map", 100}) {
		t.Errorf("planes by %+v", out.PlanesBy)
	}
	r.Problems, r.Shares = r.Problems[:maxMapProblems], nil
	if out := mapCheckAnswer(r, "a.map", "zm/a.map"); out.More != "" || out.PlanesBy != nil || len(out.Problems) != maxMapProblems {
		t.Errorf("at the limit, and few planes: %+v", out)
	}
}
