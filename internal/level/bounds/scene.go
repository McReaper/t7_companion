package bounds

import (
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
)

// Material is what a material does to a player.
type Material struct {
	Stops bool // it stops them: a clip for players, or a solid surface
	Sky   bool // it is the sky: whoever stands on it is out of the map
}

// solid is something a player bumps into: a convex brush, or a triangle of a
// patch.
type solid struct {
	planes []geom.Plane // nil for a triangle
	tri    [3]mapfile.Vec3
	box    geom.Box
	sky    bool
	from   mapsrc.Placed
}

// zone is a brush of the volumes where the zombies' script lets a player live.
type zone struct {
	solid
	name    string
	entered atomic.Bool
}

// scene is a map as a player meets it.
type scene struct {
	solids []solid
	zones  []*zone // none in a mode without zones
	guards []solid // what takes care of a player who gets there: it kills them, or counts them out of bounds
	starts []mapfile.Vec3
	models int // models that bring their own collision, which isn't read
}

// readScene reads the .map at path and its prefabs.
func readScene(mapSource, path string, materials func(string) Material) (*scene, []mapsrc.Missing, error) {
	s := &scene{}
	doors := map[string]bool{} // what a buy opens, by targetname
	movers := map[string][]solid{}
	missing, err := mapsrc.Walk(mapSource, path, func(p mapsrc.Placed) {
		if p.Brush == nil {
			s.entity(p, doors)
			return
		}
		class := strings.ToLower(p.Entity.Class())
		name, _ := p.Key("targetname")
		use, _ := p.Key("script_noteworthy")
		switch {
		case class == "worldspawn" || strings.HasPrefix(class, "func_"):
			s.solids = append(s.solids, solidsOf(p, materials)...)
		case class == "script_brushmodel":
			movers[name] = append(movers[name], solidsOf(p, materials)...)
		case use == "player_volume" || use == "life_brush":
			for _, b := range solidsOf(p, everything) {
				s.zones = append(s.zones, &zone{solid: b, name: name})
			}
		case class == "trigger_hurt" && deadly(p) || class == "trigger_out_of_bounds" || use == "kill_brush":
			s.guards = append(s.guards, solidsOf(p, everything)...)
		}
	})
	for name, m := range movers {
		if !doors[name] {
			s.solids = append(s.solids, m...)
		}
	}
	return s, missing, err
}

func everything(string) Material { return Material{Stops: true} }

// deadly tells whether a trigger_hurt kills whoever runs into it. It takes its
// dmg each server frame, 20 a second, and a player has 100: under 20, they have
// the time to run through one 64 deep.
func deadly(hurt mapsrc.Placed) bool {
	v, _ := hurt.Key("dmg") // 5 when it has none (t7.def.json)
	dmg, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	return err == nil && dmg >= 20
}

// entity notes a place players start from, what a buy opens, and a model that
// brings its own collision.
func (s *scene) entity(p mapsrc.Placed, doors map[string]bool) {
	name, _ := p.Key("targetname")
	own, _ := p.Key("use_collmap")
	switch class := strings.ToLower(p.Entity.Class()); {
	case class == "misc_model" && own == "1":
		s.models++
	case name == "zombie_door" || name == "zombie_debris":
		if target, _ := p.Key("target"); target != "" {
			doors[target] = true
		}
	case class == "info_player_start", strings.HasPrefix(class, "mp_") && strings.Contains(class, "spawn"),
		class == "script_struct" && (name == "initial_spawn_points" || name == "player_respawn_point"):
		s.starts = append(s.starts, p.Origin())
	}
}

// solidsOf is what a brush or patch opposes to a player, nothing when they go
// through it.
func solidsOf(p mapsrc.Placed, materials func(string) Material) []solid {
	contents := p.Brush.Contents()
	if strings.Contains(contents, "nonColliding") || strings.Contains(strings.ToLower(contents), "weaponclip") {
		return nil
	}
	if p.Brush.Kind() != mapfile.KindFaces {
		return patchSolids(p, materials)
	}
	faces, err := p.Brush.Faces()
	if err != nil {
		return nil
	}
	s := solid{from: p}
	stops := false
	for _, f := range faces {
		m := materials(f.Material)
		stops, s.sky = stops || m.Stops, s.sky || m.Sky
	}
	if !stops {
		return nil
	}
	s.planes, _ = p.Planes()
	for _, v := range geom.Vertices(s.planes) {
		s.box.Add(v)
	}
	if !s.box.Ok {
		return nil
	}
	return []solid{s}
}

func patchSolids(p mapsrc.Placed, materials func(string) Material) []solid {
	patch, err := p.Brush.Patch()
	if err != nil {
		return nil
	}
	m := materials(patch.Material)
	if !m.Stops {
		return nil
	}
	rows, _ := p.Rows()
	if p.Brush.Kind() == mapfile.KindCurve {
		rows = bend(rows)
	}
	var out []solid
	for i := 1; i < len(rows); i++ {
		for j := 1; j < len(rows[i]); j++ {
			a, b, c, d := rows[i-1][j-1], rows[i-1][j], rows[i][j-1], rows[i][j]
			for _, t := range [][3]mapfile.Vec3{{a, b, c}, {b, d, c}} {
				s := solid{tri: t, sky: m.Sky, from: p}
				for _, v := range t {
					s.box.Add(v)
				}
				out = append(out, s)
			}
		}
	}
	return out
}

// bends is how many pieces a curve's three control points become.
const bends = 4

// bend is a curve's surface from its control points: a quadratic Bézier each
// way for every three of them, or the points themselves when they don't come in
// threes.
func bend(rows [][]mapfile.Vec3) [][]mapfile.Vec3 {
	if len(rows)%2 == 0 || len(rows[0])%2 == 0 {
		return rows
	}
	lines := make([][]mapfile.Vec3, len(rows))
	for i, row := range rows {
		lines[i] = bendLine(row)
	}
	out := make([][]mapfile.Vec3, (len(rows)-1)/2*bends+1)
	for j := range lines[0] {
		column := make([]mapfile.Vec3, len(lines))
		for i := range lines {
			column[i] = lines[i][j]
		}
		for i, v := range bendLine(column) {
			out[i] = append(out[i], v)
		}
	}
	return out
}

func bendLine(p []mapfile.Vec3) []mapfile.Vec3 {
	out := []mapfile.Vec3{p[0]}
	for i := 2; i < len(p); i += 2 {
		for k := 1; k <= bends; k++ {
			t := float64(k) / bends
			var v mapfile.Vec3
			for x := range v {
				v[x] = (1-t)*(1-t)*p[i-2][x] + 2*t*(1-t)*p[i-1][x] + t*t*p[i][x]
			}
			out = append(out, v)
		}
	}
	return out
}
