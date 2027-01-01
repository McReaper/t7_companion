package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/install"
	"github.com/McReaper/t7_companion/internal/level/geom"
	"github.com/McReaper/t7_companion/internal/level/navmesh"
)

const maxNavmeshLines = 20

// mapNavmeshOut is a map_navmesh answer.
type mapNavmeshOut struct {
	Map        string     `json:"map"`
	Compiled   string     `json:"compiled"`  // when the mesh was written
	Saved      string     `json:"map_saved"` // when the .map was, its prefabs aside
	Faces      int        `json:"faces"`
	Traversals int        `json:"traversals"`
	Seeds      int        `json:"seeds"`
	Pieces     []navPiece `json:"pieces,omitempty"` // the one with the most faces first
	Near       *navNear   `json:"near,omitempty"`   // with a point, in place of the pieces
	More       string     `json:"more,omitempty"`
}

type navPiece struct {
	Piece int         `json:"piece"`
	Faces int         `json:"faces"`
	Box   [][]float64 `json:"box"`
}

type navNear struct {
	Faces      []navFace       `json:"faces"`                // the nearest first
	Traversals [][][][]float64 `json:"traversals,omitempty"` // the boxes of the two faces each joins
	Seeds      [][]float64     `json:"seeds,omitempty"`
}

type navFace struct {
	Piece   int         `json:"piece"`
	Off     float64     `json:"off"` // seen from above, 0 over or under it
	Up      float64     `json:"up"`  // its height there less the point's
	Corners [][]float64 `json:"corners"`
}

// mapNavmesh reads a map's compiled navmesh: its pieces, or what is within
// radius (0 for 256) of a point, near, when one is given.
func mapNavmesh(toolsPath, mapArg, near string, radius float64) (*mapNavmeshOut, error) {
	root, err := install.Tools(toolsPath)
	if err != nil {
		return nil, err
	}
	path, err := mapFile(root, mapArg)
	if err != nil {
		return nil, err
	}
	var at mapfile.Vec3
	if near != "" {
		var ok bool
		if at, ok = geom.ParseVec3(strings.ReplaceAll(near, ",", " ")); !ok {
			return nil, fmt.Errorf("near %q: give a point as x y z", near)
		}
	}
	file := install.Map(root, strings.TrimSuffix(baseName(path), filepath.Ext(path))).Compiled("_navmesh.hkt")
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s has no compiled navmesh (%s): run its compile first", baseName(path), file)
	}
	if err != nil {
		return nil, err
	}
	read, err := hkt.Read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	m := navmesh.New(read)
	out := &mapNavmeshOut{Map: baseName(path), Compiled: savedAt(file), Saved: savedAt(path), Faces: len(m.Faces), Traversals: len(m.Links), Seeds: len(m.Seeds)}
	if near == "" {
		out.pieces(m)
		return out, nil
	}
	if radius <= 0 {
		radius = defaultRadius
	}
	out.near(m, at, radius)
	return out, nil
}

// savedAt is when a file was last written, "" when it can't be told.
func savedAt(path string) string {
	s, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return s.ModTime().Format(time.DateTime)
}

func (o *mapNavmeshOut) pieces(m *navmesh.Mesh) {
	for i, p := range m.Pieces[:min(len(m.Pieces), maxNavmeshLines)] {
		o.Pieces = append(o.Pieces, navPiece{Piece: i + 1, Faces: p.Faces, Box: corners(p.Box)})
	}
	if n := len(m.Pieces) - len(o.Pieces); n > 0 {
		o.More = fmt.Sprintf("%d more pieces, none with more faces", n)
	}
}

func (o *mapNavmeshOut) near(m *navmesh.Mesh, at mapfile.Vec3, radius float64) {
	o.Near = &navNear{Faces: []navFace{}}
	faces, crossings, seeds := m.Around(at, radius), m.Crossings(at, radius), m.SeedsNear(at, radius)
	for _, f := range faces[:min(len(faces), maxNavmeshLines)] {
		n := navFace{Piece: f.Piece + 1, Off: tenth(f.Off), Up: tenth(f.Up)}
		for _, c := range f.Corners {
			n.Corners = append(n.Corners, point(c))
		}
		o.Near.Faces = append(o.Near.Faces, n)
	}
	for _, c := range crossings[:min(len(crossings), maxNavmeshLines)] {
		o.Near.Traversals = append(o.Near.Traversals, [][][]float64{corners(c.A), corners(c.B)})
	}
	for _, s := range seeds[:min(len(seeds), maxNavmeshLines)] {
		o.Near.Seeds = append(o.Near.Seeds, point(s))
	}
	if n := len(faces) + len(crossings) + len(seeds) - len(o.Near.Faces) - len(o.Near.Traversals) - len(o.Near.Seeds); n > 0 {
		o.More = fmt.Sprintf("%d more: give a smaller radius", n)
	}
}

// corners are a box's least and greatest ones.
func corners(b geom.Box) [][]float64 { return [][]float64{point(b.Min), point(b.Max)} }

// point is a point of the mesh, whose metres leave no more than a tenth of a
// unit worth reading.
func point(v mapfile.Vec3) []float64 { return []float64{tenth(v[0]), tenth(v[1]), tenth(v[2])} }

func tenth(x float64) float64 { return math.Round(x*10)/10 + 0 }
