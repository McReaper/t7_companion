// Package hkt reads the navmesh cod2map compiles, share/raw/maps/<mode>/<map>_navmesh.hkt:
// its faces, the traversals that join some of them, and the seeds it kept
// regions by.
//
// The file is several Havok binary tag files end to end (hk_2014.2.0-r1): the
// generator's settings, the traversals, a graph over the faces, the mesh. Each is
// a magic, then tags: the version, the classes with their members' names and
// types, and the objects, whose members come in their class's order with a bit
// for each that is there. So nothing of a class is written down here but the
// names of the members read. Integers are 7 bits to a byte, the sign in the
// first bit; lengths are in metres.
package hkt

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

var magic = []byte{0x1e, 0x0d, 0xb0, 0xca, 0xce, 0xfa, 0x11, 0xd0}

// A file's tags.
const (
	tagVersion  = 1
	tagClass    = 2
	tagObject   = 3
	tagObjectID = 4 // an object others can point to
	tagEnd      = 7
)

// A member's type: the kind of its values, and whether it is a list of them.
const (
	kindByte   = 1
	kindInt    = 2
	kindReal   = 3
	kindVec4   = 4 // to kindVec16: 4 reals more each
	kindVec16  = 7
	kindObject = 8 // the index of another object
	kindStruct = 9
	kindString = 10
	kindMask   = 0xf
	list       = 0x10
	tuple      = 0x20 // a list whose length the class gives
)

// maxDepth is how deep structs may nest: the real files go 3 deep.
const maxDepth = 16

type member struct {
	name  string
	typ   int
	count int    // a tuple's
	class string // a struct's
}

type class struct {
	name    string
	members []member // its parent's first
}

// object is an object's or a struct's members by name: a byte, an int, a
// []float32 for reals, a string, an object, or a list of them.
type object map[string]any

// tagFile reads one of the files. The first error stops it.
type tagFile struct {
	b       []byte
	at      int
	left    int // how many more values it may hold: a broken length can't ask for the machine's memory
	err     error
	strings []string
	classes []class // from 1
}

func (f *tagFile) fail(format string, a ...any) {
	if f.err == nil {
		f.err = fmt.Errorf("at byte %d: "+format, append([]any{f.at}, a...)...)
	}
}

// take is the next n bytes, zeros past the end.
func (f *tagFile) take(n int) []byte {
	if f.err != nil || n < 0 || n > len(f.b)-f.at {
		f.fail("the file ends too soon")
		return make([]byte, min(max(n, 0), 16*4))
	}
	f.at += n
	return f.b[f.at-n : f.at]
}

func (f *tagFile) int() int {
	c := f.take(1)[0]
	v, negative := uint64(c&0x7e)>>1, c&1 != 0
	for shift := 6; c&0x80 != 0 && f.err == nil; shift += 7 {
		if shift > 40 {
			f.fail("a number too long")
		}
		c = f.take(1)[0]
		v |= uint64(c&0x7f) << shift
	}
	if negative {
		return -int(v)
	}
	return int(v)
}

// size is how many values follow.
func (f *tagFile) size() int { return f.room(f.int()) }

// room is n when the file may still hold as many values, else 0.
func (f *tagFile) room(n int) int {
	if n < 0 || n > f.left {
		f.fail("%d values in so few bytes", n)
		return 0
	}
	f.left -= n
	return n
}

// string is a new string after its length, or an earlier one by its index.
func (f *tagFile) string() string {
	n := f.int()
	if n > 0 {
		s := string(f.take(n))
		f.strings = append(f.strings, s)
		return s
	}
	if -n >= len(f.strings) {
		f.fail("no string %d", -n)
		return ""
	}
	return f.strings[-n]
}

