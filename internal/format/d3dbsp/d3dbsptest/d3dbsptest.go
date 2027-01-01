// Package d3dbsptest writes compiled maps for the tests of what reads them: a
// real one needs cod2map.
package d3dbsptest

import "encoding/binary"

// Lump is a part of the file, by its type.
type Lump struct {
	Type int
	Data string
}

// File is a compiled map of those lumps.
func File(version int, lumps ...Lump) []byte {
	word := binary.LittleEndian.AppendUint32
	b := word(word([]byte("IBSP"), uint32(version)), uint32(len(lumps)))
	for _, l := range lumps {
		b = word(word(b, uint32(l.Type)), uint32(len(l.Data)))
	}
	for _, l := range lumps {
		b = append(b, l.Data...)
		for len(b)%4 != 0 {
			b = append(b, 0)
		}
	}
	return b
}

// Map is a compiled map that holds those entities, as cod2map writes them.
func Map(entities string) []byte {
	return File(95, Lump{0, "planes"}, Lump{0x22, entities + "\x00"}, Lump{0x4d, "12345678"})
}
