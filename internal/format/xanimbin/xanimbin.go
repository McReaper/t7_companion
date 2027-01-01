// Package xanimbin reads what an animation file says of itself: its parts, its
// frames and its notetracks, not the poses. Two encodings are read:
//   - .xanim_bin: LZ4-compressed (internal/format/lz4). Decompressed, it is a
//     stream of tokens aligned to 4 bytes, each a 16-bit id, a 16-bit value (0
//     when the token has none or a wider one follows) and what the id says
//     comes next: nothing, a 32-bit number, a NUL-terminated string padded to 4
//     bytes, or a part's offset or axis. Nothing gives a token's length, so an
//     unknown one ends the reading.
//   - .xanim_export, the text form: NUMPARTS, PART <i> "<name>", FRAMERATE,
//     NUMFRAMES, FRAME <n>, NUMKEYS and FRAME <n> "<note>" lines. Some tools
//     write it under the .xanim_bin name, which the linker refuses.
package xanimbin

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/lz4"
)

// Anim is what a file says of its animation.
type Anim struct {
	Parts  []string // in the file's order
	Rate   int      // frames a second
	Frames int      // NUMFRAMES
	First  int      // the first frame's number
	Notes  []Note   // in the file's order
	Unsaid int      // the notes the file announces past those it holds
	Text   bool     // the file is the text form, whatever its name
}

// Note is a notetrack the animation was exported with, on a frame numbered as
// the file's are.
type Note struct {
	Frame int
	Name  string
}

// Read reads an animation file.
func Read(b []byte) (*Anim, error) {
	d, err := lz4.Unpack(b)
	if err != nil {
		return nil, fmt.Errorf("xanim_bin: %w", err)
	}
	r := reader{}
	if isText(d) {
		r.Text = true
		err = r.lines(d)
	} else {
		err = r.tokens(d)
	}
	if err != nil {
		return nil, err
	}
	return &r.Anim, nil
}

// The ids of the tokens, by what follows them.
const (
	tokComment  = 0xC355 // a string
	tokAnim     = 0x7AAC
	tokVersion  = 0x24D1
	tokNumParts = 0x9279
	tokPart     = 0x360B // a string, the part's name; its value is the part's index
	tokRate     = 0x92D3
	tokFrames   = 0xB917 // a number
	tokFrame    = 0xC723 // a number
	tokPose     = 0x745A // its value is the part whose offset and axes follow
	tokOffset   = 0x9383 // three floats
	tokScale    = 0x1C56 // three floats
	tokX        = 0xDCFD // three 16-bit numbers, its value the first
	tokY        = 0xCCDC
	tokZ        = 0xFCBF
	tokQuad     = 0x6EEE // four words, all 0, after a part's axes in a few stock files
	tokNotes    = 0xC7F3 // the notes of a VERSION 3 file, listed part by part
	tokTracks   = 0x9016 // how many lists a part has
	tokTrack    = 0x4643 // a list's index
	tokNumKeys  = 0x7A6C // how many notes a list has
	tokKey      = 0x1675 // a number, the note's frame, then a string
)

// reader fills an Anim, and counts what the file announces.
type reader struct {
	Anim
	parts, keys   int // announced
	frames, poses int // read: the frames, and the parts posed in them by their last axis
}

// tokens reads the binary form.
func (r *reader) tokens(d []byte) error {
	for i := 0; i < len(d); {
		if i+4 > len(d) {
			return errCut
		}
		next, err := r.token(d, i)
		if err != nil {
			return err
		}
		i = next
	}
	return r.whole()
}

// token reads the token at i and returns where the next one is.
func (r *reader) token(d []byte, i int) (int, error) {
	id, value := binary.LittleEndian.Uint16(d[i:]), int(binary.LittleEndian.Uint16(d[i+2:]))
	at := i + 4
	switch id {
	case tokAnim, tokVersion, tokPose, tokNotes, tokTracks, tokTrack:
		return at, nil
	case tokZ:
		r.poses++
		return skip(d, at, 4)
	case tokX, tokY:
		return skip(d, at, 4)
	case tokOffset, tokScale:
		return skip(d, at, 12)
	case tokQuad:
		return skip(d, at, 16)
	case tokNumParts:
		r.parts = value
		return at, nil
	case tokRate:
		r.Rate = value
		return at, nil
	case tokNumKeys:
		r.keys += value
		return at, nil
	case tokComment:
		_, next, err := cString(d, at)
		return next, err
	case tokPart:
		name, next, err := cString(d, at)
		r.Parts = append(r.Parts, name)
		return next, err
	case tokFrames, tokFrame, tokKey:
		next, err := skip(d, at, 4)
		if err != nil {
			return 0, err
		}
		n := int(binary.LittleEndian.Uint32(d[at:]))
		switch id {
		case tokFrames:
			r.Frames = n
		case tokFrame:
			r.frame(n)
		default:
			var name string
			name, next, err = cString(d, next)
			r.Notes = append(r.Notes, Note{n, name})
		}
		return next, err
	}
	return 0, fmt.Errorf("xanim_bin: unknown token 0x%04X at byte %d of the unpacked file", id, i)
}

func (r *reader) frame(n int) {
	if r.frames == 0 {
		r.First = n
	}
	r.frames++
}

var errCut = errors.New("the animation file stops short: it holds less than it announces")

// whole tells whether the file holds the parts and frames it announced. A tool
// that drops the notes leaves their count, and the rest is good.
func (r *reader) whole() error {
	if r.parts == 0 || r.Frames == 0 {
		return errors.New("the file holds no animation")
	}
	if len(r.Parts) != r.parts || r.frames != r.Frames || r.poses != r.parts*r.frames {
		return errCut
	}
	r.Unsaid = max(0, r.keys-len(r.Notes))
	return nil
}

func skip(d []byte, at, n int) (int, error) {
	if at+n > len(d) {
		return 0, errCut
	}
	return at + n, nil
}

// cString is the NUL-terminated string at a place, and where the next token is.
func cString(d []byte, at int) (string, int, error) {
	n := bytes.IndexByte(d[min(at, len(d)):], 0)
	if n < 0 {
		return "", 0, errCut
	}
	return string(d[at : at+n]), min((at+n+4)&^3, len(d)), nil
}

// isText tells the text form: it starts with a comment or its first keyword.
func isText(d []byte) bool {
	d = bytes.TrimLeft(d, " \t\r\n")
	return bytes.HasPrefix(d, []byte("//")) || bytes.HasPrefix(d, []byte("ANIMATION"))
}

// lines reads the text form.
func (r *reader) lines(d []byte) error {
	for line := range bytes.Lines(d) {
		word, rest, _ := strings.Cut(strings.TrimSpace(string(line)), " ")
		if word == "Z" {
			r.poses++
			continue
		}
		number, quoted, _ := strings.Cut(strings.TrimSpace(rest), " ")
		n, err := strconv.Atoi(number)
		if err != nil {
			continue // a comment, a pose
		}
		name, named := strings.CutPrefix(strings.TrimSpace(quoted), `"`)
		name = strings.TrimSuffix(name, `"`)
		switch {
		case word == "NUMPARTS":
			r.parts = n
		case word == "FRAMERATE":
			r.Rate = n
		case word == "NUMFRAMES":
			r.Frames = n
		case word == "NUMKEYS":
			r.keys += n
		case word == "PART" && named:
			r.Parts = append(r.Parts, name)
		case word == "FRAME" && named:
			r.Notes = append(r.Notes, Note{n, name})
		case word == "FRAME":
			r.frame(n)
		}
	}
	return r.whole()
}
