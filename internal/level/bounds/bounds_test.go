package bounds

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/gdt"
)

type vec = mapfile.Vec3

func plane(a, b, c vec, material string) string {
	return fmt.Sprintf(" ( %g %g %g ) ( %g %g %g ) ( %g %g %g ) %s 64 64 0 0 0 0 lightmap_gray 16384 16384 0 0 0 0\n",
		a[0], a[1], a[2], b[0], b[1], b[2], c[0], c[1], c[2], material)
}

// box is a brush, its guid the name it is given.
func box(name, material string, lo, hi vec, more ...string) string {
	x, y, z := vec{lo[0] + 1, lo[1], lo[2]}, vec{lo[0], lo[1] + 1, lo[2]}, vec{lo[0], lo[1], lo[2] + 1}
	X, Y, Z := vec{hi[0] - 1, hi[1], hi[2]}, vec{hi[0], hi[1] - 1, hi[2]}, vec{hi[0], hi[1], hi[2] - 1}
	return "{\nguid \"{" + name + "}\"\n" + strings.Join(more, "") +
		plane(lo, x, y, material) + plane(lo, y, z, material) + plane(lo, z, x, material) +
		plane(hi, Y, X, material) + plane(hi, Z, Y, material) + plane(hi, X, Z, material) + "}\n"
}

// ramp is a wedge that goes up along x, from lo's floor to hi's top.
func ramp(name string, lo, hi vec) string {
	a, b := vec{lo[0], lo[1], lo[2]}, vec{hi[0], lo[1], hi[2]}
	return "{\nguid \"{" + name + "}\"\n" +
		plane(lo, vec{hi[0], lo[1], lo[2]}, vec{lo[0], hi[1], lo[2]}, "caulk") + // under
		plane(vec{hi[0], lo[1], lo[2]}, vec{hi[0], lo[1], hi[2]}, vec{hi[0], hi[1], lo[2]}, "caulk") + // the end
		plane(lo, vec{lo[0], lo[1], hi[2]}, vec{hi[0], lo[1], lo[2]}, "caulk") +
		plane(hi, vec{lo[0], hi[1], hi[2]}, vec{hi[0], hi[1], lo[2]}, "caulk") +
		plane(a, vec{lo[0], hi[1], lo[2]}, b, "caulk") + "}\n"
}

func sheet(kind, material string, rows ...[]vec) string {
	s := fmt.Sprintf("{\nguid \"{SHEET}\"\n %s\n {\n%s\nlightmap_gray\n%d %d 16 8\n", kind, material, len(rows), len(rows[0]))
	for _, row := range rows {
		s += "(\n"
		for _, v := range row {
			s += fmt.Sprintf("v %g %g %g t 0 0 0 0\n", v[0], v[1], v[2])
		}
		s += ")\n"
	}
	return s + " }\n}\n"
}

func entity(keys string, brushes ...string) string {
	s := "{\n"
	for _, kv := range strings.Split(keys, "\n") {
		k, v, _ := strings.Cut(kv, "=")
		s += fmt.Sprintf("%q %q\n", k, v)
	}
	return s + strings.Join(brushes, "") + "}\n"
}

func world(brushes ...string) string { return entity("classname=worldspawn", brushes...) }

const spawn = "{\n\"classname\" \"info_player_start\"\n\"origin\" \"0 0 8\"\n}\n"

// room is a floor 256 a side around the origin, its walls clip 256 high, the
// east one open between y -32 and 32, where the floor goes on under the wall.
func room() []string {
	return []string{
		box("FLOOR", "caulk", vec{-144, -144, -16}, vec{144, 144, 0}),
		box("WEST", "clip", vec{-144, -144, 0}, vec{-128, 144, 256}),
		box("SOUTH", "clip", vec{-128, -144, 0}, vec{144, -128, 256}),
		box("NORTH", "clip", vec{-128, 128, 0}, vec{144, 144, 256}),
		box("EAST1", "clip", vec{128, -128, 0}, vec{144, -32, 256}),
		box("EAST2", "clip", vec{128, 32, 0}, vec{144, 128, 256}),
	}
}

func with(brushes ...string) string { return world(append(room(), brushes...)...) + spawn }

