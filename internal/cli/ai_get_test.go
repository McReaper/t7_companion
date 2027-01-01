package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/ai"
	"github.com/McReaper/t7_companion/internal/gdt"
)

// aiRoot is an install with an aitype whose files fit together, and the map
// zm_m, whose copy of the tree doesn't.
func aiRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", t.TempDir()) // the index cache
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TA_TOOLS_PATH", "")
	t.Cleanup(gdt.Release)
	asset := func(name, typ, fields string) string {
		return "\t\"" + name + "\" ( \"" + typ + ".gdf\" )\n\t{\n" + regexp.MustCompile(`(\S+)=(\S*) ?`).ReplaceAllString(fields, "\t\t\"$1\" \"$2\"\n") + "\t}\n"
	}
	for path, body := range map[string]string{
		"deffiles/x":                     "",
		"share/raw/techsetdefs_stable/x": "",
		"source_data/ai.gdt": "{\n" + asset("archetype_a", "aitype", "behaviorTreeName=zm_a.ai_bt animStateMachineName=zm_a.ai_asm animSelectorTableName=zm_a.ai_ast "+
			"animMappingTableDefault=table1 animMappingTableName=zm_a.ai_am animMappingTableName2= animMappingTableName3=zm_b.ai_am") +
			asset("archetype_gone", "aitype", "animSelectorTableName=gone.ai_ast") + asset("archetype_none", "aitype", "health=100") + asset("a_walk", "xanim", "type=delta looping=1") + asset("a_once", "xanim", "type=delta looping=0") + "}\n",
		"zone_source/all/assetlist/zm_x.csv":          "xanim,A_Stock,zm\n//xanim,a_out\nxmodel,a_model\n",
		"share/raw/behavior/zm_a.ai_bt":               `{"ASMStateName": "walk@zombie", "StartFunction": "start"}` + "\n",
		"share/raw/animstatemachines/zm_a.ai_asm":     `{"states": {"zombie": {"substates": {"walk": {"animation_selector": "walk", "loopsync": true}}}}}` + "\n",
		"share/raw/animtables/zm_a.ai_ast":            "walk\n_animation_alias\nwalk\nstock\n",
		"share/raw/animtables/zm_a.ai_am":             "walk,a_walk\n",
		"share/raw/animtables/zm_b.ai_am":             "stock,a_stock\n",
		"share/raw/scripts/zm/_zm_ai_a.gsc":           "f(\"start\", &start);\nf(\"jump\", &jump);\n",
		"share/raw/scripts/zm/gametypes/zclassic.gsc": "f(\"played\", &played);\n",
		"usermaps/zm_m/scripts/zm/zm_m.gsc":           "function main() {}\n",
		"usermaps/zm_m/behavior/zm_a.ai_bt":           "{\"ASMStateName\": \"run@zombie\", \"children\": [{\"StartFunction\": \"start\", \"UpdateFunction\": \"nobody\"},\n{\"scriptFunction\": \"jump\"}, {\"scriptFunction\": \"played\"}]}\n",
		"mods/my_mod/behavior/other.ai_bt":            "{}\n",
	} {
		p := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.ReplaceAll(body, "\n", "\r\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// Both surfaces read what the aitype names, the map's own copies first, and
// follow the map's scripts.
func TestAIGetOnBothSurfaces(t *testing.T) {
	root := aiRoot(t)
	yes, no, two := true, false, 2
	files := []ai.File{{Path: "usermaps/zm_m/behavior/zm_a.ai_bt"}, {Path: "share/raw/animstatemachines/zm_a.ai_asm"}, {Path: "share/raw/animtables/zm_a.ai_ast"},
		{Path: "share/raw/animtables/zm_a.ai_am"}, {Path: "share/raw/animtables/zm_b.ai_am"}}
	walk := ai.State{Name: "walk@zombie", InMachine: true, Sets: map[string]any{"loopsync": true}, Selectors: []ai.Selector{{Kind: "animation_selector", Table: "walk", Rows: &two}}}
	whole := &aiGetOut{AI: "archetype_a", Files: files, States: []ai.State{{Name: "run@zombie", InTree: true}, walk},
		Functions: []ai.Function{{Name: "jump", Scripts: []string{"scripts/zm/_zm_ai_a.gsc"}, Loaded: &no}, {Name: "nobody", Loaded: &no},
			{Name: "played", Scripts: []string{"scripts/zm/gametypes/zclassic.gsc"}, Loaded: &yes}, {Name: "start", Scripts: []string{"scripts/zm/_zm_ai_a.gsc"}, Loaded: &no}}}
	followed := &aiGetOut{AI: "archetype_a", Files: files, States: []ai.State{walk},
		Tables: []ai.Table{{Name: "walk", Line: 1, Columns: []string{"_animation_alias"}, Rows: []ai.Row{{Line: 3, Cells: []string{"walk"}}, {Line: 4, Cells: []string{"stock"}}}}},
		Aliases: []ai.Alias{{Name: "stock", File: "zm_b.ai_am", Line: 1, Anims: []ai.XAnim{{Name: "a_stock", Stock: true}}},
			{Name: "walk", File: "zm_a.ai_am", Line: 1, Anims: []ai.XAnim{{Name: "a_walk", Type: "delta", Looping: true}}}}}
	c, _ := mcpClient(t)
	for state, want := range map[string]*aiGetOut{"": whole, "walk*": followed} {
		text, isErr := call(t, c, "ai_get", map[string]any{"ai": "archetype_a", "map": "zm_m", "state": state, "tools_path": root})
		var got *aiGetOut
		if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || !reflect.DeepEqual(got, want) {
			t.Errorf("ai_get %q: %v\n got %s\nwant %+v", state, err, text, want)
		}
		cmd := newAICmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"get", "--tools-path", root, "archetype_a", "--map", "zm_m", "--state", state})
		got = nil
		if err := cmd.Execute(); err != nil || json.Unmarshal([]byte(out.String()), &got) != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("ai get %q: %v\n%s", state, err, out.String())
		}
	}
	if out, err := aiGet(root, "archetype_a", "", ""); err != nil || out.Functions[0].Loaded != nil {
		t.Errorf("the stock files alone say nothing of a map: %v %+v", err, out)
	}
	if _, err := aiGet(root, "archetype_a", "", "fly*"); err == nil || !strings.Contains(err.Error(), `named "fly*"`) {
		t.Errorf("a state it hasn't: %v", err)
	}
}

