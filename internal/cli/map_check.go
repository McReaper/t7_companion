package cli

import (
	"fmt"
	"path/filepath"

	"github.com/McReaper/t7_companion/internal/level"
	"github.com/McReaper/t7_companion/internal/level/mapsrc"
)

const (
	maxMapProblems = 40
	maxPlaneShares = 5
)

// mapCheckOut is a map_check answer.
type mapCheckOut struct {
	Map      string        `json:"map"`
	Brushes  int           `json:"brushes"`
	Files    int           `json:"files"`  // the map and its prefabs that hold brushes
	Planes   int           `json:"planes"` // distinct ones; cod2map stops at 131072
	Errors   int           `json:"errors"`
	Warnings int           `json:"warnings"`
	Problems []mapProblem  `json:"problems"`
	More     string        `json:"more,omitempty"`
	PlanesBy []planesShare `json:"planes_by,omitempty"` // the files with the most, when the map nears the limit
}

type mapProblem struct {
	Level   string    `json:"level"`
	Problem string    `json:"problem"`
	ID      string    `json:"id,omitempty"` // in its file, as map_find with map takes it
	Class   string    `json:"class,omitempty"`
	In      string    `json:"in,omitempty"` // the prefab that holds it, "" for the map itself
	At      []float64 `json:"at,omitempty"` // in the map's space
	Times   int       `json:"times,omitempty"`
}

type planesShare struct {
	File   string `json:"file"`
	Planes int    `json:"planes"`
}

// mapCheck finds what stops cod2map in a .map file and its prefabs.
func mapCheck(toolsPath, mapArg string) (*mapCheckOut, error) {
	root := toolsRoot(toolsPath)
	if root == "" {
		return nil, fmt.Errorf("no mod-tools path: pass tools_path / --tools-path or set TA_TOOLS_PATH")
	}
	path, err := mapFile(root, mapArg)
	if err != nil {
		return nil, err
	}
	src := filepath.Join(root, "map_source")
	r, err := mapsrc.Check(src, path)
	if err != nil {
		return nil, err
	}
	self := path
	if rel, err := filepath.Rel(src, path); err == nil {
		self = rel
	}
	return mapCheckAnswer(r, baseName(path), filepath.ToSlash(self)), nil
}

// mapCheckAnswer is the answer of a report on the map named, self its file as
// the report names files.
func mapCheckAnswer(r *mapsrc.Report, name, self string) *mapCheckOut {
	out := &mapCheckOut{Map: name, Brushes: r.Brushes, Files: r.Files, Planes: r.Planes, Problems: []mapProblem{}}
	for _, p := range r.Problems {
		if p.Level == "error" {
			out.Errors++
		} else {
			out.Warnings++
		}
		if len(out.Problems) == maxMapProblems {
			continue
		}
		m := mapProblem{Level: p.Level, Problem: p.Text, ID: level.NewIDs([]string{p.GUID}).Short(p.GUID), Class: p.Class, At: vec(p.At)}
		if p.File != self {
			m.In = p.File
		}
		if p.Placed > 1 {
			m.Times = p.Placed
		}
		out.Problems = append(out.Problems, m)
	}
	if n := len(r.Problems) - len(out.Problems); n > 0 {
		out.More = fmt.Sprintf("%d more", n)
	}
	if len(r.Shares) == 0 {
		return out
	}
	for _, s := range r.Shares[:min(maxPlaneShares, len(r.Shares))] {
		out.PlanesBy = append(out.PlanesBy, planesShare(s))
	}
	out.Warnings++
	out.Problems = append(out.Problems, mapProblem{Level: "warning", Problem: fmt.Sprintf("%d distinct planes, and cod2map stops near 131072 (MAX_MAP_PLANES): "+
		"boxes along the axes, on one grid, share theirs; a brush at any angle brings its own", r.Planes)})
	return out
}
