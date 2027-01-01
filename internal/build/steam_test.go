package build

import (
	"bytes"
	"context"
	"debug/pe"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gameImporting writes an executable of one section that imports one function
// of lib.
func gameImporting(t *testing.T, dir, lib string) string {
	t.Helper()
	const rva, raw = 0x1000, 0x400
	sec := make([]byte, 0x200)
	le := binary.LittleEndian
	le.PutUint32(sec[0:], rva+0x40)    // the names of what it imports
	le.PutUint32(sec[12:], rva+0x80)   // the library's name
	le.PutUint32(sec[16:], rva+0x60)   // where their addresses go
	le.PutUint64(sec[0x40:], rva+0xC0) // one function, then the end
	le.PutUint64(sec[0x60:], rva+0xC0)
	copy(sec[0x80:], lib+"\x00")
	copy(sec[0xC2:], "SteamAPI_Init\x00")

	opt := pe.OptionalHeader64{Magic: 0x20b, NumberOfRvaAndSizes: 16, SectionAlignment: 0x1000, FileAlignment: 0x200}
	opt.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_IMPORT] = pe.DataDirectory{VirtualAddress: rva, Size: 40}
	var b bytes.Buffer
	head := make([]byte, 0x80)
	copy(head, "MZ")
	le.PutUint32(head[0x3c:], 0x80)
	b.Write(head)
	b.WriteString("PE\x00\x00")
	for _, v := range []any{
		pe.FileHeader{Machine: pe.IMAGE_FILE_MACHINE_AMD64, NumberOfSections: 1, SizeOfOptionalHeader: uint16(binary.Size(opt)), Characteristics: 2},
		opt,
		pe.SectionHeader32{Name: [8]uint8{'.', 'r', 'd', 'a', 't', 'a'}, VirtualSize: 0x200, VirtualAddress: rva, SizeOfRawData: 0x200, PointerToRawData: raw},
	} {
		if err := binary.Write(&b, le, v); err != nil {
			t.Fatal(err)
		}
	}
	b.Write(make([]byte, raw-b.Len()))
	b.Write(sec)
	exe := filepath.Join(dir, "BlackOps3.exe")
	if err := os.WriteFile(exe, b.Bytes(), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func onSteam(t *testing.T, s steam) {
	t.Helper()
	old := steamNow
	t.Cleanup(func() { steamNow = old })
	steamNow = func() steam { return s }
}

func TestSteamRefusal(t *testing.T) {
	ofSteam, other := gameImporting(t, t.TempDir(), "steam_api64.dll"), gameImporting(t, t.TempDir(), "KERNEL32.dll")
	for _, c := range []struct {
		name string
		exe  string
		now  steam
		want string
	}{
		{"Steam closed", ofSteam, steam{}, "Steam isn't running"},
		{"Steam signed out", ofSteam, steam{runs: true}, "nobody is signed in"},
		{"Steam signed in", ofSteam, steam{runs: true, signedIn: true}, ""},
		{"a copy that needs no Steam", other, steam{}, ""},
		{"an executable that can't be read", filepath.Join(t.TempDir(), "none.exe"), steam{}, ""},
	} {
		onSteam(t, c.now)
		if got := steamRefusal(c.exe); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRunGameStartsNothingWithoutSteam(t *testing.T) {
	onSteam(t, steam{})
	dir := t.TempDir()
	gameImporting(t, dir, "steam_api64.dll")
	sr := runGame(context.Background(), dir, nil)
	if sr.OK || sr.Name != "run" || len(sr.Errors) != 1 || !strings.Contains(sr.Errors[0], "nothing was started") {
		t.Errorf("got %+v", sr)
	}
	_ = readSteam() // this machine's, whatever it is
}