func materials(name string) bool {
	return !slices.Contains([]string{"clip_ai", "sky", "water"}, name)
}

func check(t *testing.T, body string, from ...vec) *Report {
	t.Helper()
	r, err := try(t, body, from...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func try(t *testing.T, body string, from ...vec) (*Report, error) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "zm_a.map")
	if err := os.WriteFile(path, []byte("iwmap 4\n\"script_startingnumber\" 0\n\"000_Global\" flags expanded active\n"+body), 0o644); err != nil {
		t.Fatal(err)
	}
	return Check(root, path, from, materials)
}

// says is an opening in a few words.
func says(r *Report) string {
	var out []string
	for _, o := range r.Openings {
		how, where := "walking", "falls"
		if o.Jumping {
			how = "jumping"
		}
		if o.Unzoned {
			where = "unzoned"
		}
		for i := range o.At {
			o.At[i] += 0 // turns -0 into 0
		}
		out = append(out, fmt.Sprintf("%s %s at %.0f, %.0f wide", how, where, o.At, o.Width))
	}
	return strings.Join(out, "; ")
}

func TestAnOpeningIsWhereAPlayerLeavesTheMap(t *testing.T) {
	// 15 past the edge, a body's half; and 12 more than the hole is wide, the
	// body rounding its corners
	const out = "walking falls at [159 1 0], 76 wide"
	hole := func(name, material string, more ...string) string {
		return box(name, material, vec{128, -32, 0}, vec{144, 32, 128}, more...)
	}
	next := box("NEXT", "caulk", vec{144, -64, -16}, vec{400, 64, 0}) // a floor past the door
	for name, c := range map[string]struct{ body, want string }{
		"a hole in the wall":              {with(), out},
		"closed by a clip":                {with(hole("DOOR", "clip")), ""},
		"closed for the zombies only":     {with(hole("DOOR", "clip_ai")), out},
		"closed for the bullets only":     {with(hole("DOOR", "caulk", "contents weaponClip detail;\n")), out},
		"closed by something to look at":  {with(hole("DOOR", "caulk", "contents nonColliding;\n")), out},
		"closed by detail":                {with(hole("DOOR", "caulk", "contents detail;\n")), ""},
		"closed by a thin clip":           {with(box("DOOR", "clip", vec{130.4, -32, 0}, vec{130.9, 32, 128})), ""},
		"closed by a wall that is a mesh": {with(sheet("mesh", "caulk", []vec{{136, -32, 0}, {136, 32, 0}}, []vec{{136, -32, 128}, {136, 32, 128}})), ""},
		"closed by a mesh with no body":   {with(sheet("mesh", "water", []vec{{136, -32, 0}, {136, 32, 0}}, []vec{{136, -32, 128}, {136, 32, 128}})), out},

		"behind a barrel 40 high":  {with(box("BARREL", "clip", vec{100, -32, 0}, vec{140, 32, 40})), "jumping falls at [159 -1 0], 76 wide"},
		"behind a barrel 56 high":  {with(box("BARREL", "clip", vec{100, -32, 0}, vec{140, 32, 56})), ""},
		"a barrel to climb first":  {with(box("STEP", "clip", vec{60, -32, 0}, vec{100, 32, 40}), box("BARREL", "clip", vec{100, -32, 0}, vec{140, 32, 80})), "jumping falls at [159 -1 0], 76 wide"},
		"a gap for a prone player": {with(box("LINTEL", "clip", vec{128, -32, 32}, vec{144, 32, 128})), out},
		"a gap too low":            {with(box("LINTEL", "clip", vec{128, -32, 30}, vec{144, 32, 128})), ""},
		"a window to jump through": {with(box("SILL", "clip", vec{128, -32, 0}, vec{144, 32, 40}), box("LINTEL", "clip", vec{128, -32, 92}, vec{144, 32, 128})), "jumping falls at [159 -1 40], 76 wide"},
		"a window too low":         {with(box("SILL", "clip", vec{128, -32, 0}, vec{144, 32, 40}), box("LINTEL", "clip", vec{128, -32, 90}, vec{144, 32, 128})), ""},
		"a gap as wide as a body":  {with(box("JAMB", "clip", vec{128, -32, 0}, vec{144, 2, 128})), "walking falls at [159 17 0], 42 wide"},
		"a gap narrower":           {with(box("JAMB", "clip", vec{128, -32, 0}, vec{144, 4, 128})), ""},

		"closed by the sky":       {with(hole("DOOR", "sky", "")), out},
		"onto the sky":            {with() + world(box("SKY", "sky", vec{-600, -600, -300}, vec{600, 600, -280})), out},
		"onto a lower floor":      {with(box("LOW", "caulk", vec{144, -64, -100}, vec{400, 64, -84}), box("LOWWALLS", "clip", vec{400, -80, -100}, vec{410, 80, 100}), box("LOWW", "clip", vec{134, -80, -100}, vec{144, 80, -16}), box("LOWN", "clip", vec{144, 64, -100}, vec{400, 80, 100}), box("LOWS", "clip", vec{144, -80, -100}, vec{400, -64, 100})), ""},
		"into a trigger_hurt":     {with() + entity("classname=trigger_hurt\ndmg=1000", box("HURT", "trigger", vec{-600, -600, -300}, vec{600, 600, -200})), ""},
		"into an out of bounds":   {with() + entity("classname=trigger_out_of_bounds", box("OOB", "trigger", vec{-600, -600, -300}, vec{600, 600, -200})), ""},
		"into a kill_brush":       {with() + entity("classname=script_brushmodel\nscript_noteworthy=other", box("K", "clip_ai", vec{}, vec{1, 1, 1})) + entity("classname=trigger_multiple\nscript_noteworthy=kill_brush", box("KILL", "trigger", vec{-600, -600, -300}, vec{600, 600, -200})), ""},
		"past an unrelated one":   {with() + entity("classname=trigger_multiple", box("T", "trigger", vec{-600, -600, -300}, vec{600, 600, -200})), out},
		"a trigger is no wall":    {with() + entity("classname=trigger_use", hole("T", "trigger")), out},
		"a func_group is a wall":  {with() + entity("classname=func_group", hole("G", "clip")), ""},
		"a brush model is a wall": {with() + entity("classname=script_brushmodel\ntargetname=panel", hole("M", "clip")), ""},

		"onto a deadly floor": {with(box("LOW", "caulk", vec{144, -300, -100}, vec{600, 300, -84})) + entity("classname=trigger_hurt\ndmg=1000", box("HURT", "trigger", vec{140, -300, -84}, vec{600, 300, -80})), ""},
		"beside a slanted trigger_hurt": {with() + entity("classname=trigger_hurt\ndmg=1000", box("HURT", "trigger", vec{100, -300, -300}, vec{600, 300, -200},
			plane(vec{600, -300, 0}, vec{100, 300, 0}, vec{600, -300, 1}, "trigger"))), out}, // cut from its box's corner

		// a ceiling a jump would put them on top of, the way out over it
		"over a ceiling 41 to 49 up":        {with(box("WALL", "clip", vec{128, -32, 0}, vec{144, 32, 49}), box("SLAB", "clip", vec{-128, -128, 41}, vec{128, 128, 49})), ""},
		"through a trigger_hurt to a floor": {with(box("LOW", "caulk", vec{-600, -600, -2000}, vec{600, 600, -1990})) + entity("classname=trigger_hurt\ndmg=1000", box("HURT", "trigger", vec{-900, -900, -300}, vec{900, 900, -200})), ""},
		"past a trigger_hurt of 20":         {with() + entity("classname=trigger_hurt\ndmg=20", hole("HURT", "trigger")), ""},
		"past a trigger_hurt of 19":         {with() + entity("classname=trigger_hurt\ndmg=19", hole("HURT", "trigger")), out},
		"past a trigger_hurt left as it is": {with() + entity("classname=trigger_hurt", hole("HURT", "trigger")), out},

		"past a door to buy": {with(next) + entity("classname=script_brushmodel\ntargetname=door1", hole("M", "clip")) + entity("classname=trigger_use\ntargetname=zombie_door\ntarget=door1", hole("T", "trigger")),
			"walking falls at [287 79 0], 331 wide"},
		"past debris to buy": {with() + entity("classname=script_brushmodel\ntargetname=door1", hole("M", "clip")) + entity("classname=trigger_use\ntargetname=zombie_debris\ntarget=door1", hole("T", "trigger")), out},
	} {
		t.Run(name, func(t *testing.T) {
			if got := says(check(t, c.body)); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestAPlayerClimbsStairsAndSlopesNotCliffs(t *testing.T) {
	// a second room past the hole, higher, with no wall at its far end
	high := func(z float64, more ...string) string {
		return with(append(more, box("HIGH", "caulk", vec{240, -32, -16}, vec{400, 32, z}),
			box("HN", "clip", vec{144, 32, -16}, vec{400, 48, 400}), box("HS", "clip", vec{144, -48, -16}, vec{400, -32, 400}))...)
	}
	stairs := func(rise float64) (out []string) {
		for i := range 6 {
			x := 144 + 16*float64(i)
			out = append(out, box(fmt.Sprint("S", i), "caulk", vec{x, -32, -16}, vec{x + 16, 32, rise * float64(i+1)}))
		}
		return out
	}
	for name, c := range map[string]struct{ body, want string }{
		"steps of 16":           {high(96, stairs(16)...), "walking falls at [415 1 96], 76 wide"},
		"steps of 18":           {high(108, stairs(18)...), "walking falls at [415 1 108], 76 wide"},
		"steps of 20":           {high(120, stairs(20)...), "jumping falls at [415 -1 120], 76 wide"},
		"a slope of 40 degrees": {high(80, ramp("RAMP", vec{144, -32, 0}, vec{240, 32, 80})), "walking falls at [415 1 80], 76 wide"},
		"a slope of 60 degrees": {high(166, ramp("RAMP", vec{144, -32, 0}, vec{240, 32, 166}), box("F", "caulk", vec{143, -32, -16}, vec{240, 32, 0})), ""},
		"a step, a gap over it": {high(18, box("F", "caulk", vec{143, -32, -16}, vec{240, 32, 0}), box("LINTEL", "clip", vec{230, -32, 18 + 32}, vec{250, 32, 200})), "walking falls at [415 1 18], 76 wide"},
		"a step, a lower gap":   {high(18, box("F", "caulk", vec{143, -32, -16}, vec{240, 32, 0}), box("LINTEL", "clip", vec{230, -32, 18 + 31}, vec{250, 32, 200})), ""},
		"a steep kerb":          {high(12, ramp("KERB", vec{236, -32, 0}, vec{240, 32, 12}), box("F", "caulk", vec{143, -32, -16}, vec{240, 32, 0})), "walking falls at [415 1 12], 76 wide"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := says(check(t, c.body)); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestACurveStopsWhereItsSurfaceIs(t *testing.T) {
	// an arc through the hole: its middle control points are 64 past the wall,
	// its surface 32
	row := func(z float64) []vec { return []vec{{136, -32, z}, {200, 0, z}, {136, 32, z}} }
	arc := sheet("curve", "caulk", row(0), row(64), row(128))
	floor := box("FLOOR2", "caulk", vec{144, -64, -16}, vec{240, 64, 0})
	r := check(t, with(arc, floor))
	if says(r) != "" || r.Max[0] < 145 || r.Max[0] > 155 { // 168, less a body's half
		t.Errorf("%q, reached x %g", says(r), r.Max[0])
	}
	if rows := bend([][]vec{{{0, 0, 0}, {1, 0, 0}}, {{0, 1, 0}, {1, 1, 0}}}); len(rows) != 2 || len(rows[0]) != 2 {
		t.Errorf("four points are no curve: %v", rows)
	}
}

func zones(brushes ...string) string {
	s := ""
	for i, b := range brushes {
		s += entity(fmt.Sprintf("classname=info_volume\nscript_noteworthy=player_volume\ntargetname=zone%d", i+1), b)
	}
	return s
}

func TestAFloorNoZoneHoldsIsAnOpening(t *testing.T) {
	closed := with(box("DOOR", "clip", vec{128, -32, 0}, vec{144, 32, 128}))
	west := box("Z1", "volume", vec{-128, -128, 0}, vec{0, 128, 128})
	whole := box("Z1", "volume", vec{-128, -128, 0}, vec{128, 128, 128})
	away := box("Z2", "volume", vec{1000, 0, 0}, vec{1100, 100, 100})
	for name, c := range map[string]struct {
		body, want string
		unvisited  []string
	}{
		"every floor in a zone": {closed + zones(whole), "", nil},
		"half of it":            {closed + zones(west), "walking unzoned at [17 1 0], 256 wide", nil}, // the zone, and a body's half
		"the rest a life_brush": {closed + zones(west) + entity("classname=script_brushmodel\nscript_noteworthy=x", box("X", "clip_ai", vec{}, vec{1, 1, 1})) + entity("classname=info_volume\nscript_noteworthy=life_brush", box("L", "volume", vec{0, -128, 0}, vec{128, 128, 64})), "", nil},
		"a zone out of reach":   {closed + zones(whole, away), "", []string{"zone2"}},
		"a zone of two brushes": {closed + zones(whole) + entity("classname=info_volume\nscript_noteworthy=player_volume\ntargetname=zone1", away), "", nil},
		"a zone above the head": {closed + zones(west, box("Z2", "volume", vec{0, -128, 80}, vec{128, 128, 128})), "walking unzoned at [17 1 0], 256 wide", []string{"zone2"}},
		"a zone at the head":    {closed + zones(west, box("Z2", "volume", vec{0, -128, 70}, vec{128, 128, 128})), "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			r := check(t, c.body)
			if got := says(r); got != c.want || !slices.Equal(r.Unvisited, c.unvisited) {
				t.Errorf("got  %q, unvisited %q\nwant %q, %q", got, r.Unvisited, c.want, c.unvisited)
			}
		})
	}
}

func TestOpeningsComeTheWidestFirstEachWithItsBrushes(t *testing.T) {
	// the south wall gives way to a mesh with a gap at its west end, 48 wide,
	// and another floor under everything has one 96 wide
	walls := slices.DeleteFunc(room(), func(s string) bool { return strings.Contains(s, "SOUTH") })
	mesh := sheet("mesh", "caulk", []vec{{-80, -144, 0}, {144, -144, 0}}, []vec{{-80, -144, 256}, {144, -144, 256}})
	low := []string{box("LOW", "caulk", vec{-144, -144, -416}, vec{144, 144, -400}), box("LW", "clip", vec{-144, -144, -400}, vec{-128, 144, -16}),
		box("LS", "clip", vec{-128, -144, -400}, vec{144, -128, -16}), box("LN", "clip", vec{-128, 128, -400}, vec{144, 144, -16}), box("LE", "clip", vec{128, -32, -400}, vec{144, 128, -16})}
	r := check(t, world(append(append(walls, mesh), low...)...)+spawn+entity("classname=info_player_start\norigin=0 0 -392"))
	want := "walking falls at [159 -79 -400], 108 wide; walking falls at [159 1 0], 76 wide; walking falls at [-103 -159 0], 60 wide"
	if got := says(r); got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
	for i, want := range [][]string{{"{LE}", "{LOW}"}, {"{EAST1}", "{EAST2}"}, {"{SHEET}", "{WEST}"}} {
		if got := near(r.Openings[i]); !slices.Equal(got, want) {
			t.Errorf("%d: near %v, want %v", i, got, want)
		}
	}
}

func TestLeaksThatAlmostTouchAreOneOpening(t *testing.T) {
	at := func(x, y int, z float64) leak { return leak{place: place{column{x, y}, z}, what: falls} }
	jump := at(1, 0, 0)
	jump.jumping = true
	out := at(0, 1, 0)
	out.what = unzoned
	for name, c := range map[string]struct {
		b    leak
		want int
	}{
		"two columns over":    {at(2, 0, 0), 1},
		"two columns back":    {at(-2, 0, 0), 1},
		"across":              {at(2, -2, 0), 1},
		"three columns over":  {at(3, 0, 0), 2},
		"three columns north": {at(0, 3, 0), 2},
		"a leap higher":       {at(1, 1, leap), 1},
		"higher":              {at(1, 1, leap+1), 2},
		"jumping":             {jump, 2},
		"where no zone is":    {out, 2},
	} {
		f := &flood{scene: &scene{}, leaks: []leak{at(0, 0, 0), c.b}}
		if got := len(f.openings()); got != c.want {
			t.Errorf("%s: %d openings, want %d", name, got, c.want)
		}
	}
}

func near(o Opening) []string {
	var out []string
	for _, p := range o.Near {
		out = append(out, p.Brush.Guid())
	}
	slices.Sort(out)
	return out
}

// What can't be read, or holds nothing, stops nobody.
func TestABrokenBrushStopsNobody(t *testing.T) {
	lo, hi := vec{128, -32, 0}, vec{144, 32, 128}
	whole := box("DOOR", "clip", lo, hi)
	for name, brush := range map[string]string{
		"a face cut short":  strings.Replace(whole, " 16384 16384 0 0 0 0\n", "\n", 1),
		"turned inside out": box("DOOR", "clip", hi, lo),
		"a patch cut short": strings.Replace(sheet("mesh", "caulk", []vec{lo, {128, 32, 0}}, []vec{{128, -32, 128}, {128, 32, 128}}), "2 2 16 8", "3 2 16 8", 1),
	} {
		if got := says(check(t, with(brush))); got != "walking falls at [159 1 0], 76 wide" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestCheckSaysWhatItRead(t *testing.T) {
	r := check(t, with()+entity("classname=misc_model\nuse_collmap=1")+entity("classname=misc_model")+entity("classname=misc_prefab\nmodel=_prefabs/gone.map"))
	if r.Models != 1 || len(r.Missing) != 1 || r.Missing[0].Model != "_prefabs/gone.map" || r.Partial {
		t.Errorf("%+v", r)
	}
	if r.Min != (vec{-113, -113, 0}) || r.Max != (vec{157, 113, 0}) || math.Abs(r.Floor-54000) > 2000 {
		t.Errorf("reached %v to %v, %g", r.Min, r.Max, r.Floor)
	}
}

func TestAMapTooBigIsWalkedInPart(t *testing.T) {
	old := maxPlaces
	t.Cleanup(func() { maxPlaces = old })
	maxPlaces = 2000
	r := check(t, with())
	if !r.Partial || r.Floor < 8000 || r.Floor > 9000 || r.Openings != nil {
		t.Errorf("partial %v, floor %g, %s", r.Partial, r.Floor, says(r))
	}
}

func TestAPlayerStartsSomewhere(t *testing.T) {
	bare := world(room()...)
	if _, err := try(t, bare); !errors.Is(err, ErrNoStart) {
		t.Errorf("no spawn: %v", err)
	}
	for _, class := range []string{"classname=mp_dm_spawn\norigin=0 0 8", "classname=script_struct\ntargetname=player_respawn_point\norigin=0 0 8",
		"classname=script_struct\ntargetname=initial_spawn_points\norigin=0 0 8"} {
		if got := says(check(t, bare+entity(class))); !strings.HasPrefix(got, "walking falls") {
			t.Errorf("%s: %q", class, got)
		}
	}
	if _, err := try(t, bare+entity("classname=script_struct\norigin=0 0 8")); !errors.Is(err, ErrNoStart) {
		t.Errorf("a struct that is no spawn: %v", err)
	}
	if got := says(check(t, bare, vec{0, 0, 8})); !strings.HasPrefix(got, "walking falls") {
		t.Errorf("from a point: %q", got)
	}
	if got := says(check(t, bare+entity("classname=info_player_start"))); !strings.HasPrefix(got, "walking falls") {
		t.Errorf("at 0 0 0, which Radiant doesn't write: %q", got)
	}
	void := entity("classname=info_player_start\norigin=2000 0 8")
	if got, want := says(check(t, with()+void)), "walking falls at [159 1 0], 76 wide; walking falls at [2001 1 8], 30 wide"; got != want {
		t.Errorf("a spawn over nothing: got %q, want %q", got, want)
	}
	if _, err := try(t, bare, vec{136, 100, 8}); err == nil || !strings.Contains(err.Error(), "[136 100 8]") {
		t.Errorf("from inside a wall: %v", err)
	}
	if _, err := Check(t.TempDir(), "gone.map", nil, materials); err == nil {
		t.Error("a map that isn't there")
	}
}

// A door and what opens it are linked by a name Radiant gives, the same in every
// prefab: each prefab's is its own.
func TestADoorOpensInItsOwnPrefab(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte("iwmap 4\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("panel.map", world()+entity("classname=script_brushmodel\ntargetname=auto1", box("PANEL", "clip", vec{128, -32, 0}, vec{144, 32, 128})))
	write("door.map", world()+entity("classname=script_brushmodel\ntargetname=auto1", box("DOOR", "clip", vec{-144, -32, 0}, vec{-128, 32, 128}))+
		entity("classname=trigger_use\ntargetname=zombie_door\ntarget=auto1"))
	prefab := func(name, more string) string { return entity("classname=misc_prefab\nmodel=" + name + more) }
	body := strings.Replace(with(), box("WEST", "clip", vec{-144, -144, 0}, vec{-128, 144, 256}),
		box("WEST1", "clip", vec{-144, -144, 0}, vec{-128, -32, 256})+box("WEST2", "clip", vec{-144, 32, 0}, vec{-128, 144, 256}), 1)
	for name, c := range map[string]struct{ body, want string }{
		"the panel stays shut": {body + prefab("panel.map", "") + prefab("door.map", ""), "walking falls at [-159 1 0], 76 wide"},
		"the prefab is a zone": {body + prefab("panel.map", "") + prefab("door.map", "") + prefab("volume.map", "\nscript_noteworthy=player_volume"), "walking unzoned at [1 97 0], 256 wide; walking falls at [-159 1 0], 76 wide"},
	} {
		write("volume.map", world()+entity("classname=info_volume", box("Z1", "volume", vec{-300, -300, 0}, vec{300, 80, 128})))
		write("zm_a.map", c.body)
		r, err := Check(root, filepath.Join(root, "zm_a.map"), nil, materials)
		if err != nil {
			t.Fatal(err)
		}
		if got := says(r); got != c.want {
			t.Errorf("%s: got  %q\nwant %q", name, got, c.want)
		}
	}
}

// Treyarch's maps are closed. A player reaches every zone of theirs.
func TestStockMapsAreClosed(t *testing.T) {
	root := os.Getenv("TA_TOOLS_PATH")
	if root == "" {
		t.Skip("set TA_TOOLS_PATH to check the install's stock maps")
	}
	w, err := gdt.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	read := func(name string) bool {
		stops, ok := known[name]
		if !ok {
			stops = w.StopsPlayers(name)
			known[name] = stops
		}
		return stops
	}
	for _, rel := range []string{"zm/zm_giant.map", "mp/mp_sector.map"} {
		r, err := Check(filepath.Join(root, "map_source"), filepath.Join(root, "map_source", filepath.FromSlash(rel)), nil, read)
		if err != nil {
			t.Error(err)
			continue
		}
		if len(r.Openings) > 0 || len(r.Unvisited) > 0 || r.Partial || r.Floor < 4e6 {
			t.Errorf("%s: %s, unvisited %v, floor %g", rel, says(r), r.Unvisited, r.Floor)
		}
	}
}

// Floor is what players walk to, on whole multiples of the distance asked: not
// what they jump on.
func TestFloor(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "zm_a.map")
	write := func(body string) {
		if err := os.WriteFile(path, []byte("iwmap 4\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(with(box("GATE", "clip", vec{128, -32, 0}, vec{144, 32, 256}), box("STEP", "caulk", vec{64, -32, 0}, vec{128, 32, 16}), box("CRATE", "caulk", vec{-128, -32, 0}, vec{-64, 32, 40})))
	floor, err := Floor(root, path, 16, materials)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[vec]bool{}
	for _, p := range floor {
		seen[p] = true
		if math.Mod(p[0], 16) != 0 || math.Mod(p[1], 16) != 0 {
			t.Fatalf("%v is off the grid", p)
		}
	}
	if !seen[vec{96, 0, 16}] || !seen[vec{0, 0, 0}] || !seen[vec{-96, 96, 0}] || seen[vec{-96, 0, 40}] || len(seen) != len(floor) || len(floor) > 15*15 {
		t.Errorf("%d points: %v", len(floor), floor)
	}
	write(world(room()...))
	if _, err := Floor(root, path, 16, materials); !errors.Is(err, ErrNoStart) {
		t.Errorf("a map with no spawn: %v", err)
	}
}
