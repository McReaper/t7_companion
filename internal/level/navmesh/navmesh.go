// Package navmesh finds what a map's compiled navmesh leaves out: floor players
// walk to where no AI goes, spawn points off the mesh, and pieces of it nothing
// joins. The compile and the link say none of it.
//
// It reads the mesh cod2map wrote (internal/format/hkt) and predicts nothing: it
// compares it with the .map the mesh was made from, whose floor internal/level/bounds
// walks. What it finds is a place to look at, not an error: a floor may be left
// out on purpose.
package navmesh

import (
	"iter"
	"math"
	"slices"

	"github.com/McReaper/t7_companion/internal/format/hkt"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

const (
	// Every is the distance between two points of the floor compared, in units.
	Every = 8
	// near is how far from a point the mesh may be and still hold it: it stops a
	// few units short of a wall's foot.
	near = 12.0
	// tall is how far above or below a point the mesh may be: a stair's step.
	tall = 20.0
	// far is how far a gap is looked over, and a spawn's nearest mesh.
	far = 128.0
	bin = 64.0 // the side of a square of the index
)

// Mesh is a compiled mesh, ready to be asked what stands on it.
type Mesh struct {
	faces []hkt.Face
	part  []int            // the piece each face is in
	bins  map[[2]int][]int // the faces whose box meets each square
}

// New sorts a mesh's faces into the pieces an AI can't go between.
func New(m *hkt.Mesh) *Mesh {
	out := &Mesh{faces: m.Faces, part: join(m), bins: map[[2]int][]int{}}
	for i, f := range m.Faces {
		var box geom.Box
		for _, c := range f.Corners {
			box.Add(c)
		}
		if !box.Ok {
			continue
		}
		for s := range squares(box) {
			out.bins[s] = append(out.bins[s], i)
		}
	}
	return out
}

// squares are those of the index a box meets.
func squares(box geom.Box) iter.Seq[[2]int] {
	at := func(v float64) int { return int(math.Floor(v / bin)) }
	return func(yield func([2]int) bool) {
		for x := at(box.Min[0]); x <= at(box.Max[0]); x++ {
			for y := at(box.Min[1]); y <= at(box.Max[1]); y++ {
				if !yield([2]int{x, y}) {
					return
				}
			}
		}
	}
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

// under is the piece of mesh a point stands on, -1 when it stands on none.
func (m *Mesh) under(p mapfile.Vec3) int {
	part, _ := m.nearest(p, near, tall, func(int) bool { return true })
	return part
}

// nearest is the piece nearest a point, of those that pass, less than so many
// units away and at most so many up or down, and how far it is: -1 when there
// is none.
func (m *Mesh) nearest(p mapfile.Vec3, within, up float64, pass func(part int) bool) (part int, d float64) {
	part, d = -1, within
	around := geom.Box{Min: p, Max: p, Ok: true}
	for s := range squares(around.Grown(2 * within)) {
		for _, i := range m.bins[s] {
			if !pass(m.part[i]) {
				continue
			}
			if e, z := reach(m.faces[i].Corners, p); e < d && math.Abs(z-p[2]) <= up {
				part, d = m.part[i], e
			}
		}
	}
	return part, d
}

// gap is the narrowest way between a piece and one of the others given, and
// where it is, on either side: ok is false when none is within far units.
func (m *Mesh) gap(part int, others map[int]bool) (width float64, at mapfile.Vec3, ok bool) {
	width = far
	for i, f := range m.faces {
		pass := func(o int) bool { return o == part } // from another's corner
		if m.part[i] == part {
			pass = func(o int) bool { return o != part && others[o] }
		} else if !others[m.part[i]] {
			continue
		}
		for _, c := range f.Corners {
			if o, d := m.nearest(c, width, 2*tall, pass); o >= 0 {
				width, at = d, c
			}
		}
	}
	return width, at, width < far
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
