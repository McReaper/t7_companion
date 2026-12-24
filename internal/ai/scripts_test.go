package ai

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A function counts as registered when a script the map loads does it, however
// far down its #using, in the map's own copy when it has one.
func TestUnregisteredFollowsTheScriptsLoaded(t *testing.T) {
	const tree, zm, a, b, other = "behavior/zm_a.ai_bt", "scripts/zm/zm_m.gsc", "scripts/shared/a.gsc", "scripts/shared/ai/b.gsc", "scripts/zm/_zm_ai_other.gsc"
	base := []string{zm, "", "#using scripts\\shared\\a;\nfunction main() {}\n",
		a, "", "#using scripts\\zm\\zm_m;\n  #USING scripts\\shared\\ai\\b ;\n#using scripts\\zm\\gone;\nBT_REGISTER_API( \"stops\", &stop );\nBT_REGISTER_API( \"startwalk\", &start );\n",
		b, "", "RegisterBehaviorTreeScriptAPI(\"IsDead\",&dead);\n",
		other, "", "f(\"runs\", &r);\nf(\"jumps\", &j);\n// f(\"flies\", &f);\n/* f(\"flies\", &f); */ /# f(\"flies\", &f); #/\n"}
	for name, c := range map[string]struct {
		change []string
		want   []Unregistered
	}{
		"all of them":            {nil, nil},
		"a #using commented out": {[]string{a, "  #USING", "// #USING"}, []Unregistered{{"isDead", b}}},
		"some a script not loaded has, some none": {[]string{tree, `"startWalk"`, `"Runs", "TerminateFunction": "jumps"`, tree, `"UpdateFunction": ""`, `"UpdateFunction": "flies"`},
			[]Unregistered{{"flies", ""}, {"Runs", other}, {"jumps", other}}},
		"a tree cut short": {[]string{tree, "\t]\n}\n", ""}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			in := install(t, append(append([]string{}, base...), c.change...)...)
			got, err := in.Unregistered("zm_a.ai_bt", []string{"scripts/zm/zm_m"})
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("%v got %v, want %v", err, got, c.want)
			}
		})
	}
	in := install(t, base...)
	if got, err := in.Unregistered("gone.ai_bt", nil); got != nil || err != nil {
		t.Errorf("no tree: %v %v", got, err)
	}
	write(t, filepath.Join(in.Dirs[0], "scripts/x.gsc", "y"), "")
	for path, scripts := range map[string][]string{"behavior/dir": nil, "scripts/x.gsc": {"scripts/x"}} {
		if err := os.MkdirAll(filepath.Join(in.Dirs[0], path), 0o755); err != nil {
			t.Fatal(err)
		}
		name := "zm_a.ai_bt"
		if scripts == nil {
			name = "dir"
		}
		if _, err := in.Unregistered(name, scripts); err == nil {
			t.Errorf("%s is a folder: no error", path)
		}
	}
	if _, err := in.Unregistered("zm_a.ai_bt", []string{"scripts/\x00"}); err == nil {
		t.Error("a script no system can name: no error")
	}
}
