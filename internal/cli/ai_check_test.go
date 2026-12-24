package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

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
		"share/raw/animtables/zm_odd.ai_am":           "a,a_walk,a_out\na,a_walk\n",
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
// follow the map's scripts; the command fails on an error, for a script.
func TestAICheckOnBothSurfaces(t *testing.T) {
	root := aiRoot(t)
	const own = "usermaps/zm_m/behavior/zm_a.ai_bt"
	want := &aiCheckOut{AI: "archetype_a", Errors: 1, Warnings: 2,
		Files: []string{own, "share/raw/animstatemachines/zm_a.ai_asm", "share/raw/animtables/zm_a.ai_ast", "share/raw/animtables/zm_a.ai_am", "share/raw/animtables/zm_b.ai_am"},
		Problems: []aiProblem{
			{"error", own, 1, `the ASMStateName "run@zombie" is no substate of the .ai_asm`},
			{"warning", own, 0, "no script registers what the tree calls, and an AI can stand still for it: nobody"},
			{"warning", own, 0, "scripts/zm/_zm_ai_a.gsc registers what the tree calls, and no script of zm_m is #using it, for which an AI can stand still: jump, start"},
		}}
	c, _ := mcpClient(t)
	text, isErr := call(t, c, "ai_check", map[string]any{"ai": "archetype_a", "map": "zm_m", "tools_path": root})
	var got *aiCheckOut
	if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || !reflect.DeepEqual(got, want) {
		t.Errorf("ai_check: %v\n got %s\nwant %+v", err, text, want)
	}

	run := func(args ...string) (string, error) {
		cmd := newAICmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"check", "--tools-path", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("archetype_a", "--map", "zm_m")
	got = nil
	if json.Unmarshal([]byte(out[:strings.LastIndex(out, "}\n")+2]), &got) != nil || !reflect.DeepEqual(got, want) || err == nil || err.Error() != `1 error(s) (see "problems")` {
		t.Errorf("ai check: %v\n%s", err, out)
	}
	if out, err := run("archetype_a"); err != nil || !strings.Contains(out, `"problems": []`) || !strings.Contains(out, "give the map") {
		t.Errorf("the stock files alone: %v\n%s", err, out)
	}
	if _, err := run("nobody"); err == nil {
		t.Error("an AI nobody has: no error")
	}
}

func TestAICheckFindsTheFilesByName(t *testing.T) {
	root := aiRoot(t)
	files := func(name, mapName string) string {
		t.Helper()
		out, err := aiCheck(root, name, mapName)
		if err != nil {
			return err.Error()
		}
		return strings.Join(append(out.Files, out.Notes...), " ")
	}
	const bt, asm, ast, am = "share/raw/behavior/zm_a.ai_bt", " share/raw/animstatemachines/zm_a.ai_asm", " share/raw/animtables/zm_a.ai_ast", " share/raw/animtables/zm_a.ai_am"
	const note = " give the map to check that its scripts register the functions the tree calls"
	for _, c := range []struct{ name, mapName, want string }{
		{"zm_a", "", bt + asm + ast + am + note},
		{"zm_a.ai_asm", "", bt + asm + ast + am + note},
		{"zm_b", "", "share/raw/animtables/zm_b.ai_am"},
		{"other", "my_mod", "mods/my_mod/behavior/other.ai_bt scripts/my/my_mod.gsc isn't there: which functions the tree calls and no script registers wasn't looked at"},
		{"other", "", `no aitype and no .ai_bt, .ai_asm, .ai_ast or .ai_am is named "other" (a map's own files need the map)`},
		{"archetype_a.ai_bt", "", `no aitype and no .ai_bt, .ai_asm, .ai_ast or .ai_am is named "archetype_a" (a map's own files need the map)`},
		{"archetype_gone", "", "a file that isn't there can be a map's own: give the map"},
		{"archetype_none", "", `the aitype "archetype_none" names no AI file`},
		{"zm_a", "zm_gone", `no map and no mod is named "zm_gone" (usermaps/, mods/)`},
		{"zm_a", "../usermaps/zm_m", `map "../usermaps/zm_m": give its name alone`},
	} {
		if got := files(c.name, c.mapName); got != c.want {
			t.Errorf("%s in %q:\n got %s\nwant %s", c.name, c.mapName, got, c.want)
		}
	}
	if _, err := aiCheck("", "zm_a", ""); err == nil || !strings.Contains(err.Error(), "TA_TOOLS_PATH") {
		t.Errorf("no install: %v", err)
	}
	out, err := aiCheck(root, "zm_odd", "")
	if err != nil || out.Errors != 1 || out.Warnings != 1 || !strings.HasSuffix(out.Problems[1].Problem, "find them: a_out") {
		t.Errorf("an anim commented out of the stock list isn't shipped: %v %+v", err, out)
	}
}

func TestAICheckStopsAtFortyProblems(t *testing.T) {
	root := aiRoot(t)
	if err := os.WriteFile(filepath.Join(root, "share/raw/animtables/zm_many.ai_am"), []byte(strings.Repeat("a\r\n", 21)), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := aiCheck(root, "zm_many", "") // 21 with no anim, 20 of them again
	if err != nil || out.Errors != 41 || len(out.Problems) != 40 || out.More != "1 more" {
		t.Errorf("%v %+v", err, out)
	}
}

// Treyarch's own AI files fit together: a rule that finds an error in one is
// wrong.
func TestStockAIsAreClean(t *testing.T) {
	root := os.Getenv("TA_TOOLS_PATH")
	if root == "" {
		t.Skip("set TA_TOOLS_PATH to check the install's stock AI files")
	}
	names := map[string]bool{}
	for _, dir := range []string{"behavior/*.ai_bt", "animstatemachines/*.ai_asm", "animtables/*.ai_a*"} {
		files, _ := filepath.Glob(filepath.Join(root, "share", "raw", filepath.FromSlash(dir)))
		for _, f := range files {
			names[filepath.Base(f)] = true
		}
	}
	gdts, _ := filepath.Glob(filepath.Join(root, "source_data", "*.gdt"))
	aitype := regexp.MustCompile(`"([^"]+)" \( "aitype\.gdf" \)`)
	w, err := workspace(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gdts {
		if !w.IsStock(g) {
			continue
		}
		b, err := os.ReadFile(g)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range aitype.FindAllSubmatch(b, -1) {
			names[string(m[1])] = true
		}
	}
	checked := 0
	for n := range names {
		out, err := aiCheck(root, n, "")
		if err != nil {
			if !strings.Contains(err.Error(), "names no AI file") {
				t.Errorf("%s: %v", n, err)
			}
			continue
		}
		checked++
		if out.Errors > 0 {
			t.Errorf("%s: %d errors, the first %+v", n, out.Errors, out.Problems[0])
		}
	}
	t.Logf("%d checked", checked)
	if checked < 200 {
		t.Errorf("only %d checked", checked)
	}
}