func TestAIGetFindsTheFilesByName(t *testing.T) {
	root := aiRoot(t)
	files := func(name, mapName string) string {
		t.Helper()
		out, err := aiGet(root, name, mapName, "")
		if err != nil {
			return err.Error()
		}
		var said []string
		for _, f := range out.Files {
			if f.Missing {
				f.Path += " missing"
			}
			said = append(said, f.Path)
		}
		return strings.Join(said, " ")
	}
	const all = "share/raw/behavior/zm_a.ai_bt share/raw/animstatemachines/zm_a.ai_asm share/raw/animtables/zm_a.ai_ast share/raw/animtables/zm_a.ai_am"
	for _, c := range []struct{ name, mapName, want string }{
		{"zm_a", "", all},
		{"zm_a.ai_asm", "", all},
		{"zm_b", "", "share/raw/animtables/zm_b.ai_am"},
		{"other", "my_mod", "mods/my_mod/behavior/other.ai_bt"},
		{"other", "", `no aitype, no vehicle and no .ai_bt, .ai_asm, .ai_ast or .ai_am is named "other" (a map's own files need the map)`},
		{"archetype_a.ai_bt", "", `no aitype, no vehicle and no .ai_bt, .ai_asm, .ai_ast or .ai_am is named "archetype_a" (a map's own files need the map)`},
		{"archetype_gone", "", "animtables/gone.ai_ast missing"},
		{"archetype_none", "", `"archetype_none" names no AI file`},
		{"zm_a", "zm_gone", `no map and no mod is named "zm_gone" (usermaps/, mods/)`},
		{"zm_a", "../usermaps/zm_m", `map "../usermaps/zm_m": give its name alone`},
	} {
		if got := files(c.name, c.mapName); got != c.want {
			t.Errorf("%s in %q:\n got %s\nwant %s", c.name, c.mapName, got, c.want)
		}
	}
	if _, err := aiGet("", "zm_a", "", ""); err == nil || !strings.Contains(err.Error(), "TA_TOOLS_PATH") {
		t.Errorf("no install: %v", err)
	}
}

func TestAIGetStopsAtAHundredRows(t *testing.T) {
	table := func(n int) ai.Table { return ai.Table{Rows: make([]ai.Row, n)} }
	out := &aiGetOut{Tables: []ai.Table{table(60), table(60), table(1)}, Aliases: make([]ai.Alias, 103)}
	if more := cutRows(out); more != "24 more rows and aliases: name fewer states" || len(out.Tables[0].Rows) != 60 || len(out.Tables[1].Rows) != 40 || len(out.Tables[2].Rows) != 0 || len(out.Aliases) != 100 {
		t.Errorf("%q %+v", more, out)
	}
	if more := cutRows(&aiGetOut{Tables: []ai.Table{table(100)}, Aliases: make([]ai.Alias, 100)}); more != "" {
		t.Errorf("a hundred of each: %q", more)
	}
}
