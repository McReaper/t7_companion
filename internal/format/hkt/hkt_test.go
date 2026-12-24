package hkt

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/hkt/hkttest"
	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

func rounded(v mapfile.Vec3) mapfile.Vec3 {
	for i := range v {
		v[i] = math.Round(v[i]*100) / 100
	}
	return v
}

func TestRead(t *testing.T) {
	b := hkttest.Mesh([][2]mapfile.Vec3{{{0, 0, 8}, {64, 32, 8}}, {{-300, 0, 0}, {-100, 10, 4}}}, [][2]int{{1, 0}, {0, 7}}, mapfile.Vec3{10, 20, 8})
	m, err := Read(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Faces) != 2 || !reflect.DeepEqual(m.Links, []Link{{1, 0}}) || len(m.Seeds) != 1 || rounded(m.Seeds[0]) != (mapfile.Vec3{10, 20, 8}) {
		t.Fatalf("read %+v", m)
	}
	var corners []mapfile.Vec3
	for _, c := range m.Faces[1].Corners {
		corners = append(corners, rounded(c))
	}
	if want := []mapfile.Vec3{{-300, 0, 0}, {-100, 0, 0}, {-100, 10, 4}, {-300, 10, 4}}; !reflect.DeepEqual(corners, want) || m.Faces[1].Beside != nil {
		t.Errorf("a face is %v beside %v, want %v", corners, m.Faces[1].Beside, want)
	}
}

// every writes an object with a member of each type, of a class that has a
// parent.
func every() *hkttest.W {
	w := hkttest.New()
	w.Class("Parent", hkttest.Member{Name: "first", Type: kindInt})
	w.Class("Inner", hkttest.Member{Name: "byte", Type: kindByte}, hkttest.Member{Name: "real", Type: kindReal}, hkttest.Member{Name: "vec", Type: kindVec4},
		hkttest.Member{Name: "ints", Type: list | kindInt}, hkttest.Member{Name: "deep", Type: kindStruct, Class: "Parent"}, hkttest.Member{Name: "none", Type: kindInt})
	w.Int(tagClass)
	w.Str("All")
	w.Int(3, 1, 12) // its version, its parent, its members
	for _, m := range []struct {
		name  string
		typ   int
		class string
	}{{"byte", kindByte, ""}, {"int", kindInt, ""}, {"real", kindReal, ""}, {"vec", kindVec4, ""}, {"turn", kindVec4 + 1, ""}, {"other", kindObject, "Parent"},
		{"one", kindStruct, "Inner"}, {"name", kindString, ""}, {"bytes", list | kindByte, ""}, {"reals", tuple | kindReal, ""}, {"many", list | kindStruct, "Inner"}, {"names", list | kindString, ""}} {
		w.Str(m.name)
		w.Int(m.typ)
		if m.typ&tuple != 0 {
			w.Int(2)
		}
		if m.class != "" {
			w.Str(m.class)
		}
	}
	w.Int(tagObjectID, 3)
	w.Write([]byte{0xff, 0x1f}) // all 13, the parent's first
	w.Int(-70000)
	w.WriteByte(9)
	w.Int(63)
	w.Real(1.5, 1, 2, 3, 4)
	w.Real(1, 2, 3, 4, 5, 6, 7, 8)
	w.Int(5)
	w.Write([]byte{0b1010}) // Inner's real and ints
	w.Real(0.5)
	w.Int(2, 4, 6, 7)
	w.Str("hello")
	w.Int(3)
	w.Write([]byte{1, 2, 3})
	w.Real(8, 9)
	w.Int(2)
	w.Write([]byte{0b11111}) // all of Inner's but its last
	w.Write([]byte{4, 5})
	w.Real(0.25, 0.75)
	w.Int(3)
	w.Real(1, 2, 3, 4, 5, 6)
	w.Int(1, 4, 11, 0, 4)
	w.Write([]byte{1})
	w.Int(4, 21, 22)
	w.Int(2, -2, 0) // a string met before, and none
	return w
}

