package cli

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/gdt"
	"github.com/McReaper/t7_companion/internal/level"
	"github.com/McReaper/t7_companion/internal/level/bounds"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

const maxOpenings = 20

// mapBoundsOut is a map_bounds answer.
type mapBoundsOut struct {
	Map       string       `json:"map"`
	Openings  []mapOpening `json:"openings"` // the widest first
	More      string       `json:"more,omitempty"`
	Reached   [][]float64  `json:"reached"`                     // the box of the floor players get to: its least corner, its greatest
	Unvisited []string     `json:"zones_not_reached,omitempty"` // zones no player enters
	Notes     []string     `json:"notes,omitempty"`             // what the answer leaves out
}

type mapOpening struct {
	At    []float64  `json:"at"`    // a player's feet as they leave, in the map's space
	Width float64    `json:"width"` // about
	By    string     `json:"by"`    // "walking" or "jumping"
	Then  string     `json:"then"`
	Near  []mapBrush `json:"near"` // the nearest brushes, two at most
}

type mapBrush struct {
	ID string `json:"id"`           // in its file, as map_find with map takes it
	In string `json:"in,omitempty"` // the prefab that holds it, "" for the map itself
}

// mapBounds finds where a player leaves the map, from its .map file and its
// prefabs. from is a point to start from, "" for the map's spawns.
func mapBounds(toolsPath, mapArg, from string) (*mapBoundsOut, error) {
	root := toolsRoot(toolsPath)
	if root == "" {
		return nil, fmt.Errorf("no mod-tools path: pass tools_path / --tools-path or set TA_TOOLS_PATH")
	}
	path, err := mapFile(root, mapArg)
	if err != nil {
		return nil, err
	}
	var starts []mapfile.Vec3
	if from != "" {
		p, ok := geom.ParseVec3(strings.ReplaceAll(from, ",", " "))
		if !ok {
			return nil, fmt.Errorf("from %q: give a point as x y z", from)
		}
		starts = append(starts, p)
	}
	w, err := gdt.Open(root)
	if err != nil {
		return nil, err
	}
	src := filepath.Join(root, "map_source")
	r, err := bounds.Check(src, path, starts, playerMaterials(w))
	if errors.Is(err, bounds.ErrNoStart) {
		return nil, fmt.Errorf("%s: %w: give a point (from)", baseName(path), err)
	}
	if err != nil {
		return nil, err
	}
	self := path
	if rel, err := filepath.Rel(src, path); err == nil {
		self = rel
	}
	return mapBoundsAnswer(r, baseName(path), filepath.ToSlash(self)), nil
}

// playerMaterials reads what each material does to a player, once.
func playerMaterials(w *gdt.Workspace) func(string) bounds.Material {
	known := map[string]bounds.Material{}
	return func(name string) bounds.Material {
		m, ok := known[name]
		if !ok {
			m.Stops, m.Sky = w.StopsPlayers(name)
			known[name] = m
		}
		return m
	}
}

// mapBoundsAnswer is the answer of a report on the map named, self its file as
// the report names files.
func mapBoundsAnswer(r *bounds.Report, name, self string) *mapBoundsOut {
	out := &mapBoundsOut{Map: name, Openings: []mapOpening{}, Reached: [][]float64{vec(r.Min), vec(r.Max)}, Unvisited: r.Unvisited}
	for _, o := range r.Openings[:min(len(r.Openings), maxOpenings)] {
		m := mapOpening{At: vec(o.At), Width: math.Round(o.Width), By: "walking", Then: "falls out of the map", Near: []mapBrush{}}
		if o.Jumping {
			m.By = "jumping"
		}
		if o.Unzoned {
			m.Then = "stands in no zone: the script kills them within seconds"
		}
		for _, p := range o.Near {
			b := mapBrush{ID: level.NewIDs([]string{p.Brush.Guid()}).Short(p.Brush.Guid())}
			if p.File != self {
				b.In = p.File
			}
			m.Near = append(m.Near, b)
		}
		out.Openings = append(out.Openings, m)
	}
	if n := len(r.Openings) - len(out.Openings); n > 0 {
		out.More = fmt.Sprintf("%d more", n)
	}
	for _, m := range r.Missing {
		out.Notes = append(out.Notes, fmt.Sprintf("the prefab %q isn't there: what it holds is left out", m.Model))
	}
	if r.Models > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("%d models bring their own collision (use_collmap), which isn't read: an opening one of them fills is none", r.Models))
	}
	if r.Partial {
		out.Notes = append(out.Notes, "the map is too big to walk whole: what is past \"reached\" wasn't looked at, nor what takes a jump")
	}
	return out
}
