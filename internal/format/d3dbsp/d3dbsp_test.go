package d3dbsp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/d3dbsp/d3dbsptest"
)

const two = "{\n\"classname\" \"worldspawn\"\n}\n{\n\"origin\" \"1 2 3\"\n\"classname\" \"info_player_start\"\n\"guid\" \"DF099812\"\n}\n"

func TestEntities(t *testing.T) {
	got, err := Entities(bytes.NewReader(d3dbsptest.Map(two)))
	if err != nil || len(got) != 2 || got[1].Class() != "info_player_start" || got[1].Guid() != "" {
		t.Fatalf("%v %+v", err, got)
	}
	if o, _ := got[1].Key("origin"); o != "1 2 3" {
		t.Errorf("origin %q", o)
	}
	if id, _ := got[1].Key("guid"); id != "DF099812" {
		t.Errorf("guid %q", id)
	}
}

func TestEntitiesSaysWhatIsWrong(t *testing.T) {
	whole := d3dbsptest.Map(two)
	for name, tc := range map[string]struct {
		b    []byte
		want string
	}{
		"empty":                 {nil, "not a compiled map"},
		"another file":          {[]byte("IWffu100 and on"), "not a compiled map"},
		"another game's":        {d3dbsptest.File(45, d3dbsptest.Lump{Type: 0x22, Data: two}), "version 45"},
		"a count that is no":    {append([]byte("IBSP\x5f\x00\x00\x00"), 1, 1, 0, 0), "257 lumps"},
		"cut in its list":       {whole[:20], "its list of lumps: EOF"},
		"cut in its entities":   {whole[:80], "its entities: unexpected EOF"},
		"no entities":           {d3dbsptest.File(95, d3dbsptest.Lump{Type: 1, Data: two}), "holds no entities"},
		"a brace never closed":  {d3dbsptest.Map("{\n"), "its entities: mapfile: 1 brace(s) still open"},
		"nothing but its magic": {[]byte("IBSP"), "not a compiled map"},
	} {
		if _, err := Entities(bytes.NewReader(tc.b)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
}

// Every compiled map of a real install gives its entities, the worldspawn
// among them; set T7KB_ORACLE=1 and TA_TOOLS_PATH.
func TestEntitiesOnInstall(t *testing.T) {
	root := os.Getenv("TA_TOOLS_PATH")
	if os.Getenv("T7KB_ORACLE") == "" || root == "" {
		t.Skip("T7KB_ORACLE and TA_TOOLS_PATH not set")
	}
	files, _ := filepath.Glob(filepath.Join(root, "share", "raw", "maps", "*", "*.d3dbsp"))
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		all, err := Entities(f)
		_ = f.Close()
		worlds := 0
		for _, e := range all {
			if e.Class() == "worldspawn" {
				worlds++
			}
		}
		if err != nil || worlds != 1 {
			t.Errorf("%s: %d entities, %d worldspawn, %v", p, len(all), worlds, err)
		}
	}
	t.Logf("%d maps", len(files))
}

func FuzzEntities(f *testing.F) {
	f.Add(d3dbsptest.Map(two))
	f.Fuzz(func(_ *testing.T, b []byte) {
		_, _ = Entities(bytes.NewReader(b)) // must not panic on any input
	})
}