func (f *tagFile) reals(n int) []float32 {
	b := f.take(4 * n)
	if f.err != nil {
		return nil
	}
	out := make([]float32, n)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

func (f *tagFile) class() {
	c := class{name: f.string()}
	f.int() // its version
	parent := f.int()
	if parent < 0 || parent > len(f.classes) {
		f.fail("no class %d", parent)
		return
	}
	if parent > 0 {
		inherited := f.classes[parent-1].members
		c.members = append(c.members, inherited[:f.room(len(inherited))]...)
	}
	for range f.size() {
		m := member{name: f.string(), typ: f.int()}
		if m.typ&tuple != 0 {
			m.count = f.size()
		}
		if k := m.typ & kindMask; k == kindObject || k == kindStruct {
			m.class = f.string()
		}
		c.members = append(c.members, m)
	}
	f.classes = append(f.classes, c)
}

// members are those of a class.
func (f *tagFile) members(name string) []member {
	for _, c := range f.classes {
		if c.name == name {
			return c.members
		}
	}
	f.fail("no class %q", name)
	return nil
}

// present are the members that follow: a bit each.
func (f *tagFile) present(all []member) []member {
	bits := f.take((len(all) + 7) / 8)
	var out []member
	for i, m := range all {
		if f.err == nil && bits[i/8]>>(i%8)&1 != 0 {
			out = append(out, m)
		}
	}
	return out
}

func (f *tagFile) object(members []member, depth int) object {
	o := object{}
	for _, m := range f.present(members) {
		o[m.name] = f.value(m, depth)
	}
	return o
}

func (f *tagFile) value(m member, depth int) any {
	kind := m.typ & kindMask
	switch {
	case f.err != nil:
		return nil
	case m.typ&list != 0:
		return f.list(kind, f.size(), m.class, depth)
	case m.typ&tuple != 0:
		return f.list(kind, m.count, m.class, depth)
	case kind >= kindVec4 && kind <= kindVec16:
		return f.reals(4 * (kind - kindVec4 + 1))
	case kind == kindStruct:
		if depth == maxDepth {
			f.fail("structs too deep")
			return nil
		}
		return f.object(f.members(m.class), depth+1)
	}
	return f.scalar(kind)
}

func (f *tagFile) scalar(kind int) any {
	switch kind {
	case kindByte:
		return f.take(1)[0]
	case kindInt, kindObject:
		return f.int()
	case kindReal:
		return f.reals(1)
	case kindString:
		return f.string()
	}
	f.fail("no type %d", kind)
	return nil
}

// list is n values of a kind: a []float32 for reals, a [][]float32 for vectors,
// a []object for structs.
func (f *tagFile) list(kind, n int, class string, depth int) any {
	switch {
	case kind == kindByte:
		return f.take(n)
	case kind == kindReal:
		return f.reals(n)
	case kind >= kindVec4 && kind <= kindVec16:
		return f.vectors(kind, n)
	case kind == kindStruct:
		return f.structs(n, class, depth)
	case kind == kindInt:
		f.int() // how many bytes each takes in memory
	}
	out := make([]any, 0, n)
	for range n {
		if f.err == nil {
			out = append(out, f.scalar(kind))
		}
	}
	return out
}

// vectors are n vectors; those of 4 say how many of their reals are written,
// the others being 0.
func (f *tagFile) vectors(kind, n int) [][]float32 {
	width := 4 * (kind - kindVec4 + 1)
	if kind == kindVec4 {
		width = f.int()
		if width < 0 || width > 4 {
			f.fail("a vector of %d", width)
		}
	}
	out := make([][]float32, 0, n)
	for range n {
		if f.err == nil {
			out = append(out, f.reals(width))
		}
	}
	return out
}

// structs are n structs, written a member at a time for all of them.
func (f *tagFile) structs(n int, class string, depth int) []object {
	if depth == maxDepth {
		f.fail("structs too deep")
		return nil
	}
	present := f.present(f.members(class))
	out := make([]object, f.room(n))
	for i := range out {
		out[i] = object{}
	}
	for _, m := range present {
		if m.typ&(list|tuple) != 0 {
			for i := range out {
				out[i][m.name] = f.value(m, depth+1)
			}
			continue
		}
		f.column(out, m, depth+1)
	}
	return out
}

// column sets a member of every struct from the list of its values.
func (f *tagFile) column(out []object, m member, depth int) {
	switch values := f.list(m.typ&kindMask, len(out), m.class, depth).(type) {
	case []any:
		set(out, m.name, values)
	case [][]float32:
		set(out, m.name, values)
	case []object:
		set(out, m.name, values)
	case []byte:
		set(out, m.name, values)
	case []float32:
		set(out, m.name, values)
	}
}

func set[T any](out []object, name string, values []T) {
	for i := range min(len(out), len(values)) {
		out[i][name] = values[i]
	}
}

// objects are the objects of a file by class, the last of a class winning: the
// ones read here come once.
func (f *tagFile) objects(into map[string]object) {
	for f.err == nil {
		switch tag := f.int(); tag {
		case tagVersion:
			f.int()
			f.string()
			f.take(4)
		case tagClass:
			f.class()
		case tagObject, tagObjectID:
			n := f.int()
			if n < 1 || n > len(f.classes) {
				f.fail("no class %d", n)
				return
			}
			into[f.classes[n-1].name] = f.object(f.classes[n-1].members, 0)
		case tagEnd:
			return
		default:
			f.fail("no tag %d", tag)
		}
	}
}

// readAll is the objects of the files end to end in b, by class.
func readAll(b []byte) (map[string]object, error) {
	if !bytes.HasPrefix(b, magic) {
		return nil, errors.New("not a Havok binary tag file")
	}
	out := map[string]object{}
	for at := 0; bytes.HasPrefix(b[at:], magic); {
		f := tagFile{b: b, at: at + len(magic), left: 8 * (len(b) - at), strings: []string{"", ""}}
		f.objects(out)
		if f.err != nil {
			return nil, f.err
		}
		at = f.at
	}
	return out, nil
}
