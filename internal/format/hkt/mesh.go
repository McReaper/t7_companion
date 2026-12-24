package hkt

import (
	"errors"
	"fmt"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

// Mesh is a compiled navmesh, in the map's units.
type Mesh struct {
	Faces []Face
	Links []Link         // the traversals: a drop, a climb, a jump
	Seeds []mapfile.Vec3 // where the compiler kept a region from: spawns, actors and nodes, on the floor under them
}

// Face is a convex face.
type Face struct {
	Corners []mapfile.Vec3
	Beside  []int // the faces it shares an edge with
}

// Link joins two faces that don't touch.
type Link struct{ A, B int }

const metre = 1 / 0.0254 // in units

// Read reads a map's _navmesh.hkt.
func Read(b []byte) (*Mesh, error) {
	all, err := readAll(b)
	if err != nil {
		return nil, fmt.Errorf("navmesh: %w", err)
	}
	nav, ok := all["hkaiNavMesh"]
	if !ok {
		return nil, errors.New("navmesh: the file holds no mesh")
	}
	m := &Mesh{}
	if err := m.read(nav); err != nil {
		return nil, fmt.Errorf("navmesh: %w", err)
	}
	for _, p := range all["hkaiUserEdgePairArray"].structs("edgePairs") {
		if l := (Link{p.int("faceA"), p.int("faceB")}); m.has(l.A) && m.has(l.B) {
			m.Links = append(m.Links, l)
		}
	}
	pruning, _ := all["hkaiNavMeshGenerationSettings"]["regionPruningSettings"].(object)
	seeds, _ := pruning["regionSeedPoints"].([][]float32)
	for _, v := range seeds {
		m.Seeds = append(m.Seeds, units(v))
	}
	return m, nil
}

// read fills the faces from the mesh's edges and vertices.
func (m *Mesh) read(nav object) error {
	corners, _ := nav["vertices"].([][]float32)
	faces, edges := nav.structs("faces"), nav.structs("edges")
	m.Faces = make([]Face, len(faces))
	for i, f := range faces {
		from, n := f.int("startEdgeIndex"), f.int("numEdges")
		if from < 0 || n < 0 || from > len(edges)-n {
			return fmt.Errorf("face %d has no edges", i)
		}
		for _, e := range edges[from : from+n] {
			a := e.int("a")
			if a < 0 || a >= len(corners) {
				return fmt.Errorf("face %d has no corner %d", i, a)
			}
			m.Faces[i].Corners = append(m.Faces[i].Corners, units(corners[a]))
			if o := e.int("oppositeFace"); e["oppositeFace"] != nil && m.has(o) {
				m.Faces[i].Beside = append(m.Faces[i].Beside, o)
			}
		}
	}
	return nil
}

func (m *Mesh) has(face int) bool { return face >= 0 && face < len(m.Faces) }

// structs is a member that is a list of structs, nil when it isn't there.
func (o object) structs(name string) []object {
	s, _ := o[name].([]object)
	return s
}

// int is a member that is an integer, 0 when it isn't there: a file leaves out
// a member that is 0 everywhere.
func (o object) int(name string) int {
	v, _ := o[name].(int)
	return v
}

func units(v []float32) mapfile.Vec3 {
	var out mapfile.Vec3
	for i := range min(len(v), len(out)) {
		out[i] = float64(v[i]) * metre
	}
	return out
}
