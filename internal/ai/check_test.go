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
		{"type": "action", "ASMStateName": "Walk@zombie", "StartFunction": "startWalk", "UpdateFunction": ""},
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
*,walk_2,
,,
idle@zombie
_animation_alias
idle_1

turn@zombie
_animation_alias
turn_1

aim@zombie
_aim_alias,_other
aim_1,no_alias
`,
	"animtables/zm_a.ai_am": `# comment,x
walk_1,a_walk,a_walk_b
walk_2,void
idle_1,a_idle
turn_1,a_idle,
aim_1,a_aim
,
`,
	"animtables/ast_definitions.json": `{"definitions": [
	{"name": "_speed", "type": "enum", "possibleValues": ["WALK", "RUN"]},
	{"name": "_animation_alias", "type": "string"},
	{"name": "_animation_mocomp", "type": "enum", "possibleValues": ["mocomp_stock"]}
]}`,
}

var set = Set{Tree: "zm_a.ai_bt", Machine: "zm_a.ai_asm", Selector: "zm_a.ai_ast", Mappings: []string{"zm_a.ai_am"}}

func anims(name string) XAnim {
	return map[string]XAnim{
		"a_walk": {Type: "delta", Looping: true}, "a_walk_b": {Type: "delta3d", Looping: true}, "void": {Type: "relative"},
		"a_idle": {Type: "delta"}, "a_aim": {Type: "additive"}, "a_stock": {Stock: true},
	}[strings.ToLower(name)]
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

// said is what a check says, each problem as "E file:line text".
func said(t *testing.T, in Install, s Set) []string {
	t.Helper()
	r, err := Check(in, s)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range r.Problems {
		level, line := "W ", ""
		if p.Error {
			level = "E "
		}
		if p.Line > 0 {
			line = ":" + string(rune('0'+p.Line/10)) + string(rune('0'+p.Line%10))
		}
		name := ""
		if p.File != "" {
			name = strings.TrimPrefix(filepath.Ext(p.File), ".ai_")
		}
		out = append(out, level+name+line+" "+p.Text)
	}
	return out
}

func TestFilesThatFitTogetherAreClean(t *testing.T) {
	in := install(t)
	r, err := Check(in, set)
	if err != nil || len(r.Problems) > 0 {
		t.Fatalf("%v %+v", err, r)
	}
	want := []string{"behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_ast", "animtables/zm_a.ai_am"}
	for i, f := range want {
		want[i] = filepath.Join(in.Dirs[0], filepath.FromSlash(f))
	}
	if !reflect.DeepEqual(r.Files, want) {
		t.Errorf("read %v, want %v", r.Files, want)
	}
}

func TestEachBrokenLinkIsNamed(t *testing.T) {
	const bt, asm, ast, am = "behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_ast", "animtables/zm_a.ai_am"
	for name, c := range map[string]struct {
		change []string
		want   []string
	}{
		"a substate the machine lacks": {[]string{bt, "Walk@zombie", "run@zombie"},
			[]string{`E bt:04 the ASMStateName "run@zombie" is no substate of the .ai_asm`}},
		"a table the selectors lack": {[]string{asm, `"idle@zombie", "aim`, `"idle2@zombie", "aim`},
			[]string{`E asm:06 idle@zombie: its animation_selector "idle2@zombie" is no table of the .ai_ast`}},
		"a table only a transition names": {[]string{asm, `turn@zombie`, `turn2@zombie`},
			[]string{`E asm:05 walk@zombie: its animation_selector "turn2@zombie" is no table of the .ai_ast`}},
		"an aim table": {[]string{asm, `aim@zombie`, `aim2@zombie`},
			[]string{`E asm:06 idle@zombie: its aim_selector "aim2@zombie" is no table of the .ai_ast`}},
		"an alias the mapping lacks": {[]string{ast, "\nidle_1", "\nidle_9"},
			[]string{`E ast:08 the alias "idle_9" (_animation_alias) is in no mapping table`}},
		"an aim alias": {[]string{ast, "aim_1", "aim_9"},
			[]string{`E ast:16 the alias "aim_9" (_aim_alias) is in no mapping table`}},
		"an alias twice": {[]string{am, "aim_1,", "IDLE_1,a_idle\naim_1,"},
			[]string{`E am:06 the alias "IDLE_1" is there twice`}},
		"an alias with no anim": {[]string{am, "a_aim", ""},
			[]string{`E am:06 the alias "aim_1" has no anim`}},
		"an anim of the wrong type": {[]string{am, "idle_1,a_idle", "idle_1,a_idle,a_aim"},
			[]string{`E asm:06 idle@zombie: its animation_selector needs anims whose type is delta or delta3d, not a_aim`}},
		"an anim that doesn't loop": {[]string{am, "a_walk_b", "a_idle,A_idle"},
			[]string{`E asm:05 walk@zombie: loopsync needs looping anims, not A_idle, a_idle`}},
		"anims from nowhere": {[]string{am, "walk_2,void", "walk_2,gone,void,gone,a_stock"},
			[]string{`W am 1 xanim in no GDT and in no stock list, so the linker won't find them: gone`}},
		"two of them": {[]string{am, "walk_2,void", "walk_2,gone,lost"},
			[]string{`W am 2 xanims in no GDT and in no stock list, so the linker won't find them: gone, lost`}},
		"a name with an escape": {[]string{bt, "Walk@zombie", `a\/b@zombie`},
			[]string{`E bt the ASMStateName "a/b@zombie" is no substate of the .ai_asm`}},
		"a value never matched": {[]string{ast, "WALK,", "WALKING,"},
			[]string{`W ast:03 _speed is never "WALKING" (ast_definitions.json lists its values), so the row is never picked`}},
		"a value in lower case": {[]string{ast, "WALK,", "walk,"}, nil},
		"no list of values":     {[]string{"animtables/ast_definitions.json", "", "-", ast, "WALK,", "WALKING,"}, nil},
		"a tree cut short": {[]string{bt, "\t]\n}\n", ""},
			[]string{`E bt:06 not JSON: unexpected end of JSON input`}},
		"a machine with a comma too many": {[]string{asm, `"aim@zombie"}`, `"aim@zombie"},`, bt, "Walk@zombie", "unknown"},
			[]string{`E asm:07 not JSON: invalid character '}' looking for beginning of object key string`}},
		"a list for a tree": {[]string{bt, "", "[]"},
			[]string{`E bt not JSON: json: cannot unmarshal array into Go value of type map[string]interface {}`}},
		"a mapping that isn't there": {[]string{am, "", "-"}, []string{`E  animtables/zm_a.ai_am isn't there`}},
		"a missing file comes before what is in the others": {[]string{am, "", "-", bt, "Walk@", "gone@"},
			[]string{`E  animtables/zm_a.ai_am isn't there`, `E bt:04 the ASMStateName "gone@zombie" is no substate of the .ai_asm`}},
		"no machine":        {[]string{asm, "", "-"}, []string{`E  animstatemachines/zm_a.ai_asm isn't there`}},
		"no selector table": {[]string{ast, "", "-"}, []string{`E  animtables/zm_a.ai_ast isn't there`}},
		"errors come first, then by file and line": {[]string{am, "a_aim", "gone", ast, "WALK,Walk_1", "NEVER,lost", ast, "*,walk_2", "*,lost", bt, "Walk@", "gone@"},
			[]string{`E bt:04 the ASMStateName "gone@zombie" is no substate of the .ai_asm`, `E ast:03 the alias "lost" (_animation_alias) is in no mapping table`,
				`E ast:04 the alias "lost" (_animation_alias) is in no mapping table`,
				`W ast:03 _speed is never "NEVER" (ast_definitions.json lists its values), so the row is never picked`,
				`W am 1 xanim in no GDT and in no stock list, so the linker won't find them: gone`}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := said(t, install(t, c.change...), set); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

// An alias can be in any of the aitype's tables; only one said twice in the
// same table is a duplicate.
func TestAnAliasIsInAnyMappingTable(t *testing.T) {
	in := install(t, "animtables/zm_a.ai_am", "aim_1,a_aim\n", "")
	write(t, filepath.Join(in.Dirs[0], "animtables", "more.ai_am"), "aim_1,a_aim\r\nidle_1,a_aim\r\n")
	two := set
	two.Mappings = []string{"zm_a.ai_am", "more.ai_am"}
	if got := said(t, in, two); got != nil {
		t.Errorf("got %q", got)
	}
	if got := said(t, in, set); len(got) != 1 || !strings.Contains(got[0], `"aim_1"`) {
		t.Errorf("the first table alone: %q", got)
	}
	none := set
	none.Mappings = nil
	if got := said(t, in, none); got != nil {
		t.Errorf("no table to look in: %q", got)
	}
}

func TestLinesEndingInLFAreAnError(t *testing.T) {
	in := install(t)
	write(t, filepath.Join(in.Dirs[0], "animtables", "zm_a.ai_am"), "walk_1,a_walk\nwalk_2,void\r\nidle_1,a_idle\nturn_1,a_idle\r\naim_1,a_aim")
	want := []string{"E am 2 lines end in LF alone, and the linker asserts on them (q_string.cpp:455): save the file with CRLF"}
	if got := said(t, in, set); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The map's copy of a file wins, and a set can name only some of the files.
func TestTheFirstFolderWins(t *testing.T) {
	in := install(t)
	own := t.TempDir()
	write(t, filepath.Join(own, "behavior", "zm_a.ai_bt"), `{"ASMStateName": "x"}`)
	in.Dirs = append([]string{own}, in.Dirs...)
	if got := said(t, in, set); len(got) != 1 || !strings.HasPrefix(got[0], `E bt:01 the ASMStateName "x"`) {
		t.Errorf("got %q", got)
	}
	if got := said(t, in, Set{Tree: "zm_a.ai_bt"}); got != nil {
		t.Errorf("a tree alone: %q", got)
	}
}

func TestAFileThatCantBeReadIsSaid(t *testing.T) {
	for _, path := range []string{"behavior/zm_a.ai_bt", "animstatemachines/zm_a.ai_asm", "animtables/zm_a.ai_ast", "animtables/zm_a.ai_am", "animtables/ast_definitions.json"} {
		in := install(t, path, "", "-")
		if err := os.MkdirAll(filepath.Join(in.Dirs[0], path), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := Check(in, set); err == nil {
			t.Errorf("%s is a folder: no error", path)
		}
	}
	in := install(t, "animtables/ast_definitions.json", "", "{")
	if _, err := Check(in, set); err == nil || !strings.Contains(err.Error(), "ast_definitions.json") {
		t.Errorf("ast_definitions.json cut short: %v", err)
	}
	in = install(t)
	in.Dirs[0] += "\x00"
	if _, err := Check(in, set); err == nil {
		t.Error("a folder no system can name: no error")
	}
	if _, err := Check(in, Set{Selector: "a"}); err == nil {
		t.Error("the selector table alone: no error")
	}
}

func TestFewNamesTheFirst(t *testing.T) {
	if got := Few(strings.Split("abcdefgh", "")); got != "a, b, c, d, e, f, g, h" {
		t.Error(got)
	}
	if got := Few(strings.Split("abcdefghij", "")); got != "a, b, c, d, e, f, g, h and 2 more" {
		t.Error(got)
	}
}
