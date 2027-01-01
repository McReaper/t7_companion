package ai

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// the files of an AI that fit together
var sound = map[string]string{
	"behavior/zm_a.ai_bt": `{
	"type": "selector",
	"children": [
		{"type": "action", "id": "walks", "ActionName": "walk", "ASMStateName": "Walk@zombie", "StartFunction": "startWalk", "UpdateFunction": ""},
		{"type": "condition_script", "id": "wasKilled", "scriptFunction": "isDead"}
	]
}
`,
	"animstatemachines/zm_a.ai_asm": `{
	"states": {
		"zombie": {
			"substates": {
				"walk": {"animation_selector": "Walk@Zombie", "loopsync": true, "transitions": {"idle@zombie": {"animation_selector": "turn@zombie"}}},
				"idle": {"animation_selector": "idle@zombie", "aim_selector": "aim@zombie"}
			}
		}
	}
}
`,
	"animtables/zm_a.ai_ast": `walk@zombie,,
_speed,_animation_alias,_animation_mocomp
WALK,Walk_1,mocomp_ours
*,walk_2,mocomp_stock
,,
idle@zombie
_animation_alias,_animation_mocomp
idle_1,mocomp_stock
,
turn@zombie
_animation_alias,_animation_mocomp
turn_1,mocomp_stock
,

aim@zombie
_aim_up_alias,_aim_table
aim_1,DEFAULT
`,
	"animtables/zm_a.ai_am": `#
walk_1,a_walk,a_walk_b
walk_2,void
idle_1,a_idle
turn_1,a_idle,
aim_1,a_aim
`,
	"animtables/ast_definitions.json": `{"definitions": [
	{"name": "_speed", "type": "enum", "possibleValues": ["WALK", "RUN"]},
	{"name": "_animation_alias", "type": "string", "alias": true},
	{"name": "_aim_up_alias", "type": "string", "alias": true},
	{"name": "_animation_alias_turn_l", "type": "string", "alias": true},
	{"name": "_blend", "type": "float"},
	{"name": "_aim_table", "type": "enum", "possibleValues": ["default", "cover"]},
	{"name": "_animation_mocomp", "type": "enum", "possibleValues": ["mocomp_stock"]}
]}`,
}

var set = Set{Tree: "zm_a.ai_bt", Machine: "zm_a.ai_asm", Selector: "zm_a.ai_ast", Mappings: []string{"zm_a.ai_am"}}

func anims(name string) XAnim {
	x := map[string]XAnim{
		"a_walk": {Type: "delta", Looping: true, LoopSync: true}, "a_walk_b": {Type: "delta3d", Looping: true, LoopSync: true}, "void": {Stock: true},
		"a_idle": {Type: "delta"}, "a_aim": {Type: "additive"}, "a_stock": {Stock: true},
	}[strings.ToLower(name)]
	x.Name = name
	return x
}

