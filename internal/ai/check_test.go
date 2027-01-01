package ai

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	bt  = "behavior/zm_a.ai_bt"
	asm = "animstatemachines/zm_a.ai_asm"
	ast = "animtables/zm_a.ai_ast"
	am  = "animtables/zm_a.ai_am"
	am2 = "animtables/zm_b.ai_am"
)

// said are the findings of a check, one line each: "error zm_a.ai_bt:5 …".
func said(c Checked) []string {
	out := []string{}
	for _, f := range c.Findings {
		out = append(out, fmt.Sprintf("%s %s:%d %s", f.Level, filepath.Base(f.File), f.Line, f.Found))
	}
	return out
}

func TestFilesThatFitTogetherGiveNothing(t *testing.T) {
	c := read(t, install(t), set).Check()
	if got := said(c); len(got) > 0 {
		t.Errorf("%s", strings.Join(got, "\n"))
	}
	if c.Motion != nil {
		t.Errorf("no state asks for motion: %v", c.Motion)
	}
}

// Each rule, on the sound files with one thing changed.
func TestWhatTheFilesDontHoldIsFound(t *testing.T) {
	two := set
	two.Mappings = []string{"zm_a.ai_am", "zm_b.ai_am", "zm_b.ai_am"}
	for name, c := range map[string]struct {
		set     Set
		changes []string
		want    []string
	}{
		"missing files": {set, []string{bt, "", "-", asm, "", "-", ast, "", "-", am, "", "-"}, []string{
			"error zm_a.ai_bt:0 the file isn't there", "error zm_a.ai_asm:0 the file isn't there", "error zm_a.ai_ast:0 the file isn't there", "error zm_a.ai_am:0 the file isn't there"}},
		"not JSON": {set, []string{bt, "\t]\n}\n", ""}, []string{"error zm_a.ai_bt:0 not JSON: line 6: unexpected end of JSON input"}},
		"a mark at the start": {set, []string{bt, "", "\ufeff" + sound[bt], am, "", "\ufeff" + sound[am]}, []string{
			"error zm_a.ai_bt:1 the file starts with a UTF-8 byte order mark, which the linker reads as text", "error zm_a.ai_am:1 the file starts with a UTF-8 byte order mark, which the linker reads as text"}},

		"alias twice": {set, []string{am, "walk_2,void\n", "walk_2,void\nWALK_1,void\n"}, []string{`error zm_a.ai_am:4 the alias "WALK_1" is already on line 2`}},
		"alias empty": {set, []string{am, "walk_2,void\n", "walk_2,void\nmore,,\n"}, []string{`error zm_a.ai_am:4 the alias "more" has no xanim`}},
		"xanims nowhere": {set, []string{am, "walk_2,void\n", "walk_2,void,gone\nmore,a_gone,GONE\n"}, []string{
			"error zm_a.ai_am:3 2 xanims are in no GDT and no stock list that counts: gone (line 3), a_gone (line 4)"}},
		"empty line":       {set, []string{am, "walk_2,void\n", "walk_2,void\n\n"}, []string{"error zm_a.ai_am:4 an empty line, which the linker reads as an xanim's name"}},
		"comment":          {set, []string{am, "walk_2,void\n", "walk_2,void\n#old,void\n"}, []string{"error zm_a.ai_am:4 the line doesn't start with an alias, so the linker takes its next name for one; no comment goes here"}},
		"nameless entry":   {set, []string{am, "walk_2,void\n", "walk_2,void\n,void\n"}, []string{"error zm_a.ai_am:4 the line doesn't start with an alias, so the linker takes its next name for one; no comment goes here"}},
		"space in mapping": {set, []string{am, "walk_2,void\n", "walk_2, void\n"}, []string{`error zm_a.ai_am:3 " void" has a space around it, which the linker takes as part of the name`}},
		"second table adds": {two, []string{am2, "", "#\nwalk_1,a_walk\nnew,a_walk\n"}, []string{
			`error zm_b.ai_am:3 the alias "new" isn't in zm_a.ai_am, the first mapping table, whose aliases are all this one can replace`}},
		"alias in the second table alone": {two, []string{am, "idle_1,a_idle\n", "", am2, "", "#\nidle_1,a_idle\n"}, []string{
			`error zm_a.ai_ast:8 the alias "idle_1" (_animation_alias) isn't in zm_a.ai_am, the first mapping table`,
			`error zm_b.ai_am:2 the alias "idle_1" isn't in zm_a.ai_am, the first mapping table, whose aliases are all this one can replace`}},

		"alias nowhere":     {set, []string{ast, "\nidle_1", "\nidle_9"}, []string{`error zm_a.ai_ast:8 the alias "idle_9" (_animation_alias) isn't in zm_a.ai_am, the first mapping table`}},
		"row with no alias": {set, []string{ast, "\nidle_1,", "\n,"}, []string{"error zm_a.ai_ast:8 no alias in the column _animation_alias"}},
		"table with no row": {set, []string{ast, "\nidle_1,mocomp_stock", ""}, []string{`error zm_a.ai_ast:6 the table "idle@zombie" has no rows`}},
		"no alias column":   {set, []string{ast, "_aim_up_alias,_aim_table\naim_1,DEFAULT", "_aim_table\nDEFAULT"}, []string{`error zm_a.ai_ast:15 the table "aim@zombie" has no alias column`}},
		"no mocomp column": {set, []string{ast, "_animation_alias,_animation_mocomp\nturn_1,mocomp_stock", "_animation_alias\nturn_1"}, []string{
			`error zm_a.ai_asm:5 walk@zombie>idle@zombie: its animation_selector "turn@zombie" (line 10 of the .ai_ast) has no _animation_mocomp column`}},
		"table twice": {set, []string{ast, "\n\naim@zombie", "\nIdle@zombie\n_animation_alias,_animation_mocomp\nidle_1,mocomp_stock\n,\naim@zombie"}, []string{`note zm_a.ai_ast:14 the table "Idle@zombie" is already on line 6`}},
		"table ended by nothing": {set, []string{ast, "turn_1,mocomp_stock\n,", "turn_1,mocomp_stock"}, []string{
			`error zm_a.ai_ast:13 an empty line inside the table "turn@zombie": only a line with a comma alone ends a table, so the linker reads on`}},
		"space in selector": {set, []string{ast, "\nturn@zombie", "\n turn@zombie", ast, "idle_1,", "idle_1\t,"}, []string{
			`error zm_a.ai_ast:8 "idle_1\t" has a space around it, which the linker takes as part of the name`,
			`error zm_a.ai_ast:10 " turn@zombie" has a space around it, which the linker takes as part of the name`}},
		"odd cells": {set, []string{ast, "\nWALK,", "\nCRAWL,", ast, "_aim_up_alias,_aim_table\naim_1,DEFAULT", "_aim_up_alias,_aim_table,_blend,_mine\naim_1,DEFAULT,fast"}, []string{
			`note zm_a.ai_ast:3 _speed is "CRAWL", which ast_definitions.json doesn't list: WALK, RUN`,
			`note zm_a.ai_ast:16 the column "_mine" isn't in ast_definitions.json`,
			"note zm_a.ai_ast:17 _blend is \"fast\", and ast_definitions.json makes it a number (float)",
			"note zm_a.ai_ast:17 the row has 3 cells, its table 4 columns"}},

		"no selector":    {set, []string{asm, `"idle": {"animation_selector": "idle@zombie", `, `"idle": {`}, []string{"error zm_a.ai_asm:6 idle@zombie: no animation_selector"}},
		"selector gone":  {set, []string{asm, `"aim@zombie"`, `"aims@zombie"`}, []string{`error zm_a.ai_asm:6 idle@zombie: its aim_selector "aims@zombie" is no table of the .ai_ast`}},
		"decorator gone": {set, []string{asm, `"aim_selector"`, `"transition_decorator": "gone", "aim_selector"`}, []string{`error zm_a.ai_asm:6 idle@zombie: its transition_decorator "gone" is no table of the .ai_ast`}},
		"transition": {set, []string{asm, `{"idle@zombie": {"animation_selector": "turn@zombie"}}`, "{\n" +
			`"zombie": {"animation_selector": "turn@zombie"}, "fly@Zombie": {"animation_selector": "turn@zombie"},` + "\n" + `"idle": {}}`}, []string{
			`error zm_a.ai_asm:7 walk@zombie: a transition goes to "idle", which is no state and no substate@state`,
			"error zm_a.ai_asm:7 walk@zombie>idle: no animation_selector",
			`note zm_a.ai_asm:6 walk@zombie: a transition goes to "fly@Zombie", a substate the state doesn't have`}},
		"odd keys": {set, []string{asm, `"aim_selector"`, `"terminal": 1, "asm_client_notify": false, "mine": true, "aim_selector"`}, []string{
			"error zm_a.ai_asm:6 idle@zombie: terminal is 1, neither true nor false: the linker asserts", "error zm_a.ai_asm:6 idle@zombie: asm_client_notify is false, not text: the linker asserts", `note zm_a.ai_asm:6 idle@zombie: "mine" is a key no stock state machine has`}},
		"wrong types": {set, []string{am, "idle_1,a_idle", "idle_1,a_aim,a_idle,A_AIM", am, "aim_1,a_aim", "aim_1,a_idle"}, []string{
			`error zm_a.ai_asm:6 idle@zombie: its aim_selector "aim@zombie" needs additive anims, not a_idle (zm_a.ai_am:6)`,
			`error zm_a.ai_asm:6 idle@zombie: its animation_selector "idle@zombie" needs delta anims, not a_aim (zm_a.ai_am:4)`}},
		"can't loop": {set, []string{asm, `"aim_selector"`, `"cleanloop": "TRUE", "delta_requires_translation": true, "aim_selector"`, am, "walk_2,void", "walk_2,a_idle"}, []string{
			`error zm_a.ai_asm:5 walk@zombie: its animation_selector "Walk@Zombie" needs anims with looping set, not a_idle (zm_a.ai_am:3)`,
			`error zm_a.ai_asm:5 walk@zombie: its animation_selector "Walk@Zombie" needs anims with loopsync set, not a_idle (zm_a.ai_am:3)`,
			`error zm_a.ai_asm:6 idle@zombie: its animation_selector "idle@zombie" needs anims with looping set, not a_idle (zm_a.ai_am:4)`}},
		"mustn't loop": {set, []string{am, "idle_1,a_idle", "idle_1,a_walk", am, "turn_1,a_idle", "turn_1,a_walk"}, []string{
			`error zm_a.ai_asm:5 walk@zombie>idle@zombie: its animation_selector "turn@zombie" needs anims with looping and loopsync not set, not a_walk (zm_a.ai_am:5)`,
			`error zm_a.ai_asm:6 idle@zombie: its animation_selector "idle@zombie" needs anims with looping and loopsync not set, not a_walk (zm_a.ai_am:4)`}},
		"an aim loops with its state": {set, []string{asm, `"aim_selector"`, `"loopsync": true, "aim_selector"`, am, "idle_1,a_idle", "idle_1,a_walk"}, []string{
			`error zm_a.ai_asm:6 idle@zombie: its aim_selector "aim@zombie" needs anims with looping set, not a_aim (zm_a.ai_am:6)`}},
		"a shot never loops":       {set, []string{asm, `"aim_selector"`, `"loopsync": true, "shoot_selector"`, am, "idle_1,a_idle", "idle_1,a_walk"}, nil},
		"a column nobody looks at": {set, []string{ast, "_animation_alias,_animation_mocomp\nidle_1,", "_animation_alias_turn_l,_animation_mocomp\naim_1,"}, nil},
		"no GDT says what it is": {set, []string{am, "idle_1,a_idle", "idle_1,a_stock"}, []string{
			"error zm_a.ai_am:4 1 xanim is in a stock list but no GDT, and the linker can't tell that a state may play one: a_stock (line 4)"}},
		"no aim table": {set, []string{ast, "_aim_table\naim_1,DEFAULT", "_speed\naim_1,RUN"}, []string{
			`error zm_a.ai_asm:6 idle@zombie: its aim_selector "aim@zombie" (line 15 of the .ai_ast) has no _aim_table column: the linker stops on "No valid aim table entry"`}},
		"an aim table nobody knows": {set, []string{ast, "aim_1,DEFAULT", "aim_1,*"}, []string{
			`error zm_a.ai_ast:17 _aim_table is "*", and idle@zombie aims with this table: the linker stops on "No valid aim table entry"`}},

		"the case of a key": {set, []string{asm, `"aim_selector": "aim@zombie"`, `"AIM_Selector": "gone", "LoopSync": "true"`, bt, `"ASMStateName": "Walk@zombie"`, `"asmstatename": "Run@zombie"`,
			bt, `"type": "condition_script"`, `"Type": "Condition_Script"`, bt, `"scriptFunction"`, `"scriptfunction"`, ast, "_speed,_animation_alias,", "_Speed,_Animation_Alias,", ast, "turn_1,mocomp", "turn_9,mocomp"}, []string{
			`error zm_a.ai_bt:4 the node "walks" plays "Run@zombie", which is no substate@state of the .ai_asm`,
			`error zm_a.ai_asm:6 idle@zombie: its aim_selector "gone" is no table of the .ai_ast`,
			`error zm_a.ai_asm:6 idle@zombie: its animation_selector "idle@zombie" needs anims with looping set, not a_idle (zm_a.ai_am:4)`,
			`error zm_a.ai_asm:6 idle@zombie: its animation_selector "idle@zombie" needs anims with loopsync set, not a_idle (zm_a.ai_am:4)`,
			`error zm_a.ai_ast:12 the alias "turn_9" (_animation_alias) isn't in zm_a.ai_am, the first mapping table`}},
		"but for states":        {set, []string{asm, `"states"`, `"States"`}, []string{`error zm_a.ai_bt:4 the node "walks" plays "Walk@zombie", which is no substate@state of the .ai_asm`}},
		"a vehicle has no tree": {Set{"", "zm_a.ai_asm", "zm_a.ai_ast", []string{"zm_a.ai_am"}}, []string{ast, "_animation_alias,_animation_mocomp\nturn_1,mocomp_stock", "_animation_alias\nturn_1"}, nil},
		"state gone":            {set, []string{bt, "Walk@zombie", "Run@zombie"}, []string{`error zm_a.ai_bt:4 the node "walks" plays "Run@zombie", which is no substate@state of the .ai_asm`}},
		"no ActionName":         {set, []string{bt, `"ActionName": "walk", `, "", bt, `"type": "condition_script", `, ""}, []string{`error zm_a.ai_bt:4 the action "walks" has no ActionName`, `error zm_a.ai_bt:5 the action "wasKilled" has no ActionName`}},
		"no condition":          {set, []string{bt, `, "scriptFunction": "isDead"`, ""}, []string{`error zm_a.ai_bt:5 the condition_script "wasKilled" has neither scriptFunction nor interruptName`}},
		"an interrupt":          {set, []string{bt, `"scriptFunction": "isDead"`, `"interruptName": "death"`}, nil},
		"odd nodes": {set, []string{bt, `"condition_script", "id": "wasKilled",`, `"condition_mine", "id": "wasKilled", "linkedFile": "x",`, bt, `"type": "selector"`, `"type": "decorator_random"`}, []string{
			`warning zm_a.ai_bt:5 the node "wasKilled" has the attribute "linkedFile", which the linker doesn't know`,
			`note zm_a.ai_bt:3 the decorator_random "" has 2 children, and no stock one more than 1`,
			`note zm_a.ai_bt:5 the node "wasKilled" has the type "condition_mine", which isn't a known one`}},
	} {
		got := said(read(t, install(t, c.changes...), c.set).Check())
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\n got %s\nwant %s", name, strings.Join(got, "\n     "), strings.Join(c.want, "\n     "))
		}
	}
}

