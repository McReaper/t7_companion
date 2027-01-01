package xanimbin

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/xanimbin/xanimbintest"
)

var (
	token = xanimbintest.Token
	two   = []string{"tag_view", "tag_torso"}
)

func join(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func TestReadTheBinaryForm(t *testing.T) {
	got, err := Read(xanimbintest.File(290, 3, 30, two, xanimbintest.Note{Frame: 291, Name: "fire"}, xanimbintest.Note{Frame: 400, Name: "end"}))
	want := &Anim{Parts: two, Rate: 30, Frames: 3, First: 290, Notes: []Note{{291, "fire"}, {400, "end"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, want)
	}
}

// A VERSION 3 file scales its parts and lists its notes part by part; a few
// stock files have four words more after a part's axes.
func TestReadTheOtherTokens(t *testing.T) {
	b := join(token(0x7AAC, 0), token(0x24D1, 3), token(0x9279, 2), token(0x360B, 0, "a"), token(0x360B, 1, "abc"), token(0x92D3, 60), token(0xB917, 0, 1),
		token(0xC723, 0, 0), token(0x745A, 0), token(0x9383, 0, 1, 2, 3), token(0x1C56, 0, 1, 1, 1), token(0xDCFD, 0, 0), token(0xCCDC, 0, 0), token(0xFCBF, 0, 0), token(0x6EEE, 0, 0, 0, 0, 0), token(0x745A, 1), token(0x9383, 0, 1, 2, 3), token(0xDCFD, 0, 0), token(0xCCDC, 0, 0), token(0xFCBF, 0, 0),
		token(0xC7F3, 0), token(0x745A, 0), token(0x9016, 2), token(0x4643, 0), token(0x7A6C, 1), token(0x1675, 0, 5, "one"),
		token(0x4643, 1), token(0x7A6C, 1), token(0x1675, 0, 6, "two"), token(0x745A, 1), token(0x9016, 0))
	got, err := Read(b)
	want := &Anim{Parts: []string{"a", "abc"}, Rate: 60, Frames: 1, Notes: []Note{{5, "one"}, {6, "two"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, want)
	}
}

const export = "// Export time: now\r\nANIMATION\r\nVERSION 3\r\n\r\nNUMPARTS 2\r\nPART 0 \"tag_origin\"\r\nPART 1 \"a joint\"\r\nFRAMERATE 30\r\nNUMFRAMES 2\r\n" +
	"FRAME 7\r\nPART 0\r\nOFFSET 1.0, 2.0, 3.0\r\nX 1 0 0\r\nZ 0 0 1\r\nPART 1\r\nZ 0 0 1\r\nFRAME 8\r\nPART 0\r\nZ 0 0 1\r\nPART 1\r\nZ 0 0 1\r\n"

func TestReadTheTextForm(t *testing.T) {
	for name, tc := range map[string]struct {
		tail string
		want []Note
	}{
		"no notes":       {"", nil},
		"a list":         {"NUMKEYS 2\r\nFRAME 7 \"fire\"\r\nFRAME 8 \"the end\"\r\n", []Note{{7, "fire"}, {8, "the end"}}},
		"a list by part": {"NOTETRACKS\r\nPART 0\r\nNUMTRACKS 1\r\nNOTETRACK 0\r\nNUMKEYS 1\r\nFRAME 7 \"fire\"\r\nPART 1\r\nNUMTRACKS 1\r\nNOTETRACK 0\r\nNUMKEYS 1\r\nFRAME 8 \"end\"\r\n", []Note{{7, "fire"}, {8, "end"}}},
	} {
		got, err := Read([]byte(export + tc.tail))
		want := &Anim{Parts: []string{"tag_origin", "a joint"}, Rate: 30, Frames: 2, First: 7, Notes: tc.want, Text: true}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v\n got %+v\nwant %+v", name, err, got, want)
		}
	}
}

func TestReadSaysWhatIsWrong(t *testing.T) {
	whole := xanimbintest.File(0, 1, 30, two, xanimbintest.Note{Name: "end"})
	for name, tc := range map[string]struct {
		b    []byte
		want string
	}{
		"empty":              {nil, "no animation"},
		"an unknown token":   {join(token(0x7AAC, 0), token(0x1234, 0)), "unknown token 0x1234 at byte 4"},
		"a bad container":    {[]byte("*LZ4*"), "xanim_bin: truncated"},
		"no frame":           {join(token(0x9279, 1), token(0x360B, 0, "a")), "no animation"},
		"a part left out":    {join(token(0x9279, 2), token(0xB917, 0, 1), token(0xC723, 0, 0), token(0xFCBF, 0, 0), token(0xFCBF, 0, 0)), "stops short"},
		"a frame left out":   {join(token(0x9279, 1), token(0x360B, 0, "a"), token(0xB917, 0, 1)), "stops short"},
		"a pose left out":    {join(token(0x9279, 1), token(0x360B, 0, "a"), token(0xB917, 0, 1), token(0xC723, 0, 0)), "stops short"},
		"text cut in a pose": {[]byte(export[:len(export)-30]), "stops short"},
	} {
		if _, err := Read(tc.b); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
	poses := len(whole) - len(token(0x7A6C, 1)) - len(token(0x1675, 0, 0, "end"))
	for n := range len(whole) {
		// cut between two tokens past the poses, the file holds an animation still
		if a, err := Read(whole[:n]); err == nil && (n < poses || a.Unsaid != 1 && n != poses) {
			t.Errorf("the first %d bytes of %d: no error", n, len(whole))
		}
	}
}

func TestReadCountsTheNotesLeftOut(t *testing.T) {
	whole := xanimbintest.File(0, 1, 30, two, xanimbintest.Note{Name: "fire"}, xanimbintest.Note{Name: "end"})
	a, err := Read(whole[:len(whole)-len(token(0x1675, 0, 0, "end"))])
	if err != nil || a.Unsaid != 1 || len(a.Notes) != 1 {
		t.Errorf("%v %+v", err, a)
	}
}

// Every animation of a real install gives what it announces, but those cut
// short; set XANIM_EXPORT to its xanim_export folder, or one under it.
func TestReadOnInstall(t *testing.T) {
	dir := os.Getenv("XANIM_EXPORT")
	if dir == "" {
		t.Skip("XANIM_EXPORT not set")
	}
	files, notes := 0, 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if ext := strings.ToLower(filepath.Ext(p)); err != nil || ext != ".xanim_bin" && ext != ".xanim_export" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files++
		a, err := Read(b)
		if errors.Is(err, errCut) {
			t.Logf("%s: %v", p, err)
			return nil
		}
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		notes += len(a.Notes)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d files, %d notes", files, notes)
}

func FuzzRead(f *testing.F) {
	f.Add(xanimbintest.File(0, 1, 30, two, xanimbintest.Note{Frame: 1, Name: "fire"}))
	f.Add([]byte(export + "NUMKEYS 1\nFRAME 7 \"fire\"\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if a, err := Read(b); err == nil && len(a.Parts) == 0 {
			t.Error("no part, and no error") // and no panic on any input
		}
	})
}
