package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// modRoot is a mod-tools root with a mod, my_mod, whose core_mod and zm_mod
// zones are linked, each with a >class chain of its own: core_mod's ignores
// core_common, zm_mod's zm_patch. The user's GDT defines my_gun, which both
// pack and both lists ship.
func modRoot(t *testing.T) (root string, write func(rel, body string)) {
	t.Helper()
	root = sourcesRoot(t)
	write = func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("share/zone_source/core_mod.class", "ignore,core_common\n")
	write("zone_source/all/assetlist/core_common.csv", "fx,my_fx\nweapon,my_gun\n")
	const zs = "mods/my_mod/zone_source/"
	write(zs+"core_mod.zone", ">class,core_mod\nfx,my_fx\nweapon,my_gun\n")
	write(zs+"zm_mod.zone", ">class,zm_mod_level\nweapon,my_gun\nfx,my_fx\n")
	const head = "index,type,name,resident,streamed,parentStack\n"
	write(zs+"all/assetinfo/core_mod.csv", head+"1,fx,my_fx,10,0,|zone_source/core_mod.zone|csv\n2,weapon,my_gun,20,0,|zone_source/core_mod.zone|csv\n")
	write(zs+"all/assetinfo/zm_mod.csv", head+"1,weapon,my_gun,30,0,|zone_source/zm_mod.zone|csv\n2,image,gun_c,5,900,|my_gun|weapon|zone_source/zm_mod.zone|csv\n3,fx,my_fx,10,0,|zone_source/zm_mod.zone|csv\n")
	for _, z := range []string{"core_mod", "zm_mod"} {
		write(zs+"all/assetinfo/"+z+".deps", "version,1,2\n")
	}
	return root, write
}

// The linker names a mod's reports by its zones (core_mod, zm_mod), not by the
// mod: the zone tools answer for all of them.
func TestZoneToolsOnAMod(t *testing.T) {
	root, _ := modRoot(t)

	ex, err := zoneExplain(root, "my_mod", "my_fx", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(ex.Packed) != 2 || ex.Packed[0].PulledInBy[0] != "zone_source/core_mod.zone" || ex.Packed[1].PulledInBy[0] != "zone_source/zm_mod.zone" {
		t.Fatalf("an asset two zones pack, from each: %+v", ex.Packed)
	}
	if !strings.Contains(ex.Packed[0].Stock, "core_common.csv:1 is active") || ex.Packed[1].Stock != "" {
		t.Errorf("each zone's own >class says what ships stock: %+v", ex.Packed)
	}
	if ex, err = zoneExplain(root, "my_mod", "gun", ""); err != nil || len(ex.Similar) != 2 {
		t.Errorf("near names, from every zone: %+v, %v", ex, err)
	}

	all, err := zoneContents(root, "my_mod", "")
	if err != nil || all.Assets != 5 || all.Resident != 75 || all.Streamed != 900 {
		t.Errorf("both zones weighed: %+v, %v", all, err)
	}
	if gun, err := zoneContents(root, "my_mod", "weapon,my_gun"); err != nil || gun.Assets != 3 {
		t.Errorf("a line of both zones: %+v, %v", gun, err)
	}
	if im, err := zoneImages(root, "my_mod", ""); err != nil || im.NoGDT.Images != 1 {
		t.Errorf("the images of every zone: %+v, %v", im, err)
	}

	ck, err := zoneCheck(root, "my_mod")
	if err != nil {
		t.Fatal(err)
	}
	var yours []string
	for _, z := range ck.Zoned {
		yours = append(yours, z.Yours+" "+z.Stock)
	}
	if want := []string{ // zm_mod's my_fx ships: only core_mod's class ignores it
		"zoned at mods/my_mod/zone_source/core_mod.zone:2 zone_source/all/assetlist/core_common.csv:1",
		"zoned at mods/my_mod/zone_source/core_mod.zone:3 zone_source/all/assetlist/core_common.csv:2",
		"zoned at mods/my_mod/zone_source/zm_mod.zone:2 zone_source/all/assetlist/zm_patch.csv:2",
	}; !reflect.DeepEqual(yours, want) {
		t.Errorf("zoned but stock:\n got %q\nwant %q", yours, want)
	}
	if got := strings.Join(ck.Inherited.Ignore, ","); got != "core_common,zm_patch" {
		t.Errorf("inherited: %s", got)
	}
	if len(ck.GDTs) != 1 || ck.GDTs[0].GDT != "source_data/mine.gdt" || !reflect.DeepEqual(ck.GDTs[0].Lists, []string{"core_common", "zm_patch"}) {
		t.Errorf("GDT versions not used: %+v", ck.GDTs)
	}
}

// A mod's reports are as old as the oldest, and a zone added since the last
// link counts as changed; a mod with no zone linked has no report.
func TestZoneStatusOfAMod(t *testing.T) {
	root, write := modRoot(t)
	info := filepath.Join(root, "mods", "my_mod", "zone_source", "all", "assetinfo")
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(filepath.Join(info, "zm_mod.csv"), old, old); err != nil {
		t.Fatal(err)
	}
	// mine.gdt defines my_gun, which both zones pack: changed after zm_mod's link, named once
	before := time.Now().Add(-24 * time.Hour)
	if err := os.Chtimes(filepath.Join(root, "source_data", "mine.gdt"), before, before); err != nil {
		t.Fatal(err)
	}
	write("mods/my_mod/zone_source/mp_mod.zone", "fx,my_fx\n")
	all, err := zoneContents(root, "my_mod", "")
	if err != nil {
		t.Fatal(err)
	}
	if all.Linked != old.Format("2006-01-02 15:04") || !all.Stale ||
		!reflect.DeepEqual(all.ChangedEg, []string{"mods/my_mod/zone_source/mp_mod.zone", "source_data/mine.gdt"}) {
		t.Errorf("got %+v", all.zoneStatus)
	}
	for _, z := range []string{"core_mod", "zm_mod"} {
		if err := os.Remove(filepath.Join(info, z+".csv")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := zoneContents(root, "my_mod", ""); err == nil || !strings.Contains(err.Error(), "link the zone first") {
		t.Errorf("no zone linked: %v", err)
	}
}
