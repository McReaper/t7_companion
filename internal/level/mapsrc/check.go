package mapsrc

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

const (
	// maxFaces is how many a brush may have before cod2map's cuts risk adding
	// points past its limit of 64 on one of them (seen on rubble's hulls; 32
	// was enough).
	maxFaces = 32
	// thin is a brush's thickness, in units, under which it is a sliver.
	thin = 0.1
	// planeLimit is cod2map's MAX_MAP_PLANES, and planeWarn where the count,
	// which is not quite cod2map's own, gets close.
	planeLimit = 131072
	planeWarn  = 100000
)

// Problem is something of the map that stops cod2map, or may.
type Problem struct {
	Level  string // "error" or "warning"
	Text   string
	GUID   string // the brush's, or the misc_prefab's
	Class  string // the entity that owns the brush, "" for the worldspawn
	File   string // the .map that holds it, relative to map_source
	At     mapfile.Vec3
	Placed int // how many times the map holds it, its prefab placed as many
}

// PlaneShare is how many of the map's planes one .map file brings, those it
// shares with others counted for each.
type PlaneShare struct {
	File   string
	Planes int
}

// Report is what Check found.
type Report struct {
	Brushes  int
	Files    int // the map and the prefabs with brushes
	Planes   int // distinct ones, a plane and its back as one
	Problems []Problem
	Shares   []PlaneShare // the files with the most planes first, when there are too many
}

// Check reads the .map at path and its prefabs, and finds what stops a
// compile: errors first, then in the map's order.
func Check(mapSource, path string) (*Report, error) {
	r := &Report{}
	c := checker{report: r, seen: map[*mapfile.Brush]int{}, planes: map[planeKey]bool{}, byFile: map[string]map[planeKey]bool{}}
	missing, err := Walk(mapSource, path, c.brush)
	if err != nil {
		return nil, err
	}
	for _, m := range missing {
		r.Problems = append(r.Problems, Problem{Level: "error", Text: fmt.Sprintf("the prefab %q isn't there", m.Model), GUID: m.ID, Class: "misc_prefab", File: m.File, At: m.At, Placed: 1})
	}
	slices.SortStableFunc(r.Problems, func(a, b Problem) int { return cmp.Compare(a.Level, b.Level) })
	r.Files, r.Planes = len(c.byFile), len(c.planes)
	r.share(c.byFile)
	return r, nil
}

// share says which files bring the planes, when the map has too many.
func (r *Report) share(byFile map[string]map[planeKey]bool) {
	if r.Planes <= planeWarn {
		return
	}
	for _, f := range slices.Sorted(maps.Keys(byFile)) {
		r.Shares = append(r.Shares, PlaneShare{f, len(byFile[f])})
	}
	slices.SortStableFunc(r.Shares, func(a, b PlaneShare) int { return b.Planes - a.Planes })
}

type checker struct {
	report *Report
	seen   map[*mapfile.Brush]int // a brush's problem in the report, -1 for none
	planes map[planeKey]bool
	byFile map[string]map[planeKey]bool
}

func (c *checker) brush(p Placed) {
	if p.Brush == nil || p.Brush.Kind() != mapfile.KindFaces {
		return
	}
	c.report.Brushes++
	planes, err := p.Planes()
	if c.byFile[p.File] == nil {
		c.byFile[p.File] = map[planeKey]bool{}
	}
	for _, pl := range planes {
		k := keyOf(pl)
		c.planes[k], c.byFile[p.File][k] = true, true
	}
	if i, again := c.seen[p.Brush]; again { // its prefab is placed once more
		if i >= 0 {
			c.report.Problems[i].Placed++
		}
		return
	}
	c.seen[p.Brush] = -1
	level, text := "error", ""
	if err != nil {
		text = "its faces can't be read: " + err.Error()
	} else {
		level, text = verdict(planes)
	}
	if text == "" {
		return
	}
	c.seen[p.Brush] = len(c.report.Problems)
	class := p.Entity.Class()
	if class == "worldspawn" {
		class = ""
	}
	c.report.Problems = append(c.report.Problems, Problem{Level: level, Text: text, GUID: p.Brush.Guid(), Class: class, File: p.File, At: p.Centre(), Placed: 1})
}

// verdict is what a brush's planes make of it: "" for a sound one. An open
// brush is an error though cod2map lets some through: the game then has a
// brush that goes on without end. Two stock brushes have a face with no plane,
// and a few of all maps enclose nothing: both compile, so they are warnings.
func verdict(planes []geom.Plane) (level, text string) {
	if slices.ContainsFunc(planes, func(p geom.Plane) bool { return p.N == mapfile.Vec3{} }) {
		return "warning", "a face's three points make no plane: cod2map leaves that face out (degenerate plane)"
	}
	corners := geom.Vertices(planes)
	switch {
	case open(planes) && (len(corners) > 0 || !anyMeet(planes)):
		return "error", fmt.Sprintf("open: its %d planes leave a side without end, and cod2map can stop on it (Winding point limit)", len(planes))
	case len(corners) < 4 || thickness(planes, corners) <= geom.Eps:
		return "warning", fmt.Sprintf("its %d planes enclose nothing: there is nothing of it in the game", len(planes))
	case len(planes) > maxFaces:
		return "warning", fmt.Sprintf("%d faces: past %d, cod2map's cuts can go over its 64 points on one of them (Winding point limit) — use a box or a simpler hull", len(planes), maxFaces)
	}
	if t := thickness(planes, corners); t < thin {
		return "warning", fmt.Sprintf("a sliver, %.3f units thick", t)
	}
	return "", ""
}

// thickness is how far the corner farthest from a face is from it, for the
// face where that is least.
func thickness(planes []geom.Plane, corners []mapfile.Vec3) float64 {
	least := math.Inf(1)
	for _, p := range planes {
		far := 0.0
		for _, v := range corners {
			far = max(far, geom.Dot(p.N, v)-p.D)
		}
		least = min(least, far)
	}
	return least
}

// open tells whether the space the planes hold goes on without end: a
// direction leaves none of them, and if one does, one along the edge of two
// planes does.
func open(planes []geom.Plane) bool {
	const eps = 1e-6
	edges := false
	for i, a := range planes {
		for _, b := range planes[i+1:] {
			d := geom.Cross(a.N, b.N)
			l := math.Sqrt(geom.Dot(d, d))
			if l < eps {
				continue
			}
			edges = true
			for _, s := range []float64{1 / l, -1 / l} {
				if !slices.ContainsFunc(planes, func(p geom.Plane) bool { return geom.Dot(p.N, d)*s < -eps }) {
					return true
				}
			}
		}
	}
	return !edges
}

// anyMeet tells whether three of the planes meet in a point: when none do, the
// planes run along one line, and what they hold goes on along it.
func anyMeet(planes []geom.Plane) bool {
	for i, a := range planes {
		for j, b := range planes[i+1:] {
			for _, c := range planes[i+j+2:] {
				if _, ok := geom.Meet(a, b, c); ok {
					return true
				}
			}
		}
	}
	return false
}

// planeKey is a plane to a ten-thousandth of its normal and a hundredth of a
// unit, the same for its back.
type planeKey [4]int64

func keyOf(p geom.Plane) planeKey {
	k := planeKey{int64(math.Round(p.N[0] * 1e4)), int64(math.Round(p.N[1] * 1e4)), int64(math.Round(p.N[2] * 1e4)), int64(math.Round(p.D * 100))}
	for _, n := range k[:3] {
		if n == 0 {
			continue
		}
		if n < 0 {
			for i := range k {
				k[i] = -k[i]
			}
		}
		break
	}
	return k
}
