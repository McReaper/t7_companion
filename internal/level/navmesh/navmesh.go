// Package navmesh says what a map's compiled navmesh holds: the pieces an AI
// can't go between, the faces, traversals and seeds near a point, and where the
// map's spawns stand on it. It backs map_navmesh (internal/cli/map_navmesh.go).
//
// It hands over what cod2map wrote (internal/format/hkt) and judges nothing: it
// reads no .map, so it can't say which floor should have been there. The spawns
// come from the compiled map (internal/format/d3dbsp), not the .map: cod2map has
// put the prefabs' where they stand, left out the ignored layers', and it is the
// mesh's own compile.
package navmesh

import (
	"cmp"
	"math"
	"slices"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

// Mesh is a compiled mesh, its faces sorted into pieces.
type Mesh struct {
	*hkt.Mesh
	Pieces []Piece // the one with the most faces first
	part   []int   // the piece each face is in, from 0
}

// Piece is a group of faces an AI can go between, along their shared edges and
// the traversals: one way is a way still.
type Piece struct {
	Faces int
	Box   geom.Box
}

// New sorts a mesh's faces into pieces.
func New(m *hkt.Mesh) *Mesh {
	out := &Mesh{Mesh: m, part: join(m)}
	for i, f := range m.Faces {
		if out.part[i] == len(out.Pieces) {
			out.Pieces = append(out.Pieces, Piece{})
		}
		p := &out.Pieces[out.part[i]]
		p.Faces++
		for _, c := range f.Corners {
			p.Box.Add(c)
		}
	}
	order := make([]int, len(out.Pieces))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(out.Pieces[b].Faces, out.Pieces[a].Faces) })
	rank, sorted := make([]int, len(order)), make([]Piece, len(order))
	for to, from := range order {
		rank[from], sorted[to] = to, out.Pieces[from]
	}
	for i, p := range out.part {
		out.part[i] = rank[p]
	}
	out.Pieces = sorted
	return out
}

// Near is a face near a point.
type Near struct {
	Piece   int     // its index in Pieces
	Off     float64 // how far it is seen from above, 0 when the point is over or under it
	Up      float64 // how far above the point it is there, negative below
	Corners []mapfile.Vec3
}

func (n Near) distance() float64 { return math.Hypot(n.Off, n.Up) }

// Around are the faces within a distance of a point, the nearest first.
func (m *Mesh) Around(p mapfile.Vec3, radius float64) []Near {
	var out []Near
	for i, f := range m.Faces {
		off, z := reach(f.Corners, p)
		if n := (Near{m.part[i], off, z - p[2], f.Corners}); n.distance() <= radius {
			out = append(out, n)
		}
	}
	slices.SortStableFunc(out, func(a, b Near) int { return cmp.Compare(a.distance(), b.distance()) })
	return out
}

// Crossing is a traversal: what joins two faces that don't touch.
type Crossing struct {
	A, B geom.Box // the faces'
}

// Crossings are the traversals with a face within a distance of a point.
func (m *Mesh) Crossings(p mapfile.Vec3, radius float64) []Crossing {
	near := func(face int) bool {
		off, z := reach(m.Faces[face].Corners, p)
		return math.Hypot(off, z-p[2]) <= radius
	}
	var out []Crossing
	for _, l := range m.Links {
		if near(l.A) || near(l.B) {
			out = append(out, Crossing{m.boxOf(l.A), m.boxOf(l.B)})
		}
	}
	return out
}

func (m *Mesh) boxOf(face int) geom.Box {
	var b geom.Box
	for _, c := range m.Faces[face].Corners {
		b.Add(c)
	}
	return b
}

// SeedsNear are the seeds within a distance of a point.
func (m *Mesh) SeedsNear(p mapfile.Vec3, radius float64) []mapfile.Vec3 {
	var out []mapfile.Vec3
	for _, s := range m.Seeds {
		if d := geom.Sub(s, p); math.Sqrt(geom.Dot(d, d)) <= radius {
			out = append(out, s)
		}
	}
	return out
}

// join numbers the piece each face is in: the faces beside one another, and
// those a traversal joins. A traversal one way is a way still.
func join(m *hkt.Mesh) []int {
	beside := make([][]int, len(m.Faces))
	for i, f := range m.Faces {
		beside[i] = slices.Clone(f.Beside)
	}
	for _, l := range m.Links {
		beside[l.A], beside[l.B] = append(beside[l.A], l.B), append(beside[l.B], l.A)
	}
	part := slices.Repeat([]int{-1}, len(m.Faces))
	pieces := 0
	for i := range m.Faces {
		if part[i] >= 0 {
			continue
		}
		part[i] = pieces
		for group := []int{i}; len(group) > 0; group = group[1:] {
			for _, o := range beside[group[0]] {
				if part[o] < 0 {
					part[o] = pieces
					group = append(group, o)
				}
			}
		}
		pieces++
	}
	return part
}

// reach is how far a point is from a face, seen from above, and the face's
// height at the nearest point of it.
func reach(corners []mapfile.Vec3, p mapfile.Vec3) (d, z float64) {
	d = math.Inf(1)
	in, around := true, 0.0
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		ab, ap := geom.Sub(b, a), geom.Sub(p, a)
		side := ab[0]*ap[1] - ab[1]*ap[0]
		if side != 0 {
			in = in && (around == 0 || side > 0 == (around > 0))
			around = side
		}
		t := 0.0
		if l := ab[0]*ab[0] + ab[1]*ab[1]; l > 0 {
			t = min(max((ab[0]*ap[0]+ab[1]*ap[1])/l, 0), 1)
		}
		if e := math.Hypot(ap[0]-t*ab[0], ap[1]-t*ab[1]); e < d {
			d, z = e, a[2]+t*ab[2]
		}
	}
	if !in || around == 0 {
		return d, z
	}
	return 0, plane(corners, p, z)
}

// plane is the height of a face's plane at a point it is under, or z when the
// face is too thin to have one.
func plane(corners []mapfile.Vec3, p mapfile.Vec3, z float64) float64 {
	var n mapfile.Vec3
	for i := 2; i < len(corners); i++ {
		c := geom.Cross(geom.Sub(corners[i-1], corners[0]), geom.Sub(corners[i], corners[0]))
		for k := range n {
			n[k] += c[k]
		}
	}
	if math.Abs(n[2]) < 1e-6 {
		return z
	}
	return corners[0][2] - (n[0]*(p[0]-corners[0][0])+n[1]*(p[1]-corners[0][1]))/n[2]
}