// install writes the sound files with CRLF, each changed by the pairs that name
// it: a path, an old text, a new one. An old text "" replaces the whole file, a
// new one "-" removes it.
func install(t *testing.T, changes ...string) Install {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{}
	for path, body := range sound {
		files[path] = body
	}
	for ; len(changes) > 0; changes = changes[3:] {
		path, old, now := changes[0], changes[1], changes[2]
		if old != "" && strings.Count(files[path], old) != 1 {
			t.Fatalf("%s has %q %d times", path, old, strings.Count(files[path], old))
		}
		if old == "" {
			files[path] = now
		} else {
			files[path] = strings.Replace(files[path], old, now, 1)
		}
	}
	for path, body := range files {
		if body == "-" {
			continue
		}
		write(t, filepath.Join(dir, path), strings.ReplaceAll(body, "\n", "\r\n"))
	}
	return Install{Dirs: []string{dir}, XAnim: anims}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, in Install, s Set) *AI {
	t.Helper()
	a, err := Read(in, s)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func rows(n int) *int { return &n }

func TestTheFilesAreReadAsOne(t *testing.T) {
	in := install(t)
	a := read(t, in, set)
	var files []File
	for _, f := range []string{"behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_ast", "animtables/zm_a.ai_am"} {
		files = append(files, File{Path: filepath.Join(in.Dirs[0], filepath.FromSlash(f))})
	}
	if !reflect.DeepEqual(a.Files, files) {
		t.Errorf("read %+v, want %+v", a.Files, files)
	}
	want := []State{
		{Name: "idle@zombie", InMachine: true, Selectors: []Selector{{Kind: "aim_selector", Table: "aim@zombie", Rows: rows(1)}, {Kind: "animation_selector", Table: "idle@zombie", Rows: rows(1)}}},
		{Name: "walk@zombie", InTree: true, InMachine: true, Sets: map[string]any{"loopsync": true},
			Selectors: []Selector{{Kind: "animation_selector", Table: "Walk@Zombie", Rows: rows(2)}, {Kind: "animation_selector", Table: "turn@zombie", To: "idle@zombie", Rows: rows(1)}}},
	}
	if !reflect.DeepEqual(a.States, want) {
		t.Errorf("states %+v\nwant %+v", a.States, want)
	}
	if want := []string{"isDead", "startWalk"}; !reflect.DeepEqual(a.Functions, want) {
		t.Errorf("functions %v, want %v", a.Functions, want)
	}
}

// A state followed gives its tables, each alias they name once, and the values
// its columns can hold.
func TestAStateIsFollowedToItsAnims(t *testing.T) {
	a := read(t, install(t), set)
	walk := a.Like("WALK@*")
	if len(walk) != 1 || len(a.Like("*")) != 2 || a.Like("walk") != nil {
		t.Fatalf("walk@* is %+v", walk)
	}
	tables, aliases, values := a.Follow(append(walk, walk...))
	if want := []Table{
		{"Walk@Zombie", 1, []string{"_speed", "_animation_alias", "_animation_mocomp"}, []Row{{3, []string{"WALK", "Walk_1", "mocomp_ours"}}, {4, []string{"*", "walk_2", "mocomp_stock"}}}},
		{"turn@zombie", 10, []string{"_animation_alias", "_animation_mocomp"}, []Row{{12, []string{"turn_1", "mocomp_stock"}}}},
	}; !reflect.DeepEqual(tables, want) {
		t.Errorf("tables %+v\nwant %+v", tables, want)
	}
	if want := []Alias{
		{"turn_1", "zm_a.ai_am", 5, []XAnim{{Name: "a_idle", Type: "delta"}}},
		{"walk_1", "zm_a.ai_am", 2, []XAnim{{Name: "a_walk", Type: "delta", Looping: true, LoopSync: true}, {Name: "a_walk_b", Type: "delta3d", Looping: true, LoopSync: true}}},
		{"walk_2", "zm_a.ai_am", 3, []XAnim{{Name: "void", Stock: true}}},
	}; !reflect.DeepEqual(aliases, want) {
		t.Errorf("aliases %+v\nwant %+v", aliases, want)
	}
	if want := map[string][]string{"_speed": {"WALK", "RUN"}}; !reflect.DeepEqual(values, want) {
		t.Errorf("values %v, want %v", values, want)
	}
}

// What one file names and the next doesn't hold is there, with nothing beside
// it: no verdict.
func TestANameTheNextFileLacksStandsAlone(t *testing.T) {
	const bt, asm, ast, am = "behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_ast", "animtables/zm_a.ai_am"
	a := read(t, install(t, bt, "Walk@zombie", "Run@zombie", asm, `"idle@zombie", "aim`, `"idle2@zombie", "aim`, ast, "\nidle_1", "\nidle_9", am, "turn_1,a_idle,", "turn_1,gone,a_stock\nTURN_1"), set)
	run, idle := a.Like("run@*"), a.Like("idle@*")
	if !reflect.DeepEqual(run, []State{{Name: "Run@zombie", InTree: true}}) || a.Like("walk@*")[0].InTree {
		t.Errorf("a state the machine lacks: %+v", a.States)
	}
	if got := idle[0].Selectors[1]; got.Table != "idle2@zombie" || got.Rows != nil {
		t.Errorf("a table the .ai_ast lacks: %+v", got)
	}
	_, aliases, _ := a.Follow([]State{{Selectors: []Selector{{Table: "idle@zombie"}, {Table: "turn@zombie"}}}})
	want := []Alias{{Name: "idle_9"}, {"turn_1", "zm_a.ai_am", 5, []XAnim{{Name: "gone"}, {Name: "a_stock", Stock: true}}}, {"TURN_1", "zm_a.ai_am", 6, nil}}
	if !reflect.DeepEqual(aliases, want) {
		t.Errorf("aliases %+v\nwant %+v", aliases, want)
	}
}

func TestAFileSaysWhatIsOddOfIt(t *testing.T) {
	const bt, asm, am = "behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_am"
	in := install(t, am, "", "-", bt, "\t]\n}\n", "", asm, "", "[]")
	write(t, filepath.Join(in.Dirs[0], "animtables", "zm_a.ai_ast"), "a\nb\r\nc\n")
	a := read(t, in, set)
	if f := a.Files; f[0].Error != "line 6: unexpected end of JSON input" || !strings.HasPrefix(f[1].Error, "json: cannot unmarshal array") || f[2].LF != 2 || f[2].Missing ||
		!reflect.DeepEqual(f[3], File{Path: am, Missing: true}) {
		t.Errorf("%+v", f)
	}
	if a.States != nil || a.Functions != nil {
		t.Errorf("no file to read them in: %+v", a)
	}
}

// The map's copy of a file wins, and a set can name only some of the files.
func TestTheFirstFolderWins(t *testing.T) {
	in := install(t)
	own := t.TempDir()
	write(t, filepath.Join(own, "behavior", "zm_a.ai_bt"), `{"ASMStateName": "x"}`)
	in.Dirs = append([]string{own}, in.Dirs...)
	if a := read(t, in, Set{Tree: "zm_a.ai_bt"}); !reflect.DeepEqual(a.States, []State{{Name: "x", InTree: true}}) || len(a.Files) != 1 {
		t.Errorf("%+v", a)
	}
}

func TestAFileThatCantBeReadIsSaid(t *testing.T) {
	for _, path := range []string{"behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_ast", "animtables/zm_a.ai_am", "animtables/ast_definitions.json"} {
		in := install(t, path, "", "-")
		if err := os.MkdirAll(filepath.Join(in.Dirs[0], path), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(in, set); err == nil {
			t.Errorf("%s is a folder: no error", path)
		}
	}
	in := install(t, "animtables/ast_definitions.json", "", "{")
	if _, err := Read(in, set); err == nil || !strings.Contains(err.Error(), "ast_definitions.json") {
		t.Errorf("ast_definitions.json cut short: %v", err)
	}
	in = install(t, "animtables/ast_definitions.json", "", "-")
	read(t, in, set)
	in.Dirs[0] += "\x00"
	if _, err := Read(in, set); err == nil {
		t.Error("a folder no system can name: no error")
	}
	if _, err := Read(in, Set{}); err == nil {
		t.Error("ast_definitions.json in it: no error")
	}
}
