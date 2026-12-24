package mapsrc

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

const header = "iwmap 4\n\"script_startingnumber\" 0\n\"000_Global\" flags expanded active\n\"000_Global/NO\" flags hidden ignore\n\"_prefabs/outer.map/_prefabs/Inner.map/000_Global/Old\" flags prefab ignore\n"

// mapSource writes .map files, by path under map_source.
func mapSource(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(header+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func entity(class, more string, brushes ...string) string {
	return "{\n\"classname\" \"" + class + "\"\n" + more + strings.Join(brushes, "") + "}\n"
}

// face is a face's text: the plane through p that n, one of the space's or
// not, points into the brush from.
func face(p, n mapfile.Vec3) string {
	u := geom.Cross(n, mapfile.Vec3{0.3, 0.5, 0.8})
	v := geom.Cross(n, u)
	s := " "
	for _, q := range []mapfile.Vec3{p, {p[0] + u[0], p[1] + u[1], p[2] + u[2]}, {p[0] + v[0], p[1] + v[1], p[2] + v[2]}} {
		s += fmt.Sprintf("( %.9f %.9f %.9f ) ", q[0], q[1], q[2])
	}
	return s + "caulk 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0\n"
}

func brush(guid string, faces ...string) string {
	return "{\nguid \"" + guid + "\"\n" + strings.Join(faces, "") + "}\n"
}

func box(guid string, lo, hi mapfile.Vec3) string {
	return brush(guid, face(lo, mapfile.Vec3{1, 0, 0}), face(lo, mapfile.Vec3{0, 1, 0}), face(lo, mapfile.Vec3{0, 0, 1}),
		face(hi, mapfile.Vec3{-1, 0, 0}), face(hi, mapfile.Vec3{0, -1, 0}), face(hi, mapfile.Vec3{0, 0, -1}))
}

func placed(t *testing.T, root, rel string) []Placed {
	t.Helper()
	var out []Placed
	if missing, err := Walk(root, filepath.Join(root, filepath.FromSlash(rel)), func(p Placed) {
		if p.Brush != nil {
			out = append(out, p)
		}
	}); err != nil || missing != nil {
		t.Fatalf("missing %+v, %v", missing, err)
	}
	return out
}

// bounds are a placed brush's, from its planes, rounded.
func bounds(t *testing.T, p Placed) [6]float64 {
	t.Helper()
	planes, err := p.Planes()
	if err != nil {
		t.Fatal(err)
	}
	var b geom.Box
	for _, v := range geom.Vertices(planes) {
		b.Add(v)
	}
	var out [6]float64
	for i := range 3 {
		out[i], out[i+3] = math.Round(b.Min[i]*100)/100+0, math.Round(b.Max[i]*100)/100+0
	}
	return out
}

func TestWalkPutsAPrefabsBrushesWhereTheyStand(t *testing.T) {
	small := box("{B}", mapfile.Vec3{0, 0, 0}, mapfile.Vec3{10, 20, 30})
	for name, c := range map[string]struct {
		keys string
		want [6]float64
	}{
		"moved":             {`"origin" "100 200 300"`, [6]float64{100, 200, 300, 110, 220, 330}},
		"yaw, left from x":  {`"angles" "0 90 0"`, [6]float64{-20, 0, 0, 0, 10, 30}},
		"pitch, looks down": {`"angles" "90 0 0"`, [6]float64{0, 0, -10, 30, 20, 0}},
		"roll":              {`"angles" "0 0 90"`, [6]float64{0, -30, 0, 10, 0, 20}},
		"roll first, then pitch, then yaw": {`"angles" "90 90 90"`, // x→-z, y→y→... of the three in turn
			boxOf(turnOf(mapfile.Vec3{0, 90, 0}), turnOf(mapfile.Vec3{90, 0, 0}), turnOf(mapfile.Vec3{0, 0, 90}))},
		"its modelscale is no size": {"\"modelscale\" \"2\"\n\"origin\" \"5 0 0\"", [6]float64{5, 0, 0, 15, 20, 30}},
	} {
		root := mapSource(t, map[string]string{"zm/a.map": entity("worldspawn", "") + entity("misc_prefab", "\"model\" \"_prefabs\\p.map\"\n"+c.keys+"\n"),
			"_prefabs/p.map": entity("worldspawn", "", small)})
		got := placed(t, root, "zm/a.map")
		if len(got) != 1 || got[0].File != "_prefabs/p.map" || bounds(t, got[0]) != c.want {
			t.Errorf("%s: %v, want %v", name, bounds(t, got[0]), c.want)
		}
	}
}

// boxOf is the 10 by 20 by 30 box's bounds after turns, the last one first.
func boxOf(turns ...[3]mapfile.Vec3) [6]float64 {
	var b geom.Box
	for _, v := range (geom.Box{Max: mapfile.Vec3{10, 20, 30}, Ok: true}).Corners() {
		for _, turn := range slices.Backward(turns) {
			v = transform{turn: turn}.point(v)
		}
		b.Add(v)
	}
	var out [6]float64
	for i := range 3 {
		out[i], out[i+3] = math.Round(b.Min[i]*100)/100+0, math.Round(b.Max[i]*100)/100+0
	}
	return out
}

func TestWalkPutsEntitiesAndPatchesWhereTheyStand(t *testing.T) {
	patch := "{\nguid \"{P}\"\n mesh\n {\ncaulk\nlightmap_gray\n2 2 16 8\n(\nv 0 0 0 t 0 0 0 0\nv 0 8 0 t 0 0 0 0\n)\n(\nv 4 0 0 t 0 0 0 0\nv 4 8 1 t 0 0 0 0\n)\n }\n}\n"
	stub := "{\nguid \"{STUB}\"\n}\n"
	root := mapSource(t, map[string]string{"zm/a.map": entity("worldspawn", "") + entity("misc_prefab", "\"model\" \"_prefabs/p.map\"\n\"origin\" \"100 0 5\"\n\"angles\" \"0 90 0\"\n"),
		"_prefabs/p.map": entity("worldspawn", "", patch) + entity("info_player_start", "\"origin\" \"10 0 1\"\n", stub)})
	var got []string
	_, err := Walk(root, filepath.Join(root, "zm", "a.map"), func(p Placed) {
		if p.Brush != nil {
			rows, err := p.Rows()
			got = append(got, fmt.Sprintf("%s %.0f %v", p.Brush.Guid(), rows, err))
			return
		}
		got = append(got, fmt.Sprintf("%s %s %.0f", p.Entity.Class(), p.File, p.Origin()))
	})
	want := []string{"worldspawn zm/a.map [0 0 0]", "worldspawn _prefabs/p.map [100 0 5]",
		"{P} [[[100 0 5] [92 0 5]] [[100 4 5] [92 4 6]]] <nil>", "info_player_start _prefabs/p.map [100 10 6]"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\ngot  %q\nwant %q", err, got, want)
	}
}

func TestWalkFollowsPrefabsInPrefabsAndLeavesIgnoredLayers(t *testing.T) {
	unit := func(guid string) string { return box(guid, mapfile.Vec3{}, mapfile.Vec3{1, 1, 1}) }
	onLayer := func(b, layer string) string { return strings.Replace(b, "{\n", "{\nlayer \""+layer+"\"\n", 1) }
	root := mapSource(t, map[string]string{
		"zm/a.map": entity("worldspawn", "", unit("{WORLD}"), onLayer(unit("{LEFT}"), "000_Global/NO"), onLayer(unit("{KEPT}"), "000_Global/NOT")) +
			entity("trigger_use", "", unit("{TRIGGER}")) +
			onLayer(entity("script_brushmodel", "", unit("{LEFT2}")), "000_Global/NO/deep") +
			onLayer(entity("misc_prefab", "\"model\" \"_prefabs/gone.map\"\n"), "000_Global/NO") +
			entity("misc_prefab", "\"model\" \"_prefabs/outer.map\"\n\"origin\" \"100 0 0\"\n\"angles\" \"0 90 0\"\n"),
		"_prefabs/outer.map": entity("worldspawn", "") + entity("misc_prefab", "\"model\" \"_prefabs/inner.map\"\n\"origin\" \"10 0 0\"\n"),
		"_prefabs/inner.map": entity("worldspawn", "", unit("{INNER}"), onLayer(unit("{LEFT3}"), "000_Global/Old"), onLayer(unit("{KEPT2}"), "000_Global/NO")),
	})
	var got []string
	for _, p := range placed(t, root, "zm/a.map") {
		got = append(got, fmt.Sprint(p.Brush.Guid(), p.File, bounds(t, p)))
	}
	want := []string{"{WORLD}zm/a.map[0 0 0 1 1 1]", "{KEPT}zm/a.map[0 0 0 1 1 1]", "{TRIGGER}zm/a.map[0 0 0 1 1 1]",
		"{INNER}_prefabs/inner.map[99 10 0 100 11 1]", // 10 along the outer's x, turned to y
		"{KEPT2}_prefabs/inner.map[99 10 0 100 11 1]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// What cod2map writes in a compiled map, seen on zm_giant's.
func TestAnEntityTakesThePrefabsKeysItLacks(t *testing.T) {
	root := mapSource(t, map[string]string{
		"zm/a.map": entity("script_struct", "\"targetname\" \"auto1\"\n\"origin\" \"1 2 3\"\n") +
			entity("misc_prefab", "\"model\" \"_prefabs/outer.map\"\n\"targetname\" \"mine\"\n\"script_string\" \"west\"\n\"script_noteworthy\" \"auto7\"\n") +
			entity("misc_prefab", "\"model\" \"_prefabs/gone.map\"\n") + entity("misc_prefab", "\"model\" \"_prefabs/inner.map\"\n"),
		"_prefabs/outer.map": entity("misc_prefab", "\"model\" \"_prefabs/inner.map\"\n\"script_string\" \"nearer\"\n\"target\" \"auto2\"\n"),
		"_prefabs/inner.map": entity("script_struct", "\"targetname\" \"auto1\"\n"),
	})
	var got []string
	_, err := Walk(root, filepath.Join(root, "zm", "a.map"), func(p Placed) {
		line := ""
		for _, k := range []string{"targetname", "target", "script_string", "script_noteworthy", "script_int"} {
			v, ok := p.Key(k)
			line += fmt.Sprintf("%s=%s,%v ", k, v, ok)
		}
		got = append(got, line)
	})
	want := []string{
		"targetname=auto1,true target=,false script_string=,false script_noteworthy=,false script_int=,false ",
		"targetname=pf2_auto1,true target=pf1_auto2,true script_string=nearer,true script_noteworthy=auto7,true script_int=,false ",
		"targetname=pf4_auto1,true target=,false script_string=,false script_noteworthy=,false script_int=,false ",
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\ngot  %q\nwant %q", err, got, want)
	}
}

func TestWalkSaysWhatItCantFollow(t *testing.T) {
	root := mapSource(t, map[string]string{
		"zm/loop.map":         entity("misc_prefab", "\"model\" \"_prefabs/loop.map\"\n"),
		"_prefabs/loop.map":   entity("misc_prefab", "\"model\" \"_prefabs/loop.map\"\n"),
		"zm/broken.map":       entity("misc_prefab", "\"model\" \"_prefabs/broken.map\"\n"),
		"_prefabs/broken.map": "{\n",
	})
	deep := map[string]string{"_prefabs/0.map": entity("worldspawn", "")} // n.map holds n prefabs, one in another
	for i := range maxDepth + 1 {
		deep[fmt.Sprintf("_prefabs/%d.map", i+1)] = entity("misc_prefab", fmt.Sprintf("\"model\" \"_prefabs/%d.map\"\n", i))
	}
	for n, ok := range map[int]bool{maxDepth: true, maxDepth + 1: false} {
		at := mapSource(t, deep)
		if _, err := Walk(at, filepath.Join(at, "_prefabs", fmt.Sprintf("%d.map", n)), func(Placed) {}); (err == nil) != ok {
			t.Errorf("%d prefabs deep: %v", n, err)
		}
	}
	for file, want := range map[string]string{"zm/loop.map": "one places itself", "zm/broken.map": "broken.map", "zm/none.map": "none.map"} {
		if _, err := Walk(root, filepath.Join(root, filepath.FromSlash(file)), func(Placed) {}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", file, err, want)
		}
	}
}

func TestCheckNamesTheBrushThatStopsACompile(t *testing.T) {
	lo, hi := mapfile.Vec3{0, 0, 0}, mapfile.Vec3{64, 64, 64}
	x, y, z := mapfile.Vec3{1, 0, 0}, mapfile.Vec3{0, 1, 0}, mapfile.Vec3{0, 0, 1}
	nx, ny, nz := mapfile.Vec3{-1, 0, 0}, mapfile.Vec3{0, -1, 0}, mapfile.Vec3{0, 0, -1}
	column := func(sides int) string {
		f := []string{face(lo, z), face(hi, nz)}
		for i := range sides {
			s, c := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
			f = append(f, face(mapfile.Vec3{c * 50, s * 50, 0}, mapfile.Vec3{-c, -s, 0}))
		}
		return brush("{B}", f...)
	}
	flat := " ( 0 0 0 ) ( 0 0 4 ) ( 0 0 4 ) caulk 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0\n"
	for name, c := range map[string]struct{ brush, level, text string }{
		"a box":                    {box("{B}", lo, hi), "", ""},
		"a box with no top":        {brush("{B}", face(lo, x), face(lo, y), face(lo, z), face(hi, nx), face(hi, ny)), "error", "open: its 5 planes"},
		"a box with no floor":      {brush("{B}", face(hi, ny), face(hi, nx), face(hi, nz), face(lo, y), face(lo, x)), "error", "open: its 5 planes"},
		"the same, its sides last": {brush("{B}", face(hi, nz), face(lo, x), face(lo, y), face(hi, nx), face(hi, ny)), "error", "open: its 5 planes"},
		"a face turned inside out": {brush("{B}", face(lo, x), face(lo, y), face(lo, nz), face(hi, mapfile.Vec3{-1, -1, -1})), "error", "open: its 4 planes"},
		"four sides and no ends":   {brush("{B}", face(lo, x), face(lo, y), face(hi, nx), face(hi, ny)), "error", "open: its 4 planes"},
		"a floor and a ceiling":    {brush("{B}", face(lo, z), face(hi, nz)), "error", "open: its 2 planes"},
		"three planes":             {brush("{B}", face(lo, x), face(lo, y), face(lo, z)), "error", "open: its 3 planes"},
		"turned inside out":        {box("{B}", hi, lo), "warning", "its 6 planes enclose nothing"},
		"no thickness":             {box("{B}", lo, mapfile.Vec3{64, 64, 0}), "warning", "its 6 planes enclose nothing"},
		"a sliver":                 {box("{B}", lo, mapfile.Vec3{64, 64, 0.06}), "warning", "a sliver, 0.060 units thick"},
		"thin, not a sliver":       {box("{B}", lo, mapfile.Vec3{64, 64, 0.125}), "", ""},
		"a face with no plane":     {strings.Replace(box("{B}", lo, hi), "\n (", "\n"+flat+" (", 1), "warning", "make no plane"},
		"32 faces":                 {column(30), "", ""},
		"33 faces":                 {column(31), "warning", "33 faces: past 32"},
		"a face no one can read":   {brush("{B}", " ( 0 0 ) caulk\n"), "error", "can't be read"},
	} {
		root := mapSource(t, map[string]string{"zm/a.map": entity("worldspawn", "", c.brush)})
		r, err := Check(root, filepath.Join(root, "zm", "a.map"))
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case r.Brushes != 1 || r.Files != 1:
			t.Errorf("%s: %+v", name, r)
		case c.level == "" && r.Problems != nil:
			t.Errorf("%s: %+v, want none", name, r.Problems)
		case c.level != "" && (len(r.Problems) != 1 || r.Problems[0].Level != c.level || !strings.Contains(r.Problems[0].Text, c.text) || r.Problems[0].GUID != "{B}"):
			t.Errorf("%s: %+v, want %s %q", name, r.Problems, c.level, c.text)
		}
	}
}

func TestCheckPlacesAPrefabsProblemInTheMapOnce(t *testing.T) {
	open := brush("{OPEN}", face(mapfile.Vec3{10, 0, 0}, mapfile.Vec3{1, 0, 0}), face(mapfile.Vec3{10, 0, 0}, mapfile.Vec3{0, 1, 0}),
		face(mapfile.Vec3{10, 0, 0}, mapfile.Vec3{0, 0, 1}))
	thin := box("{THIN}", mapfile.Vec3{}, mapfile.Vec3{8, 8, 0.05})
	at := func(o string) string {
		return entity("misc_prefab", "\"model\" \"_prefabs/p.map\"\n\"angles\" \"0 90 0\"\n\"origin\" \""+o+"\"\n")
	}
	at2 := entity("misc_prefab", "\"model\" \"_prefabs/sound.map\"\n") // a sound one, placed twice too
	root := mapSource(t, map[string]string{
		"zm/a.map": entity("worldspawn", "", thin) + at("1000 0 0") + at("2000 0 0") + at2 + at2 +
			strings.Replace(entity("misc_prefab", "\"model\" \"_prefabs/gone.map\"\n\"origin\" \"1 2 3\"\n"), "{\n", "{\nguid \"{P}\"\n", 1),
		"zm/b.map":           at("1000 0 0") + at("2000 0 0") + at("3000 0 0"),
		"_prefabs/p.map":     entity("worldspawn", "") + entity("trigger_hurt", "", open),
		"_prefabs/sound.map": entity("worldspawn", "", box("{SOUND}", mapfile.Vec3{}, mapfile.Vec3{8, 8, 8})),
	})
	r, err := Check(root, filepath.Join(root, "zm", "a.map"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Problems) != 3 {
		t.Fatalf("%+v", r.Problems)
	}
	o := r.Problems[0]
	if o.Level != "error" || o.GUID != "{OPEN}" || o.Class != "trigger_hurt" || o.File != "_prefabs/p.map" || o.Placed != 2 ||
		math.Abs(o.At[0]-1000) > 2 || math.Abs(o.At[1]-10) > 2 {
		t.Errorf("the open brush, errors first, in the map's space: %+v", o)
	}
	if want := (Problem{Level: "error", Text: `the prefab "_prefabs/gone.map" isn't there`, GUID: "{P}", Class: "misc_prefab", File: "zm/a.map", At: mapfile.Vec3{1, 2, 3}, Placed: 1}); r.Problems[1] != want {
		t.Errorf("the prefab: %+v, want %+v", r.Problems[1], want)
	}
	if w := r.Problems[2]; w.Level != "warning" || w.GUID != "{THIN}" || w.Class != "" || w.Placed != 1 {
		t.Errorf("the sliver: %+v", w)
	}
	if r.Brushes != 5 || r.Files != 3 {
		t.Errorf("%d brushes, %d files", r.Brushes, r.Files)
	}
	if r, err := Check(root, filepath.Join(root, "zm", "b.map")); err != nil || len(r.Problems) != 1 || r.Problems[0].Placed != 3 {
		t.Errorf("the only problem, placed three times: %+v, %v", r, err)
	}
}

// Boxes on the grid share their planes with each other; turned, each brings
// its own.
func TestCheckCountsThePlanesTheMapHas(t *testing.T) {
	var grid, turned string
	for i := range 100 {
		o := mapfile.Vec3{float64(i%10) * 8, float64(i/10) * 8, 0}
		grid += box("{G}", o, mapfile.Vec3{o[0] + 8, o[1] + 8, 8})
		a := turnOf(mapfile.Vec3{0, float64(i)*0.8 + 1, 0})
		row := func(k int) mapfile.Vec3 { return mapfile.Vec3{a[0][k], a[1][k], a[2][k]} }
		minus := func(v mapfile.Vec3) mapfile.Vec3 { return mapfile.Vec3{-v[0], -v[1], -v[2]} }
		far := transform{turn: a, origin: o}.point(mapfile.Vec3{8, 8, 8})
		turned += brush("{T}", face(o, row(0)), face(o, row(1)), face(o, row(2)), face(far, minus(row(0))), face(far, minus(row(1))), face(far, minus(row(2))))
	}
	root := mapSource(t, map[string]string{"zm/grid.map": entity("worldspawn", "", grid), "zm/turned.map": entity("worldspawn", "", turned)})
	for file, want := range map[string]int{"grid": 11 + 11 + 2, "turned": 400 + 2} {
		r, err := Check(root, filepath.Join(root, "zm", file+".map"))
		if err != nil || r.Planes != want || r.Shares != nil || r.Problems != nil {
			t.Errorf("%s: %d planes, want %d (%v, %v, %+v)", file, r.Planes, want, r.Shares, err, r.Problems)
		}
	}
}

func TestCheckTellsPlanesApart(t *testing.T) {
	for name, c := range map[string]struct {
		lo, hi mapfile.Vec3
		want   int
	}{
		"one unit away":          {mapfile.Vec3{65, 0, 0}, mapfile.Vec3{128, 64, 64}, 8},
		"against its side":       {mapfile.Vec3{64, 0, 0}, mapfile.Vec3{128, 64, 64}, 7},
		"below it, sharing none": {mapfile.Vec3{-64, -128, -256}, mapfile.Vec3{-32, -100, -200}, 12},
	} {
		root := mapSource(t, map[string]string{"zm/a.map": entity("worldspawn", "", box("{A}", mapfile.Vec3{}, mapfile.Vec3{64, 64, 64}), box("{B}", c.lo, c.hi))})
		if r, err := Check(root, filepath.Join(root, "zm", "a.map")); err != nil || r.Planes != c.want {
			t.Errorf("%s: %d planes, want %d (%v)", name, r.Planes, c.want, err)
		}
	}
}

func TestAPlaneIsTheSameFromItsBack(t *testing.T) {
	up, down := mapfile.Vec3{0.6, 0, 0.8}, mapfile.Vec3{0.6, 0, -0.8}
	if keyOf(geom.Plane{N: up, D: 5}) == keyOf(geom.Plane{N: down, D: 5}) {
		t.Error("two slopes, one up and one down, are one plane")
	}
	if keyOf(geom.Plane{N: up, D: 5}) != keyOf(geom.Plane{N: mapfile.Vec3{-0.6, 0, -0.8}, D: -5}) {
		t.Error("a plane and its back are two")
	}
}

func TestCheckSaysWhichFilesBringThePlanes(t *testing.T) {
	r := &Report{Planes: planeWarn + 1}
	r.share(map[string]map[planeKey]bool{"a.map": {{1}: true}, "b.map": {{1}: true, {2}: true}, "c.map": {{3}: true}})
	if want := []PlaneShare{{"b.map", 2}, {"a.map", 1}, {"c.map", 1}}; !reflect.DeepEqual(r.Shares, want) {
		t.Errorf("%v, want %v", r.Shares, want)
	}
	r = &Report{Planes: planeWarn}
	if r.share(map[string]map[planeKey]bool{"a.map": {{1}: true}}); r.Shares != nil {
		t.Errorf("under the warning: %v", r.Shares)
	}
}

// Treyarch's maps compile: nothing of theirs is an error.
func TestStockMapsAreClean(t *testing.T) {
	root := os.Getenv("TA_TOOLS_PATH")
	if root == "" {
		t.Skip("set TA_TOOLS_PATH to check the install's stock maps")
	}
	for _, rel := range []string{"zm/zm_giant.map", "mp/mp_combine.map", "mp/mp_sector.map"} {
		r, err := Check(filepath.Join(root, "map_source"), filepath.Join(root, "map_source", filepath.FromSlash(rel)))
		if err != nil {
			t.Error(err)
			continue
		}
		if r.Brushes < 5000 || len(r.Problems) > 5 || slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Level == "error" }) {
			t.Errorf("%s: %d brushes, %+v", rel, r.Brushes, r.Problems)
		}
	}
}
