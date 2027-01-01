// Package xanimbintest writes animation files for the tests of what reads them.
package xanimbintest

import "encoding/binary"

// Token is one token of the binary form: its id, its value, and what follows it.
func Token(id, value int, rest ...any) []byte {
	b := binary.LittleEndian.AppendUint16(nil, uint16(id))
	b = binary.LittleEndian.AppendUint16(b, uint16(value))
	for _, r := range rest {
		switch r := r.(type) {
		case int:
			b = binary.LittleEndian.AppendUint32(b, uint32(r))
		case string:
			b = append(b, r...)
			b = append(b, 0)
			for len(b)%4 != 0 {
				b = append(b, 0)
			}
		}
	}
	return b
}

// Note is a notetrack to write.
type Note struct {
	Frame int
	Name  string
}

// File is an animation as the game's exporter writes it, not compressed: its
// frames numbered from first, its parts still.
func File(first, frames, rate int, parts []string, notes ...Note) []byte {
	b := append(Token(0xC355, 0, "Export filename: 'x'"), Token(0x7AAC, 0)...)
	b = append(b, Token(0x24D1, 4)...)
	b = append(b, Token(0x9279, len(parts))...)
	for i, p := range parts {
		b = append(b, Token(0x360B, i, p)...)
	}
	b = append(b, Token(0x92D3, rate)...)
	b = append(b, Token(0xB917, 0, frames)...)
	for f := range frames {
		b = append(b, Token(0xC723, 0, first+f)...)
		for i := range parts {
			b = append(b, Token(0x745A, i)...)
			b = append(b, Token(0x9383, 0, 0, 0, 0)...)
			for _, axis := range []int{0xDCFD, 0xCCDC, 0xFCBF} {
				b = append(b, Token(axis, 0, 0)...)
			}
		}
	}
	b = append(b, Token(0x7A6C, len(notes))...)
	for _, n := range notes {
		b = append(b, Token(0x1675, 0, n.Frame, n.Name)...)
	}
	return b
}
