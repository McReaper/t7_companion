// Package hkttest writes Havok binary tag files for the tests of what reads a
// compiled navmesh: a real one needs a compile of a map.
package hkttest

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

// W writes a tag file, a value at a time.
type W struct{ bytes.Buffer }

// New starts one.
func New() *W {
	w := &W{}
	w.Write([]byte{0x1e, 0x0d, 0xb0, 0xca, 0xce, 0xfa, 0x11, 0xd0})
	w.Int(1, 4)
	w.Str("hk_2014.2.0-r1")
	w.Write([]byte{0, 0, 0, 0})
	return w
}

// Int writes integers.
func (w *W) Int(all ...int) {
	for _, n := range all {
		sign := byte(0)
		if n < 0 {
			n, sign = -n, 1
		}
		b := byte(n&0x3f)<<1 | sign
		for n >>= 6; n > 0; n >>= 7 {
			w.WriteByte(b | 0x80)
			b = byte(n & 0x7f)
		}
		w.WriteByte(b)
	}
}

// Str writes a string, always as a new one.
func (w *W) Str(s string) {
	w.Int(len(s))
	w.WriteString(s)
}

// Real writes reals.
func (w *W) Real(all ...float64) {
	for _, v := range all {
		_ = binary.Write(w, binary.LittleEndian, math.Float32bits(float32(v)))
	}
}

// Member is a class's: its type as the format numbers them, and the class of its
// structs.
type Member struct {
	Name  string
	Type  int
	Class string
}

// Class writes a class with no parent.
func (w *W) Class(name string, members ...Member) {
	w.Int(2)
	w.Str(name)
	w.Int(0, 0, len(members))
	for _, m := range members {
		w.Str(m.Name)
		w.Int(m.Type)
		if m.Class != "" {
			w.Str(m.Class)
		}
	}
}

// The types of the members a navmesh has.
const (
	Int     = 2
	Struct  = 9
	Vectors = 0x14
	Structs = 0x19
)

// Mesh writes a navmesh file: its rooms, flat rectangles from corner to corner,
// each a face of its own; the traversals between two of them; its seeds.
func Mesh(rooms [][2]mapfile.Vec3, links [][2]int, seeds ...mapfile.Vec3) []byte {
	return append(append(settings(seeds), pairs(links)...), mesh(rooms)...)
}

func settings(seeds []mapfile.Vec3) []byte {
	w := New()
	w.Class("hkaiNavMeshGenerationSettings", Member{"regionPruningSettings", Struct, "Pruning"})
	w.Class("Pruning", Member{"regionSeedPoints", Vectors, ""})
	w.Int(3, 1)
	w.Write([]byte{1, 1})
	w.Int(len(seeds))
	w.vectors(seeds)
	w.Int(7)
	return w.Bytes()
}

func pairs(links [][2]int) []byte {
	w := New()
	w.Class("hkaiUserEdgePairArray", Member{"edgePairs", Structs, "Pair"})
	w.Class("Pair", Member{"faceA", Int, ""}, Member{"faceB", Int, ""})
	w.Int(3, 1)
	w.Write([]byte{1})
	w.Int(len(links))
	w.Write([]byte{3})
	for side := range 2 {
		w.Int(4)
		for _, l := range links {
			w.Int(l[side])
		}
	}
	w.Int(7)
	return w.Bytes()
}

func mesh(rooms [][2]mapfile.Vec3) []byte {
	w := New()
	w.Class("hkaiNavMesh", Member{"faces", Structs, "Face"}, Member{"edges", Structs, "Edge"}, Member{"vertices", Vectors, ""})
	w.Class("Face", Member{"startEdgeIndex", Int, ""}, Member{"numEdges", Int, ""})
	w.Class("Edge", Member{"a", Int, ""}, Member{"oppositeFace", Int, ""})
	w.Int(3, 1)
	w.Write([]byte{7})
	w.Int(len(rooms))
	w.Write([]byte{3})
	w.Int(4)
	for i := range rooms {
		w.Int(4 * i)
	}
	w.Int(4)
	for range rooms {
		w.Int(4)
	}
	w.Int(4 * len(rooms))
	w.Write([]byte{3})
	w.Int(4)
	for i := range 4 * len(rooms) {
		w.Int(i)
	}
	w.Int(4)
	for range 4 * len(rooms) {
		w.Int(-1)
	}
	var corners []mapfile.Vec3
	for _, r := range rooms {
		a, b := r[0], r[1]
		corners = append(corners, a, mapfile.Vec3{b[0], a[1], a[2]}, b, mapfile.Vec3{a[0], b[1], b[2]})
	}
	w.Int(len(corners))
	w.vectors(corners)
	w.Int(7)
	return w.Bytes()
}

// vectors writes them in metres.
func (w *W) vectors(all []mapfile.Vec3) {
	w.Int(4)
	for _, v := range all {
		w.Real(v[0]*0.0254, v[1]*0.0254, v[2]*0.0254, 0)
	}
}
