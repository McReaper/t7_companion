package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/gdt"
	"github.com/McReaper/t7_companion/internal/install"
	"github.com/McReaper/t7_companion/internal/level"
	"github.com/McReaper/t7_companion/internal/level/bounds"
	"github.com/McReaper/t7_companion/internal/level/navmesh"
)

const maxNavmeshLines = 20

// mapNavmeshOut is a map_navmesh answer.
type mapNavmeshOut struct {
	Map     string      `json:"map"`
	Covered float64     `json:"covered_percent"` // of the floor players walk
	NoMesh  []navBare   `json:"no_mesh"`         // the widest first
	CutOff  []navIsland `json:"cut_off"`         // the largest first
	Spawns  int         `json:"zombie_spawns"`
	Lost    []navSpawn  `json:"lost_spawns"`
	More    string      `json:"more,omitempty"`
	Notes   []string    `json:"notes,omitempty"`
}

type navBare struct {
	At     []float64   `json:"at"` // its point the farthest from the mesh and the walls
	Width  float64     `json:"width"`
	Box    [][]float64 `json:"box"`
	Seeded bool        `json:"seeded,omitempty"` // it has a seed, so a seed isn't what it lacks
}

type navIsland struct {
	Box    [][]float64 `json:"box"` // of the floor on it
	Spawns int         `json:"zombie_spawns,omitempty"`
	Gap    *float64    `json:"gap,omitempty"` // the narrowest between it and another piece
	GapAt  []float64   `json:"gap_at,omitempty"`
}

type navSpawn struct {
	ID   string    `json:"id"`           // in its file, as map_find with map takes it
	In   string    `json:"in,omitempty"` // the prefab that holds it, "" for the map itself
	At   []float64 `json:"at"`
	Kind string    `json:"kind"`
	Why  string    `json:"why"`
}

// mapNavmesh compares a map's compiled navmesh with its .map file.
func mapNavmesh(toolsPath, mapArg string) (*mapNavmeshOut, error) {
	root, err := install.Tools(toolsPath)
	if err != nil {
		return nil, err
	}
	path, err := mapFile(root, mapArg)
	if err != nil {
		return nil, err
	}
	file := install.Map(root, strings.TrimSuffix(baseName(path), filepath.Ext(path))).Compiled("_navmesh.hkt")
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s has no compiled navmesh (%s): run its compile first", baseName(path), file)
	}
	if err != nil {
		return nil, err
	}
	mesh, err := hkt.Read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	w, err := gdt.Shared(root)
	if err != nil {
		return nil, err
	}
	src := install.MapSource(root)
	r, err := navmesh.Check(src, path, mesh, playerMaterials(w))
	if errors.Is(err, bounds.ErrNoStart) {
		return nil, fmt.Errorf("%s: %w: the floor compared is the one players walk", baseName(path), err)
	}
	if err != nil {
		return nil, err
	}
	self := path
	if rel, err := filepath.Rel(src, path); err == nil {
		self = rel
	}
	out := mapNavmeshAnswer(r, baseName(path), filepath.ToSlash(self))
	if later := savedSince(file, src, r.Files); later != "" {
		out.Notes = append(out.Notes, later+" was saved after this navmesh was compiled: compile again to compare the two")
	}
	return out, nil
}

// savedSince is the first of the map's files saved after another one, "" when
// none was.
func savedSince(than, src string, files []string) string {
	old, err := os.Stat(than)
	if err != nil {
		return ""
	}
	i := slices.IndexFunc(files, func(f string) bool {
		s, err := os.Stat(filepath.Join(src, filepath.FromSlash(f)))
		return err == nil && s.ModTime().After(old.ModTime())
	})
	if i < 0 {
		return ""
	}
	return files[i]
}

// mapNavmeshAnswer is the answer of a report on the map named, self its file as
// the report names files.
func mapNavmeshAnswer(r *navmesh.Report, name, self string) *mapNavmeshOut {
	out := &mapNavmeshOut{Map: name, NoMesh: []navBare{}, CutOff: []navIsland{}, Spawns: r.Spawns, Lost: []navSpawn{}}
	if r.Floor > 0 {
		out.Covered = math.Round(1000*r.Covered/r.Floor) / 10
	}
	for _, b := range r.Bare[:min(len(r.Bare), maxNavmeshLines)] {
		out.NoMesh = append(out.NoMesh, navBare{At: vec(b.At), Width: b.Width, Box: [][]float64{vec(b.Box.Min), vec(b.Box.Max)}, Seeded: b.Seeded})
	}
	for _, i := range r.Islands[:min(len(r.Islands), maxNavmeshLines)] {
		n := navIsland{Box: [][]float64{vec(i.Box.Min), vec(i.Box.Max)}, Spawns: i.Spawns}
		if i.Near {
			gap := math.Round(i.Gap)
			n.Gap, n.GapAt = &gap, vec(i.At)
		}
		out.CutOff = append(out.CutOff, n)
	}
	for _, s := range r.Lost[:min(len(r.Lost), maxNavmeshLines)] {
		l := navSpawn{ID: level.NewIDs([]string{s.From.Entity.Guid()}).Short(s.From.Entity.Guid()), At: vec(s.From.Origin()), Kind: s.Kind, Why: whyLost(s)}
		if s.From.File != self {
			l.In = s.From.File
		}
		out.Lost = append(out.Lost, l)
	}
	if n := len(r.Bare) + len(r.Islands) + len(r.Lost) - len(out.NoMesh) - len(out.CutOff) - len(out.Lost); n > 0 {
		out.More = fmt.Sprintf("%d more", n)
	}
	for _, m := range r.Missing {
		out.Notes = append(out.Notes, fmt.Sprintf("the prefab %q isn't there: what it holds is left out", m.Model))
	}
	return out
}

// whyLost says why a spawn point's zombies don't get to the players.
func whyLost(s navmesh.Spawn) string {
	switch {
	case s.Cut:
		return "its piece of the mesh joins no floor players walk"
	case s.Off > 0:
		return fmt.Sprintf("off the mesh, %.0f units from it", s.Off)
	}
	return "no mesh anywhere near"
}
