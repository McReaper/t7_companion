package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/McReaper/t7_companion/internal/ai"
)

// Both surfaces name what the map's copy of a file asks and the stock ones
// don't hold, and the functions none of its scripts registers.
func TestAICheckOnBothSurfaces(t *testing.T) {
	root := aiRoot(t)
	const tree, machine = "usermaps/zm_m/behavior/zm_a.ai_bt", "share/raw/animstatemachines/zm_a.ai_asm"
	want := &aiCheckOut{AI: "archetype_a", LookedIn: []string{"usermaps/zm_m", "share/raw"},
		Files:  []string{tree, machine, "share/raw/animtables/zm_a.ai_ast", "share/raw/animtables/zm_a.ai_am", "share/raw/animtables/zm_b.ai_am"},
		Errors: 10, Notes: 4}
	want.Findings = []ai.Finding{
		{Level: ai.Error, File: tree, Line: 1, Found: `the node "" plays "run@zombie", which is no substate@state of the .ai_asm`},
		{Level: ai.Error, File: tree, Line: 1, Found: `the action "" has no ActionName`},
		{Level: ai.Error, File: tree, Line: 1, Found: `the action "" has no ActionName`},
		{Level: ai.Error, File: tree, Line: 2, Found: `the action "" has no ActionName`},
		{Level: ai.Error, File: tree, Line: 2, Found: `the action "" has no ActionName`},
		{Level: ai.Error, File: machine, Line: 1, Found: `walk@zombie: its animation_selector "walk" (line 1 of the .ai_ast) has no _animation_mocomp column`},
		{Level: ai.Error, File: machine, Line: 1, Found: `walk@zombie: its animation_selector "walk" needs anims with loopsync set, not a_walk (zm_a.ai_am:1)`},
		{Level: ai.Error, File: "share/raw/animtables/zm_a.ai_ast", Line: 4, Found: `the alias "stock" (_animation_alias) isn't in zm_a.ai_am, the first mapping table`},
		{Level: ai.Error, File: "share/raw/animtables/zm_b.ai_am", Line: 1, Found: `the alias "stock" isn't in zm_a.ai_am, the first mapping table, whose aliases are all this one can replace`},
		{Level: ai.Error, File: "share/raw/animtables/zm_b.ai_am", Line: 1, Found: "1 xanim is in a stock list but no GDT, and the linker can't tell that a state may play one: a_stock (line 1)"},
		{Level: ai.Note, File: tree, Line: 1, Found: `the action "" has 3 children, and no stock one more than 0`},
		{Level: ai.Note, File: tree, Line: 2, Found: `the tree calls "jump", which scripts/zm/_zm_ai_a.gsc registers, and no script of zm_m is #using it`},
		{Level: ai.Note, File: tree, Line: 1, Found: `the tree calls "nobody", which no script registers`},
		{Level: ai.Note, File: tree, Line: 1, Found: `the tree calls "start", which scripts/zm/_zm_ai_a.gsc registers, and no script of zm_m is #using it`},
	}
	c, _ := mcpClient(t)
	text, isErr := call(t, c, "ai_check", map[string]any{"ai": "archetype_a", "map": "zm_m", "tools_path": root})
	var got *aiCheckOut
	if err := json.Unmarshal([]byte(text), &got); err != nil || isErr || !reflect.DeepEqual(got, want) {
		t.Errorf("ai_check: %v\n got %s\nwant %+v", err, text, want)
	}
	cmd := newAICmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"check", "--tools-path", root, "archetype_a", "--map", "zm_m"})
	got = nil
	err := cmd.Execute()
	if err == nil || !strings.HasPrefix(err.Error(), "10 error(s)") {
		t.Errorf("an error the linker refuses fails the command: %v", err)
	}
	if text, _, _ := strings.Cut(out.String(), "\nError: "); json.NewDecoder(strings.NewReader(text)).Decode(&got) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ai check:\n%s", out.String())
	}
}

// With no error the command succeeds, and with no map it says what that leaves out.
func TestAICheckWithNothingToSay(t *testing.T) {
	root := aiRoot(t)
	cmd := newAICmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"check", "--tools-path", root, "other", "--map", "my_mod"})
	if err := cmd.Execute(); err == nil || !strings.Contains(out.String(), `"errors": 1`) {
		t.Errorf("an empty tree is an action with no name: %v %s", err, out.String())
	}
	got, err := aiCheck(root, "zm_b", "")
	if want := (&aiCheckOut{AI: "zm_b", LookedIn: []string{"share/raw"}, Files: []string{"share/raw/animtables/zm_b.ai_am"}, Findings: []ai.Finding{},
		Unseen: []string{"with no map: the functions the tree calls, and which stock lists its zone takes as there (any counts here)"}}); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v %+v", err, got)
	}
	if _, err := aiCheck(root, "nope", ""); err == nil {
		t.Error("no such AI: no error")
	}
}

// For a map, an xanim is the game's only when a list its zone ignores names it.
func TestAStockListCountsWhenTheZoneReadsIt(t *testing.T) {
	root := aiRoot(t)
	write := func(path, body string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	errors := func() int {
		t.Helper()
		out, err := aiCheck(root, "zm_b", "zm_m")
		if err != nil {
			t.Fatal(err)
		}
		return out.Errors
	}
	write("usermaps/zm_m/zone_source/zm_m.zone", ">class,zm_level\n")
	write("share/zone_source/zm_level.class", "ignore,zm_y\nignore,zm_gone\nignore_missing_shipped,zm_z\n")
	write("zone_source/all/assetlist/zm_y.csv", "xanim,other\n//xanim,a_stock\n")
	write("zone_source/all/assetlist/zm_z.csv", "xmodel,a_stock\n")
	if n := errors(); n != 1 {
		t.Errorf("only zm_x.csv, which the zone doesn't read, names a_stock: %d errors", n)
	}
	write("zone_source/all/assetlist/zm_z.csv", "xanim,a_stock\n")
	if n := errors(); n != 0 {
		t.Errorf("zm_z.csv names a_stock: %d errors", n)
	}
	if err := os.Remove(filepath.Join(root, "share", "zone_source", "zm_level.class")); err != nil {
		t.Fatal(err)
	}
	if _, err := aiCheck(root, "zm_b", "zm_m"); err == nil {
		t.Error("a class that isn't there: no error")
	}
}

func TestAICheckStopsAtFortyFindings(t *testing.T) {
	root := aiRoot(t)
	for n, want := range map[int]string{40: "", 42: "2 more"} {
		tree := "{\"type\": \"selector\", \"children\": [" + strings.TrimSuffix(strings.Repeat("{\"type\": \"action\"},", n), ",") + "]}"
		if err := os.WriteFile(filepath.Join(root, "mods", "my_mod", "behavior", "other.ai_bt"), []byte(tree), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := aiCheck(root, "other", "my_mod")
		if err != nil || out.Errors != n || len(out.Findings) != 40 || out.More != want {
			t.Errorf("%d: %v %d errors, %d findings, %q", n, err, out.Errors, len(out.Findings), out.More)
		}
	}
}

// A vehicle names its files as an aitype does, but for the tree it hasn't.
func TestAICheckOnAVehicle(t *testing.T) {
	root := aiRoot(t)
	gdt := "{\n\t\"my_drone\" ( \"vehicle.gdf\" )\n\t{\n\t\t\"animMappingTableName\" \"zm_b.ai_am\"\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(root, "source_data", "drone.gdt"), []byte(gdt), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := aiCheck(root, "my_drone", "")
	if err != nil || len(out.Files) != 1 || len(out.Findings) != 0 {
		t.Errorf("%v %+v", err, out)
	}
}
