// Package d3dbsp reads the entities of a compiled map (.d3dbsp): the text
// cod2map wrote, every prefab's entities in it where they stand in the map and
// under the names the game sees (a prefab's auto1 is pf12_auto1).
//
// The file is "IBSP", its version (95) and a count of lumps, then each lump's
// type and size, then the lumps in that order, each padded to 4 bytes. All
// numbers are 32-bit.
package d3dbsp

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

const (
	version      = 95
	lumpEntities = 0x22
	maxLumps     = 256 // a count past it is no header
)

// Entities reads a compiled map's. A file weighs over 100 MB: only their lump is
// read.
func Entities(r io.ReaderAt) ([]*mapfile.Entity, error) {
	head := make([]byte, 12)
	if _, err := r.ReadAt(head, 0); err != nil || string(head[:4]) != "IBSP" {
		return nil, errors.New("d3dbsp: not a compiled map")
	}
	if v := binary.LittleEndian.Uint32(head[4:]); v != version {
		return nil, fmt.Errorf("d3dbsp: version %d, where Black Ops 3's is %d", v, version)
	}
	n := binary.LittleEndian.Uint32(head[8:])
	if n > maxLumps {
		return nil, fmt.Errorf("d3dbsp: %d lumps", n)
	}
	lumps := make([]byte, 8*n)
	if _, err := r.ReadAt(lumps, int64(len(head))); err != nil {
		return nil, fmt.Errorf("d3dbsp: its list of lumps: %w", err)
	}
	at := int64(len(head) + len(lumps))
	for ; len(lumps) > 0; lumps = lumps[8:] {
		size := int64(binary.LittleEndian.Uint32(lumps[4:]))
		if binary.LittleEndian.Uint32(lumps) == lumpEntities {
			return entities(io.NewSectionReader(r, at, size))
		}
		at += (size + 3) &^ 3
	}
	return nil, errors.New("d3dbsp: it holds no entities")
}

// entities reads their lump: a .map's entities without its header, and a NUL.
func entities(r *io.SectionReader) ([]*mapfile.Entity, error) {
	b, err := io.ReadAll(r)
	if err == nil && int64(len(b)) < r.Size() {
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return nil, fmt.Errorf("d3dbsp: its entities: %w", err)
	}
	m, err := mapfile.Parse(bytes.TrimRight(b, "\x00"))
	if err != nil {
		return nil, fmt.Errorf("d3dbsp: its entities: %w", err)
	}
	return m.Entities, nil
}
