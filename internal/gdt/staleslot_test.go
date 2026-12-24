package gdt

import (
	"reflect"
	"strings"
	"testing"
)

func techsetReading(category string, slots ...string) string {
	b := "Globals()\n{\n\tcategory = \"" + category + "\"\n}\n"
	for _, s := range slots {
		b += "Texture( \"" + s + "\" )\n{\n\timage = Image( <" + s + ", $white> )\n}\n"
	}
	return b
}

func gdtAsset(name, typ string, fields ...string) string {
	b := "\t\"" + name + "\" ( \"" + typ + ".gdf\" )\n\t{\n"
	for i := 0; i < len(fields); i += 2 {
		b += "\t\t\"" + fields[i] + "\" \"" + fields[i+1] + "\"\n"
	}
	return b + "\t}\n"
}

// An extractor's GDT puts an image in a slot its material's type doesn't read,
// and the link quietly leaves it out: that one is told apart from the slots
// APE leaves behind, whose image something else uses.
func TestCheckWarnsOfAnImageOnlyAnUnreadSlotNames(t *testing.T) {
	w := fixture(t)
	dir := "share/raw/techsetdefs_stable/geometry/"
	put(t, w, dir+"lit_plus.techsetdef", []byte(techsetReading("Geometry Plus", "colorMap", "cosinePowerMap")))
	put(t, w, "share/raw/techsetdefs_stable/geometry_advanced/lit_advanced.techsetdef", []byte(techsetReading("Geometry Advanced", "colorMap", "cosinePowerMap", "occMap")))
	put(t, w, dir+"lit_advanced_wet.techsetdef", []byte(techsetReading("Geometry Advanced", "colorMap", "cosinePowerMap")))
	put(t, w, dir+"lit_gloss.techsetdef", []byte(techsetReading("Geometry", "cosinePowerMap")))              // loses the colorMap
	put(t, w, dir+"lit_camo.techsetdef", []byte(techsetReading("Weapon", "colorMap", "cosinePowerMap")))     // another category
	put(t, w, dir+"unlit_plus.techsetdef", []byte(techsetReading("Geometry", "colorMap", "cosinePowerMap"))) // another family
	w, err := Open(w.Root)                                                                                   // the material types as they are now
	if err != nil {
		t.Fatal(err)
	}
	image := func(name string) string { return gdtAsset(name, "image") }
	ported := "{\n" + image("prop_c") + image("prop_g") + image("shared_g") + image("base_g") +
		gdtAsset("prop", "material", "materialCategory", "Geometry", "materialType", "lit", "colorMap", "prop_c", "cosinePowerMap", "prop_g") +
		gdtAsset("leftover", "material", "materialCategory", "Geometry", "materialType", "lit", "cosinePowerMap", "shared_g") +
		gdtAsset("reader", "material", "materialCategory", "Geometry Plus", "materialType", "lit_plus", "cosinePowerMap", "shared_g") +
		gdtAsset("elsewhere", "material", "materialCategory", "Geometry", "materialType", "lit", "cosinePowerMap", "image_of_another_gdt") +
		gdtAsset("parented", "material", "materialCategory", "Geometry", "materialType", "lit", "cosinePowerMap", "base_g") +
		"\t\"child_g\" [ \"base_g\" ]\n\t{\n\t}\n" +
		gdtAsset("untyped", "material", "materialCategory", "Geometry", "materialType", "no_such_type", "cosinePowerMap", "prop_g") + "}\n"
	lost := func(t *testing.T, file, asset string) []string {
		t.Helper()
		res, err := w.Check(file, asset)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, a := range res.Assets {
			for _, is := range a.Issues {
				if is.Code == codeStaleSlot {
					out = append(out, is.Level+" "+a.Asset+" "+is.Field+": "+is.Msg)
				}
			}
		}
		return out
	}
	// a type nobody knows reads who knows what: its image isn't called lost
	put(t, w, "source_data/ported.gdt", []byte(ported))
	if got := lost(t, "source_data/ported.gdt", ""); got != nil {
		t.Errorf("the untyped material may read prop_g: %q", got)
	}
	put(t, w, "source_data/ported2.gdt", []byte(strings.Replace(ported, "no_such_type", "lit", 1)))
	want := func(asset, types string) string {
		return "warning " + asset + ` cosinePowerMap: materialType "lit" doesn't read cosinePowerMap: the material loses image "prop_g", ` +
			"which nothing else in this GDT uses — " + types + " would read it"
	}
	// a material whose type is its first field, and a slot no type reads
	put(t, w, "source_data/ported3.gdt", []byte("{\n"+image("prop_n")+gdtAsset("first", "material", "materialType", "lit", "normalMap", "prop_n")+"}\n"))
	if got := lost(t, "source_data/ported3.gdt", "first"); len(got) != 1 || !strings.HasSuffix(got[0], `loses image "prop_n", which nothing else in this GDT uses`) {
		t.Errorf("no type reads it: %q", got)
	}
	prop := want("prop", "lit_plus or lit_advanced")
	if got := lost(t, "source_data/ported2.gdt", "prop"); !reflect.DeepEqual(got, []string{prop}) {
		t.Errorf("one asset's:\n got %q\nwant %q", got, prop)
	}
	if got := lost(t, "source_data/ported2.gdt", ""); !reflect.DeepEqual(got, []string{prop, want("untyped", "lit_gloss or lit_plus")}) {
		t.Errorf("got %q", got)
	}
}

// Nobody fixes a stock GDT, and Treyarch's own keep such slots.
func TestCheckLeavesTheUnreadSlotsOfStockGDTs(t *testing.T) {
	w := fixture(t)
	body := "{\n" + gdtAsset("s_g", "image") + gdtAsset("s", "material", "materialCategory", "Geometry", "materialType", "lit", "cosinePowerMap", "s_g") + "}\n"
	put(t, w, "source_data/mine.gdt", []byte(body))
	f, err := w.Load("source_data/mine.gdt")
	if err != nil {
		t.Fatal(err)
	}
	if got := w.lostImages(f); !reflect.DeepEqual(got, map[string]bool{"s_g": true}) {
		t.Fatalf("lost %v", got)
	}
	put(t, w, "model_export/stock.gdt", []byte(body))
	if f, err = w.Load("model_export/stock.gdt"); err != nil {
		t.Fatal(err)
	}
	if got := w.lostImages(f); got != nil {
		t.Errorf("a stock GDT's: %v", got)
	}
}