// The worst comes first, then the files' order and the lines'.
func TestFindingsComeWorstFirst(t *testing.T) {
	in := install(t, bt, "Walk@zombie", "Run@zombie", bt, `"id": "wasKilled",`, `"mine": 1, "id": "wasKilled",`, bt, `"type": "selector"`, `"type": "mine"`, am, "walk_2,void\n", "walk_2,void\nwalk_1,void\nwalk_2,void\n")
	var got []string
	for _, f := range read(t, in, set).Check().Findings {
		got = append(got, fmt.Sprint(f.Level, " ", filepath.Ext(f.File), " ", f.Line))
	}
	if want := []string{"error .ai_bt 4", "error .ai_am 4", "error .ai_am 5", "warning .ai_bt 5", "note .ai_bt 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// LF alone stops the linker in the .ai_ast only.
func TestLFCountsInTheSelectorTable(t *testing.T) {
	in := install(t)
	for _, f := range []string{bt, asm, ast, am} {
		write(t, filepath.Join(in.Dirs[0], f), sound[f])
	}
	want := []string{"error zm_a.ai_ast:0 17 lines end in LF alone, not CRLF: the linker asserts (q_string.cpp:455)"}
	if got := said(read(t, in, set).Check()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}

// A link_node's tree is read as part of the one that names it, a map's own
// copy first, and one that names itself once.
func TestALinkedTreeIsPartOfTheTree(t *testing.T) {
	link := func(file string) []string {
		return []string{bt, "\t\t{\"type\": \"condition_script\"", "\t\t{\"type\": \"link_node\", \"id\": \"more\", \"fileName\": \"" + file + "\"},\n\t\t{\"type\": \"condition_script\""}
	}
	const own = "behavior/own/behavior/more.json"
	in := install(t, append(link(`${TA_GAME_PATH}/share/raw/Behavior\\own/behavior/more.json`), own, "", `{"type": "link_node", "fileName": "behavior/own/behavior/MORE.json", "children": [
	{"type": "action", "id": "flies", "ActionName": "a", "ASMStateName": "fly@zombie", "StartFunction": "fly"}]}`)...)
	a := read(t, in, set)
	want := []string{`note more.json:1 the link_node "" has 1 child, and no stock one more than 0`, `error more.json:2 the node "flies" plays "fly@zombie", which is no substate@state of the .ai_asm`}
	got := said(a.Check())
	slices.Sort(got)
	slices.Sort(want)
	if !reflect.DeepEqual(got, want) || !a.Like("fly@zombie")[0].InTree || !slices.Contains(a.Functions, "fly") || len(a.Files) != 5 {
		t.Errorf("got %q of %+v", got, a.Files)
	}
	if path, line := a.Calls("FLY"); filepath.Base(path) != "more.json" || line != 2 {
		t.Errorf("fly is called at %s:%d", path, line)
	}
	for file, want := range map[string]string{
		"behavior/gone.json": "error gone.json:0 the file isn't there",
		"gone.json":          `error zm_a.ai_bt:5 the link_node "more" has the fileName "gone.json", which isn't in a behavior/ folder`,
	} {
		if got := said(read(t, install(t, link(file)...), set).Check()); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("%s: %q", file, got)
		}
	}
	in = install(t, link("behavior/folder")...)
	if err := os.MkdirAll(filepath.Join(in.Dirs[0], "behavior", "folder"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(in, set); err == nil {
		t.Error("a tree that can't be read: no error")
	}
}

// Without ast_definitions.json, a column that says alias names one, and nothing
// is said of the others.
func TestWithNoDefinitionsTheNamesDecide(t *testing.T) {
	in := install(t, "animtables/ast_definitions.json", "", "-", ast, "\nWALK,", "\nCRAWL,", ast, "\nidle_1", "\nidle_9")
	want := []string{`error zm_a.ai_ast:8 the alias "idle_9" (_animation_alias) isn't in zm_a.ai_am, the first mapping table`}
	if got := said(read(t, in, set).Check()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestALongListIsCut(t *testing.T) {
	names := strings.Split("abcdefghij", "")
	if got := few(names); got != "a, b, c, d, e, f, g, h and 2 more" {
		t.Errorf("ten: %s", got)
	}
	if got := few(names[:8]); got != "a, b, c, d, e, f, g, h" {
		t.Errorf("eight: %s", got)
	}
}
