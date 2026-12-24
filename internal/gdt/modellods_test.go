package gdt

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestCheckWarnsOfABulletMeshInALODSlot(t *testing.T) {
	w := fixture(t)
	mesh := func(rel string, faces int) {
		put(t, w, "model_export/m/"+rel+".xmodel_bin", []byte(fmt.Sprintf("MODEL\nVERSION 7\nNUMFACES %d\n", faces)))
	}
	mesh("lod0", 2000)
	mesh("thin", 199)
	mesh("tenth", 200)
	put(t, w, "model_export/m/broken.xmodel_bin", []byte("MODEL\n"))
	for name, c := range map[string]struct {
		fields []string
		warned bool
	}{
		"a thin mesh":            {[]string{"mediumLod", `m\\thin.xmodel_bin`, "BulletCollisionLOD", "Medium"}, true},
		"by its number":          {[]string{"mediumLod", `m\\thin.xmodel_bin`, "BulletCollisionLOD", "LOD1"}, true},
		"a real LOD":             {[]string{"mediumLod", `m\\tenth.xmodel_bin`, "BulletCollisionLOD", "Medium"}, false},
		"LOD0":                   {[]string{"mediumLod", `m\\thin.xmodel_bin`, "BulletCollisionLOD", "High"}, false},
		"its own file":           {[]string{"mediumLod", `m\\tenth.xmodel_bin`, "BulletCollisionLOD", "Custom", "BulletCollisionFile", `m\\thin.xmodel_bin`}, false},
		"no bullet collision":    {[]string{"mediumLod", `m\\thin.xmodel_bin`, "BulletCollisionLOD", "None"}, false},
		"an automatic LOD":       {[]string{"mediumLod", `m\\thin.xmodel_bin`, "autogenMediumLod", "1", "BulletCollisionLOD", "Medium"}, false},
		"a LOD with no file":     {[]string{"BulletCollisionLOD", "Medium"}, false},
		"a file not there":       {[]string{"mediumLod", `m\\gone.xmodel_bin`, "BulletCollisionLOD", "Medium"}, false},
		"a file no one can read": {[]string{"mediumLod", `m\\broken.xmodel_bin`, "BulletCollisionLOD", "Medium"}, false},
	} {
		body := "{\n" + gdtAsset("prop", "xmodel", append([]string{"filename", `m\\lod0.xmodel_bin`}, c.fields...)...) + "}\n"
		put(t, w, "source_data/prop.gdt", []byte(body))
		res, err := w.Check("source_data/prop.gdt", "")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, a := range res.Assets {
			for _, is := range a.Issues {
				if strings.Contains(is.Msg, "faces") {
					got = append(got, is.Level+" "+is.Field+": "+is.Msg)
				}
			}
		}
		want := []string{"warning BulletCollisionLOD: mediumLod has 199 faces, after 2000 in filename: the game draws it up close at a lower Mesh Quality — " +
			"if it is there for collision alone, name it in BulletCollisionFile, with BulletCollisionLOD Custom"}
		if !c.warned {
			want = nil
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

func TestCopyOfAModelSaysTheDonorsAutomaticLODsComeAlong(t *testing.T) {
	w := fixture(t)
	put(t, w, "source_data/donor.gdt", []byte("{\n"+gdtAsset("donor", "xmodel", "filename", `d\\lod0.xmodel_bin`,
		"autogenMediumLod", "1", "autogenLowLod", "1", "autogenLowestLod", "0", "autogenLod7", "1")+
		gdtAsset("plain", "xmodel", "filename", `d\\lod0.xmodel_bin`)+"}\n"))
	for name, c := range map[string]struct {
		from string
		set  map[string]string
		want string // the fields named, "" for no warning
	}{
		"some removed":           {"donor", map[string]string{"filename": "m", "-autogenLowLod": ""}, "autogenMediumLod, autogenLod7"},
		"its own mesh":           {"donor", map[string]string{"filename": `m\room.xmodel_bin`}, "autogenMediumLod, autogenLowLod, autogenLod7"},
		"some turned off":        {"donor", map[string]string{"filename": `m\room.xmodel_bin`, "autogenMediumLod": "0", "autogenLod7": "1"}, "autogenLowLod"},
		"the donor's own mesh":   {"donor", map[string]string{"dropLOD": "High"}, ""},
		"a donor without a LOD":  {"plain", map[string]string{"filename": `m\room.xmodel_bin`}, ""},
		"every one of them said": {"donor", map[string]string{"filename": "m", "autogenMediumLod": "0", "autogenLowLod": "0", "autogenLod7": "0"}, ""},
	} {
		req := EditRequest{File: "source_data/mine.gdt", Asset: "room", CopyFrom: c.from, Set: map[string]string{}, DryRun: true}
		for k, v := range c.set {
			if gone, ok := strings.CutPrefix(k, "-"); ok {
				req.Unset = append(req.Unset, gone)
			} else {
				req.Set[k] = v
			}
		}
		r, err := w.Edit(req)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(r.Issues, func(is Issue) bool { return strings.Contains(is.Msg, "automatic LODs come along") })
		switch {
		case c.want == "" && i >= 0:
			t.Errorf("%s: %+v", name, r.Issues[i])
		case c.want != "" && (i < 0 || !strings.Contains(r.Issues[i].Msg, "("+c.want+")") || r.Issues[i].Level != "warning"):
			t.Errorf("%s: want %s in %+v", name, c.want, r.Issues)
		}
	}
}

// A copy whose automatic LODs are turned off can still name one of them.
func TestACollisionOrShadowLODIsOneTheModelHas(t *testing.T) {
	const missing = "is a LOD this model doesn't have"
	for name, c := range map[string]struct {
		val  map[string]string
		only string
		want []string // the fields warned of
	}{
		"both gone":             {map[string]string{"BulletCollisionLOD": "Low", "ShadowLOD": "LOD4"}, "filename", []string{"BulletCollisionLOD", "ShadowLOD"}},
		"its automatic LOD off": {map[string]string{"BulletCollisionLOD": "Low", "autogenLowLod": "0"}, "autogenLowLod", []string{"BulletCollisionLOD"}},
		"its file cleared":      {map[string]string{"ShadowLOD": "Low"}, "lowLod", []string{"ShadowLOD"}},
		"named in the edit":     {map[string]string{"ShadowLOD": "Medium"}, "ShadowLOD", []string{"ShadowLOD"}},
		"an automatic LOD":      {map[string]string{"BulletCollisionLOD": "Low", "autogenLowLod": "1"}, "filename", nil},
		"a LOD with its file":   {map[string]string{"BulletCollisionLOD": "Low", "lowLod": "a"}, "filename", nil},
		"its LOD0, or none":     {map[string]string{"BulletCollisionLOD": "High", "ShadowLOD": "Auto"}, "filename", nil},
		"an edit of the rest":   {map[string]string{"BulletCollisionLOD": "Low"}, "skinOverride", nil},
	} {
		var got []string
		for _, is := range namedLODIssues(c.val, map[string]bool{c.only: true}) {
			if is.Level != "warning" || !strings.HasPrefix(is.Msg, c.val[is.Field]+" "+missing) {
				t.Errorf("%s: %+v", name, is)
			}
			got = append(got, is.Field)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	w := fixture(t)
	put(t, w, "source_data/prop.gdt", []byte("{\n"+gdtAsset("prop", "xmodel", "filename", "a", "BulletCollisionLOD", "Low")+"}\n"))
	res, err := w.Check("source_data/prop.gdt", "")
	if err != nil || !slices.ContainsFunc(res.Assets[0].Issues, func(is Issue) bool { return strings.Contains(is.Msg, missing) }) {
		t.Errorf("gdt_check says it: %+v %v", res, err)
	}
}

func TestLODSlotNamesOneOfAModelsLODs(t *testing.T) {
	last := len(lodModels) - 1
	for name, want := range map[string]int{"High": 0, "Low": 2, "LOD0": 0, "lod4": 4, fmt.Sprint("LOD", last): last, fmt.Sprint("LOD", last+1): -1, "LOD-1": -1, "None": -1, "Custom": -1, "Auto": -1} {
		if got := lodSlot(name); got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
}
