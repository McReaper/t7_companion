package navmesh

import (
	"cmp"
	"slices"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/bounds"
	"github.com/McReaper/t7_companion/internal/level/geom"
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
)

// wide is the least width of a stretch worth a word, in units: the mesh stops a
// little short of what stands on a floor, and leaves out what an AI doesn't fit
// on.
const wide = 64.0

// Island is a piece of the mesh players walk on, and no AI on the players' piece
// gets to.
type Island struct {
	Box    geom.Box // of the floor on it
	Area   float64  // of that floor
	Spawns int      // the zombies' spawn points on it
	Near   bool     // another piece players walk on is near
	Gap    float64  // how far that one is, and where
	At     mapfile.Vec3
	part   int
}

// Spawn is a zombie's spawn point whose zombies don't get to the players.
type Spawn struct {
	From mapsrc.Placed
	Kind string  // its script_noteworthy
	Off  float64 // how far the mesh is, 0 when none is near
	Cut  bool    // it is on the mesh, on a piece that joins none players walk on
}

// Report is what Check found.
type Report struct {
	Floor   float64 // the area players walk
	Covered float64 // that of it on the mesh
	Bare    []Bare
	Islands []Island // the largest first
	Spawns  int      // the zombies' spawn points
	Lost    []Spawn
	Files   []string // the map and its prefabs, relative to map_source
	Missing []mapsrc.Missing
}

// Check compares a compiled mesh with the .map at path.
func Check(mapSource, path string, compiled *hkt.Mesh, materials func(string) bounds.Material) (*Report, error) {
	floor, err := bounds.Floor(mapSource, path, Every, materials)
	if err != nil {
		return nil, err
	}
	c := checker{mesh: New(compiled), report: &Report{Floor: float64(len(floor)) * Every * Every}}
	c.walked(floor)
	for _, b := range c.mesh.uncovered(floor, compiled.Seeds) {
		if b.Width >= wide {
			c.report.Bare = append(c.report.Bare, b)
		}
	}
	c.report.Missing, err = mapsrc.Walk(mapSource, path, c.entity)
	return c.report, err
}

type checker struct {
	mesh   *Mesh
	report *Report
	home   int // the players' piece, -1 when they walk on no mesh
}

// walked sorts the players' floor by the piece of mesh under it: theirs is the
// one that holds the most of it.
func (c *checker) walked(floor []mapfile.Vec3) {
	on := map[int]*Island{}
	for _, p := range floor {
		part := c.mesh.under(p)
		if part < 0 {
			continue
		}
		c.report.Covered += Every * Every
		if on[part] == nil {
			on[part] = &Island{part: part}
		}
		on[part].Area += Every * Every
		on[part].Box.Add(p)
	}
	c.home = -1
	var pieces []Island
	walked := map[int]bool{}
	for part, i := range on {
		if i.Area >= wide*wide {
			walked[part] = true
			pieces = append(pieces, *i)
		}
	}
	slices.SortFunc(pieces, func(a, b Island) int { return cmp.Or(cmp.Compare(b.Area, a.Area), cmp.Compare(a.part, b.part)) })
	for n, i := range pieces {
		if n == 0 {
			c.home = i.part
			continue
		}
		i.Gap, i.At, i.Near = c.mesh.gap(i.part, walked)
		c.report.Islands = append(c.report.Islands, i)
	}
}

// entity checks a zombies' spawn point.
func (c *checker) entity(p mapsrc.Placed) {
	if !slices.Contains(c.report.Files, p.File) {
		c.report.Files = append(c.report.Files, p.File)
	}
	kind, _ := p.Key("script_noteworthy")
	if p.Brush != nil || !strings.EqualFold(p.Entity.Class(), "script_struct") || !walks(kind) {
		return
	}
	c.report.Spawns++
	part := c.mesh.under(p.Origin())
	if part < 0 {
		_, off := c.mesh.nearest(p.Origin(), far, far, func(int) bool { return true })
		if off == far {
			off = 0
		}
		c.report.Lost = append(c.report.Lost, Spawn{From: p, Kind: kind, Off: off})
		return
	}
	if i := slices.IndexFunc(c.report.Islands, func(i Island) bool { return i.part == part }); i >= 0 {
		c.report.Islands[i].Spawns++
		return
	}
	if way, _ := p.Key("script_string"); part != c.home && way == "find_flesh" {
		c.report.Lost = append(c.report.Lost, Spawn{From: p, Kind: kind, Cut: true})
	}
}

// walks tells whether a spawn point's script_noteworthy (_zm_zonemgr.gsc) is for
// an AI that goes on the mesh from there: not a parasite, which flies, nor a
// zombie that comes down from a ceiling.
func walks(kind string) bool {
	for k := range strings.FieldsSeq(kind) {
		if strings.HasSuffix(k, "_location") && k != "faller_location" && k != "wasp_location" {
			return true
		}
	}
	return false
}
