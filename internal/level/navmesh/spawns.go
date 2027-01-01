package navmesh

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

// Spawn is a place of the map an AI or a player comes in at, or where a zombie
// attacks a window from.
type Spawn struct {
	Kind string // what the game's scripts take it for: its script_noteworthy, targetname or class
	Name string // its targetname, or its class for an actor_*
	ID   string // its GUID's first 8 digits, as map_find gives it
	At   mapfile.Vec3
}

// Spawns are a compiled map's: the entities of a spawn's class (actor_*,
// info_player_*, anything that says spawn), and the structs the zombies scripts
// look for: those a zone's volume targets (_zm_zonemgr.gsc), the players' first
// spawns and those a player_respawn_point targets, and the windows' exterior_goal.
func Spawns(all []*mapfile.Entity) []Spawn {
	zones, respawns := targets(all)
	var out []Spawn
	for _, e := range all {
		name, _ := e.Key("targetname")
		kind := e.Class()
		if kind == "script_struct" {
			kind = structKind(e, name, zones, respawns)
		} else if strings.HasPrefix(kind, "actor_") {
			kind, name = "actor_*", kind
		} else if !spawnClass(kind) {
			continue
		}
		if kind == "" {
			continue
		}
		at, _ := geom.Origin(e) // at 0 0 0 it has none written
		id, _ := e.Key("guid")
		out = append(out, Spawn{kind, name, strings.ToLower(id), at})
	}
	return out
}

func spawnClass(class string) bool {
	return strings.HasPrefix(class, "info_player_") || strings.Contains(class, "spawn") && class != "worldspawn"
}

// structKind is what a struct is for, "" when it's no spawn.
func structKind(e *mapfile.Entity, name string, zones, respawns map[string]bool) string {
	switch {
	case name == "":
		return ""
	case name == "initial_spawn_points", name == "exterior_goal":
		return name
	case respawns[name]:
		return "player_respawn_point"
	case zones[name]:
		kind, _ := e.Key("script_noteworthy")
		return cmp.Or(kind, "no script_noteworthy")
	}
	return ""
}

// targets are the names the zones' volumes target, and those the
// player_respawn_points do.
func targets(all []*mapfile.Entity) (zones, respawns map[string]bool) {
	zones, respawns = map[string]bool{}, map[string]bool{}
	for _, e := range all {
		target, _ := e.Key("target")
		name, _ := e.Key("targetname")
		what, _ := e.Key("script_noteworthy")
		switch {
		case target == "":
		case e.Class() == "info_volume" && what == "player_volume":
			zones[target] = true
		case name == "player_respawn_point":
			respawns[target] = true
		}
	}
	return zones, respawns
}

// Stand is a spawn and the face nearest to it.
type Stand struct {
	Spawn
	Near // its corners left out
}

// Group are the spawns of a kind whose nearest face is in one piece, the
// farthest from its face first.
type Group struct {
	Kind   string
	Piece  int // its index in Pieces, -1 for those with no face within the radius
	Stands []Stand
}

// Lay finds the face nearest to each spawn, within a radius. The spawns with
// none come first, then by kind and piece.
func (m *Mesh) Lay(spawns []Spawn, radius float64) []Group {
	type key struct {
		kind  string
		piece int
	}
	by := map[key]int{}
	var out []Group
	for _, s := range spawns {
		n := m.nearest(s.At, radius)
		k := key{s.Kind, n.Piece}
		i, ok := by[k]
		if !ok {
			i = len(out)
			by[k] = i
			out = append(out, Group{Kind: s.Kind, Piece: n.Piece})
		}
		out[i].Stands = append(out[i].Stands, Stand{s, n})
	}
	for _, g := range out {
		slices.SortStableFunc(g.Stands, func(a, b Stand) int { return cmp.Compare(b.distance(), a.distance()) })
	}
	slices.SortFunc(out, func(a, b Group) int {
		return cmp.Or(cmp.Compare(min(a.Piece, 0), min(b.Piece, 0)), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Piece, b.Piece))
	})
	return out
}

// nearest is the face nearest to a point, its piece -1 when none is within the
// radius.
func (m *Mesh) nearest(p mapfile.Vec3, radius float64) Near {
	best, d := Near{Piece: -1}, math.Nextafter(radius, math.Inf(1))
	for i, f := range m.Faces {
		off, z := reach(f.Corners, p)
		if n := (Near{Piece: m.part[i], Off: off, Up: z - p[2]}); n.distance() < d {
			best, d = n, n.distance()
		}
	}
	return best
}
