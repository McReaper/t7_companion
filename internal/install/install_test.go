package install

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestToolsAndGameTakeThePathAskedForFirst(t *testing.T) {
	for _, c := range []struct{ tools, game, envTools, envGame, wantTools, wantGame string }{
		{"a", "b", "c", "d", "a", "b"},
		{"a", "", "c", "d", "a", "d"},
		{"a", "", "c", "", "a", "a"},
		{"", "", "c", "d", "c", "d"},
		{"", "", "c", "", "c", "c"},
		{`a\`, "b/", "", "", "a", "b"},
		{"", "", `c\/`, "", "c", "c"},
		{"/", `\`, "c", "d", "c", "d"}, // nothing but separators is no path
		{"", "", "", "d", "", "d"},
		{"", "", "", "", "", ""},
	} {
		t.Setenv("TA_TOOLS_PATH", c.envTools)
		t.Setenv("TA_GAME_PATH", c.envGame)
		tools, err := Tools(c.tools)
		if tools != c.wantTools || (err == nil) != (tools != "") {
			t.Errorf("%+v: tools %q %v", c, tools, err)
		}
		game, err := Game(c.game, c.tools)
		if game != c.wantGame || (err == nil) != (game != "") {
			t.Errorf("%+v: game %q %v", c, game, err)
		}
	}
}

func folder(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOfIsTheFolderWithDeffilesAbove(t *testing.T) {
	root := t.TempDir()
	folder(t, filepath.Join(root, "deffiles"))
	t.Setenv("TA_TOOLS_PATH", `D:\elsewhere\`)
	if got := Of(filepath.Join(root, "map_source", "zm", "x.map")); got != root {
		t.Errorf("Of = %q, want %q", got, root)
	}
	if got := Of(filepath.Join(t.TempDir(), "x.map")); got != `D:\elsewhere` {
		t.Errorf("a file in no install: %q, want $TA_TOOLS_PATH's", got)
	}
	t.Setenv("TA_TOOLS_PATH", "")
	if got := Of(""); got != "" {
		t.Errorf("no file and no TA_TOOLS_PATH: %q", got)
	}
}

func TestATargetsPaths(t *testing.T) {
	r := filepath.FromSlash("/bo3")
	at := func(p string) string { return filepath.Join(r, filepath.FromSlash(p)) }
	m, mod := Map(r, "ZM_a"), Mod(r, "my_mod")
	for got, want := range map[string]string{
		m.Dir(): "usermaps/ZM_a", m.ZoneSource(): "usermaps/ZM_a/zone_source", m.AssetInfo(): "usermaps/ZM_a/zone_source/all/assetinfo",
		m.Zone(): "usermaps/ZM_a/zone", m.Source(): "map_source/zm/ZM_a.map", m.Compiled(".led"): "share/raw/maps/zm/ZM_a.led",
		mod.Dir(): "mods/my_mod", mod.Zone(): "mods/my_mod/zone", MapSource(r): "map_source",
		Map(r, "z").Source(): "map_source/z/z.map",
	} {
		if got != at(want) {
			t.Errorf("got %s, want %s", got, at(want))
		}
	}
	for _, want := range []Target{m, mod} {
		if got := At(want.Dir()); got != want {
			t.Errorf("At(%s) = %+v", want.Dir(), got)
		}
	}
	if m.Kind() != "usermap" || mod.Kind() != "mod" {
		t.Errorf("kinds %q and %q", m.Kind(), mod.Kind())
	}
}

func TestFindTakesAMapBeforeAMod(t *testing.T) {
	root := t.TempDir()
	folder(t, Mod(root, "both").Dir())
	folder(t, Map(root, "both").Dir())
	folder(t, Mod(root, "a_mod").Dir())
	if err := os.WriteFile(Map(root, "a_mod").Dir(), nil, 0o644); err != nil { // a file is no map's folder
		t.Fatal(err)
	}
	for name, want := range map[string]Target{"both": Map(root, "both"), "a_mod": Mod(root, "a_mod"), "none": {}, "": {}} {
		if got, ok := Find(root, name); got != want || ok != (want != Target{}) {
			t.Errorf("%q: %+v %v, want %+v", name, got, ok, want)
		}
	}
}

func TestGlobGoesOverEveryMapAndMod(t *testing.T) {
	root := t.TempDir()
	zones := []string{folder(t, Map(root, "zm_a").ZoneSource()), folder(t, Map(root, "zm_b").ZoneSource()), folder(t, Mod(root, "m").ZoneSource())}
	folder(t, Mod(root, "empty").Dir())
	if got := Glob(root, "zone_source"); !slices.Equal(got, zones) {
		t.Errorf("got %v, want %v", got, zones)
	}
	if got := Mod(root, "*").Glob("zone_*"); !reflect.DeepEqual(got, zones[2:]) {
		t.Errorf("the mods' alone: %v", got)
	}
}

// Only this package reads the roots' variables, or names the folder of a map
// or a mod in a path: a second copy of the rule is one to forget.
func TestNobodyElseSaysWhereThingsAre(t *testing.T) {
	allowed := map[string]bool{
		"gdt/assetindex.go": true, // the folders gdtdb reads GDTs from, when gdtdb.ini doesn't say
	}
	byHand := regexp.MustCompile(`env\("TA_|"(usermaps|mods|map_source)"`)
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return err
		}
		rel, _ := filepath.Rel("..", path)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "install/") || allowed[rel] {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if m := byHand.FindString(line); m != "" && !strings.HasPrefix(strings.TrimSpace(line), "//") {
				t.Errorf("internal/%s:%d has %s: take it from internal/install", rel, i+1, m)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
