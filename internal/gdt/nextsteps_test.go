package gdt

import (
	"strings"
	"testing"
)

// After a write, a created asset is zoned unless something else carries it:
// an image (its material), a material (what uses it), an ssi (the map's bake:
// no link of a map lit by its own ssi packs one, verified on real links).
func TestNextStepsZoneOnlyWhatTheLinkerPacks(t *testing.T) {
	created := []*EditResult{{Type: "xmodel", Asset: "m"}, {Type: "ssi", Asset: "s"}, {Type: "image", Asset: "i"}, {Type: "material", Asset: "mt"}, {Type: "fog", Asset: "f"}}
	next := strings.Join(fixture(t).nextSteps(created), "\n")
	for _, want := range []string{"Add `xmodel,m` to the map/mod .zone", `Don't zone ssi "s"`, `Don't zone material "mt"`, `Don't zone fog "f"`} {
		if !strings.Contains(next, want) {
			t.Errorf("lacks %q:\n%s", want, next)
		}
	}
	for _, not := range []string{"`ssi,s`", "`image,i`", "`material,mt`", "`fog,f`"} {
		if strings.Contains(next, not) {
			t.Errorf("asks to zone %s:\n%s", not, next)
		}
	}
}

// A zone line is advised under the linker's name for the type, and only for a
// type some zone list of the install names.
func TestNextStepsKnowTheTypesAZoneTakes(t *testing.T) {
	w := fixture(t)
	put(t, w, "zone_source/all/assetlist/core_common.csv", []byte("xmodel,a\r\n Weapon ,b\r\n//tracer,c\r\nsurfacefx\r\n"))
	put(t, w, "share/raw/zone_source/fury.zpkg", []byte("// a package\ncharacter,d\n"))
	put(t, w, "share/raw/zone_source/zm_levelcommon.zone", []byte("aitype,spawner_zm_usermap_zombie\n"))
	for typ, want := range map[string]string{
		"aitype":       "Add `aitype,new` to the map/mod .zone",
		"xmodel":       "Add `xmodel,new` to the map/mod .zone",
		"character":    "Add `character,new` to the map/mod .zone",
		"bulletweapon": "Add `weapon,new` to the map/mod .zone",
		"tracer":       "No zone list of the install has a `tracer,` line", // commented out
		"surfacefx":    "No zone list of the install has a `surfacefx,` line",
		"invented":     "No zone list of the install has a `invented,` line: \"new\" is probably packed through what references it",
	} {
		next := w.nextSteps([]*EditResult{{Type: typ, Asset: "new"}})
		if len(next) != 2 || !strings.HasPrefix(next[1], want) {
			t.Errorf("%s: %q, want %q", typ, next[1:], want)
		}
	}
}
