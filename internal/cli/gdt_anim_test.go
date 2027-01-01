package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/format/xanimbin/xanimbintest"
)

// animRoot is an install whose source_data/anims.gdt holds xanims, by name and
// file.
func animRoot(t *testing.T, anims map[string]string, files map[string][]byte) string {
	t.Helper()
	root := fakeToolsRoot(t)
	g := "{\r\n"
	for name, file := range anims {
		g += fmt.Sprintf("\t%q ( \"xanim.gdf\" )\r\n\t{\r\n\t\t\"filename\" %q\r\n\t\t\"type\" \"relative\"\r\n\t\t\"customnote0action\" \"None\"\r\n\t\t\"fx_customnote1action\" \"Sound\"\r\n\t}\r\n", name, file)
	}
	g += "\t\"child\" [ \"walk\" ]\r\n\t{\r\n\t\t\"type\" \"delta\"\r\n\t}\r\n}\r\n"
	files["source_data/anims.gdt"] = []byte(g)
	files["deffiles/xanim.awi"] = []byte("\tAsset.AddEntry_Path( \"filename\", \"\" ).SetRelativePath( \"xanim_export/\" );\n\tAsset.AddEntry_Combo( \"type\", \"delta | relative\" );\n")
	for rel, b := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestGDTGetReadsAnAnimationsFile(t *testing.T) {
	note := func(frame int, name string) xanimbintest.Note { return xanimbintest.Note{Frame: frame, Name: name} }
	var joints []string
	var many []xanimbintest.Note
	for i := range animPartsLimit + 2 {
		joints = append(joints, fmt.Sprintf("j_%02d", i))
	}
	for i := range animNotesLimit + 1 {
		many = append(many, note(i, "step"))
	}
	whole := xanimbintest.File(290, 3, 30, []string{"tag_view", "tag_torso"}, note(291, "fire"))
	root := animRoot(t, map[string]string{"walk": `my\walk.xanim_bin`, "body": `my\body.xanim_bin`, "gone": `my\gone.xanim_bin`, "bad": `my\bad.xanim_bin`, "lost": `my\lost.xanim_bin`, "text": `my\text.xanim_bin`, "export": `my\export.XANIM_EXPORT`, "none": ""},
		map[string][]byte{
			"xanim_export/my/walk.xanim_bin":      whole,
			"xanim_export/my/lost.xanim_bin":      whole[:len(whole)-len(xanimbintest.Token(0x1675, 0, 291, "fire"))],
			"xanim_export/my/body.xanim_bin":      xanimbintest.File(0, 1, 30, joints, many...),
			"xanim_export/my/bad.xanim_bin":       []byte("nothing of the kind."),
			"xanim_export/my/text.xanim_bin":      []byte("ANIMATION\nNUMPARTS 1\nPART 0 \"tag_origin\"\nFRAMERATE 30\nNUMFRAMES 1\nFRAME 0\nPART 0\nZ 0 0 1\n"),
			"xanim_export/my/export.XANIM_EXPORT": []byte("ANIMATION\nNUMPARTS 1\nPART 0 \"tag_origin\"\nFRAMERATE 30\nNUMFRAMES 1\nFRAME 0\nPART 0\nZ 0 0 1\n"),
		})
	c, _ := mcpClient(t)
	walk := gdtAnimation{File: "xanim_export/my/walk.xanim_bin", Frames: 3, First: 290, Rate: 30, Notes: []gdtNote{{291, "fire"}}, Parts: 2, Names: []string{"tag_view", "tag_torso"}}
	export := gdtAnimation{File: "xanim_export/my/export.XANIM_EXPORT", Frames: 1, Rate: 30, Notes: []gdtNote{}, Parts: 1, Names: []string{"tag_origin"}}
	text := export
	text.File, text.Form = "xanim_export/my/text.xanim_bin", "the text of an .xanim_export"
	lost := walk
	lost.File, lost.Notes, lost.MoreNotes = "xanim_export/my/lost.xanim_bin", []gdtNote{}, "the file announces 1 more, and doesn't hold them"
	for name, want := range map[string]any{"walk": walk, "child": walk, "text": text, "export": export, "lost": lost,
		"gone": gdtNoAnimation{"xanim_export/my/gone.xanim_bin", "the file isn't there"},
		"bad":  gdtNoAnimation{"xanim_export/my/bad.xanim_bin", "xanim_bin: unknown token 0x6F6E at byte 0 of the unpacked file"},
		"none": gdtNoAnimation{"", "the asset names no file"},
	} {
		out, isErr := call(t, c, "gdt_get", map[string]any{"name": name, "tools_path": root})
		var got struct {
			Own       map[string]string `json:"own_fields"`
			Inherited map[string]string `json:"inherited_fields"`
			Animation json.RawMessage   `json:"animation"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || isErr || got.Own["type"]+got.Inherited["fx_customnote1action"] == "" {
			t.Errorf("%s: its fields don't come back: %v\n%s", name, err, out)
		}
		if w, err := json.Marshal(want); err != nil || string(got.Animation) != string(w) {
			t.Errorf("%s: %v\n got %s\nwant %s", name, err, got.Animation, w)
		}
	}
	type view struct {
		Own       map[string]string `json:"own_fields"`
		Animation *gdtAnimation     `json:"animation"`
	}
	get := func(name string, more ...string) view {
		t.Helper()
		cmd := newGDTCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"get", "--tools-path", root, name}, more...))
		var v view
		if err := cmd.Execute(); err != nil || json.Unmarshal([]byte(out.String()), &v) != nil {
			t.Fatalf("gdt get %s: %v\n%s", name, err, out.String())
		}
		return v
	}
	if v := get("walk"); v.Own["customnote0action"] != "" || v.Own["fx_customnote1action"] != "Sound" {
		t.Errorf("a free note slot is shown, or a used one isn't: %v", v.Own)
	}
	a := get("body").Animation
	if a.Parts != animPartsLimit+2 || len(a.Names) != animPartsLimit || a.MoreParts != "2 more (pass all=true)" || len(a.Notes) != animNotesLimit || a.MoreNotes != "1 more (pass all=true)" {
		t.Errorf("a body's parts and notes aren't capped: %+v", a)
	}
	if a = get("body", "--all").Animation; len(a.Names) != animPartsLimit+2 || a.MoreParts != "" || len(a.Notes) != animNotesLimit+1 || a.MoreNotes != "" {
		t.Errorf("--all doesn't give every part and note: %+v", a)
	}
	if a = get("walk", "--filter", "type").Animation; a != nil {
		t.Errorf("asked for a field, it gave the animation too: %+v", a)
	}
	if a = get("clean").Animation; a != nil {
		t.Errorf("a material has an animation: %+v", a)
	}
}