func TestEveryTypeIsRead(t *testing.T) {
	w := every()
	w.Int(tagEnd)
	all, err := readAll(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	want := object{"first": -70000, "byte": byte(9), "int": 63, "real": []float32{1.5}, "vec": []float32{1, 2, 3, 4}, "turn": []float32{1, 2, 3, 4, 5, 6, 7, 8}, "other": 5,
		"one": object{"real": []float32{0.5}, "ints": []any{6, 7}}, "name": "hello", "bytes": []byte{1, 2, 3}, "reals": []float32{8, 9},
		"many": []object{
			{"byte": byte(4), "real": float32(0.25), "vec": []float32{1, 2, 3}, "ints": []any{11}, "deep": object{"first": 21}},
			{"byte": byte(5), "real": float32(0.75), "vec": []float32{4, 5, 6}, "ints": []any{}, "deep": object{"first": 22}}},
		"names": []any{"hk_2014.2.0-r1", ""}}
	if got := all["All"]; !reflect.DeepEqual(got, want) {
		for k := range want {
			if !reflect.DeepEqual(got[k], want[k]) {
				t.Errorf("%s: %#v, want %#v", k, got[k], want[k])
			}
		}
	}
}

func TestStringsAreNumbered(t *testing.T) {
	w := &hkttest.W{}
	w.Int(0) // none: it takes no number
	w.Str("a")
	w.Int(-2, -1, -3)
	f := tagFile{b: w.Bytes(), strings: []string{"", ""}}
	for i, want := range []string{"", "a", "a", ""} {
		if got := f.string(); got != want || f.err != nil {
			t.Errorf("string %d: %q, %v, want %q", i, got, f.err, want)
		}
	}
	if f.string(); f.err == nil || !strings.Contains(f.err.Error(), "no string 3") {
		t.Errorf("one past the last: %v", f.err)
	}
}

func TestVectorsAreAsWideAsTheirType(t *testing.T) {
	w := &hkttest.W{}
	w.Int(0)
	w.Real(make([]float64, 2*8+16)...)
	f := tagFile{b: w.Bytes()}
	for i, c := range []struct{ kind, n, width int }{{kindVec4, 2, 0}, {kindVec4 + 1, 2, 8}, {kindVec16, 1, 16}} {
		got := f.vectors(c.kind, c.n)
		if len(got) != c.n || len(got[0]) != c.width || f.err != nil {
			t.Errorf("%d: %v, %v, want %d of %d", i, got, f.err, c.n, c.width)
		}
	}
	if f.at != len(f.b) {
		t.Errorf("read up to %d of %d", f.at, len(f.b))
	}
}

func TestAFileHoldsNoMoreValuesThanItsBytesCan(t *testing.T) {
	f := tagFile{left: 3}
	if n := f.room(3); n != 3 || f.err != nil {
		t.Errorf("as many as it can: %d, %v", n, f.err)
	}
	if n := f.room(1); n != 0 || f.err == nil {
		t.Errorf("one more: %d, %v", n, f.err)
	}
}

func TestBrokenFilesSayWhere(t *testing.T) {
	file := func(write func(w *hkttest.W)) []byte {
		w := hkttest.New()
		write(w)
		return w.Bytes()
	}
	object := func(typ int, write func(w *hkttest.W)) []byte {
		return file(func(w *hkttest.W) {
			w.Class("A", hkttest.Member{Name: "m", Type: typ, Class: map[bool]string{true: "A"}[typ&kindMask == kindStruct]})
			w.Int(tagObject, 1)
			w.WriteByte(1)
			write(w)
		})
	}
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"not the format":        {[]byte("iwmap 4"), "not a Havok binary tag file"},
		"cut":                   {hkttest.New().Bytes()[:12], "the file ends too soon"},
		"no end":                {hkttest.New().Bytes(), "the file ends too soon"},
		"a tag nobody knows":    {file(func(w *hkttest.W) { w.Int(9) }), "no tag 9"},
		"a long number":         {file(func(w *hkttest.W) { w.Write([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}) }), "a number too long"},
		"an object of no class": {file(func(w *hkttest.W) { w.Int(tagObject, 1) }), "no class 1"},
		"a parent of no class":  {file(func(w *hkttest.W) { w.Int(tagClass); w.Str("A"); w.Int(0, 2, 0) }), "no class 2"},
		"a string of no index":  {file(func(w *hkttest.W) { w.Int(tagClass, -9) }), "no string 9"},
		"a type nobody knows":   {object(11, func(*hkttest.W) {}), "no type 11"},
		"a list of nothing":     {object(list, func(w *hkttest.W) { w.Int(1) }), "no type 0"},
		"a list too long":       {object(list|kindByte, func(w *hkttest.W) { w.Int(1 << 20) }), "1048576 values in so few bytes"},
		"a vector too wide":     {object(list|kindVec4, func(w *hkttest.W) { w.Int(1, 5) }), "a vector of 5"},
		"a struct in itself":    {object(kindStruct, func(w *hkttest.W) { w.Write([]byte(strings.Repeat("\x01", 40))) }), "structs too deep"},
		"structs in themselves": {object(list|kindStruct, func(w *hkttest.W) { w.Write([]byte(strings.Repeat("\x02\x01", 40))) }), "structs too deep"},
		"a struct in itself, in a list": {file(func(w *hkttest.W) {
			w.Class("A", hkttest.Member{Name: "m", Type: hkttest.Structs, Class: "B"})
			w.Class("B", hkttest.Member{Name: "n", Type: kindStruct, Class: "B"})
			w.Int(tagObject, 1)
			w.WriteByte(1)
			w.Int(1)
			w.Write([]byte(strings.Repeat("\x01", 40)))
		}), "structs too deep"},
		"structs of no class": {file(func(w *hkttest.W) {
			w.Class("A", hkttest.Member{Name: "m", Type: kindStruct, Class: "B"})
			w.Int(tagObject, 1)
			w.WriteByte(1)
		}), `no class "B"`},
	} {
		if _, err := Read(c.b); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

// broken is a mesh of one face, whose first edge and edge count, and the corner
// of its edge, are given.
func broken(from, n, corner int) []byte {
	w := hkttest.New()
	w.Class("hkaiNavMesh", hkttest.Member{Name: "faces", Type: hkttest.Structs, Class: "Face"}, hkttest.Member{Name: "edges", Type: hkttest.Structs, Class: "Edge"}, hkttest.Member{Name: "vertices", Type: hkttest.Vectors})
	w.Class("Face", hkttest.Member{Name: "startEdgeIndex", Type: hkttest.Int}, hkttest.Member{Name: "numEdges", Type: hkttest.Int})
	w.Class("Edge", hkttest.Member{Name: "a", Type: hkttest.Int})
	w.Int(tagObject, 1)
	w.WriteByte(7)
	w.Int(1)
	w.WriteByte(3)
	w.Int(4, from, 4, n)
	w.Int(1)
	w.WriteByte(1)
	w.Int(4, corner)
	w.Int(1, 3)
	w.Real(0, 0, 0)
	w.Int(tagEnd)
	return w.Bytes()
}

func TestAMeshThatDoesNotHoldTogether(t *testing.T) {
	if m, err := Read(broken(0, 1, 0)); err != nil || len(m.Faces) != 1 || len(m.Faces[0].Beside) != 0 {
		t.Errorf("a face with no neighbour written: %+v, %v", m, err)
	}
	if m, err := Read(broken(1, 0, 0)); err != nil || len(m.Faces) != 1 || m.Faces[0].Corners != nil {
		t.Errorf("a face of no edge, after the last: %+v, %v", m, err)
	}
	for o := range 3 {
		m := Mesh{}
		err := m.read(object{"faces": []object{{"startEdgeIndex": 0, "numEdges": 1}, {}}, "edges": []object{{"a": 0, "oppositeFace": o}}, "vertices": [][]float32{{0, 0, 0}}})
		if err != nil || len(m.Faces[0].Beside) != min(1, 2-o) {
			t.Errorf("a neighbour numbered %d of 2: %v, %v", o, m.Faces[0].Beside, err)
		}
	}
	for want, b := range map[string][]byte{"the file holds no mesh": every2(), "face 0 has no edges": broken(1, 1, 0), "face 0 has no corner 1": broken(0, 1, 1), "face 0 has no corner -1": broken(0, 1, -1)} {
		if _, err := Read(b); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want %q", err, want)
		}
	}
	for _, b := range [][]byte{broken(-1, 1, 0), broken(0, -1, 0)} {
		if _, err := Read(b); err == nil || !strings.Contains(err.Error(), "has no edges") {
			t.Errorf("err = %v", err)
		}
	}
}

func every2() []byte {
	w := every()
	w.Int(tagEnd)
	return w.Bytes()
}

func FuzzRead(f *testing.F) {
	f.Add(hkttest.Mesh([][2]mapfile.Vec3{{{0, 0, 0}, {64, 64, 0}}}, [][2]int{{0, 0}}, mapfile.Vec3{1, 2, 0}))
	f.Add(every2())
	f.Add(broken(0, 1, 0))
	f.Fuzz(func(_ *testing.T, b []byte) {
		_, _ = Read(b) // must not panic on any input, nor ask for the machine's memory
	})
}
