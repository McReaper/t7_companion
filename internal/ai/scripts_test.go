package ai

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A function comes with every script that registers it, and counts as loaded
// when one the map loads does, however far down its #using.
func TestRegisteredFollowsTheScriptsLoaded(t *testing.T) {
	const zm, a, b, other = "scripts/zm/zm_m.gsc", "scripts/shared/a.gsc", "scripts/shared/ai/b.gsc", "scripts/zm/_zm_ai_other.gsc"
	base := []string{zm, "", "#using scripts\\shared\\a;\nfunction main() {}\n",
		a, "", "#using scripts\\zm\\zm_m;\n  #USING scripts\\shared\\ai\\b ;\n#using scripts\\zm\\gone;\nBT_REGISTER_API( \"stops\", &stop );\nBT_REGISTER_API( \"startwalk\", &start );\n",
		b, "", "RegisterBehaviorTreeScriptAPI(\"IsDead\",&dead);\n",
		other, "", "f(\"runs\", &r);\nf(\"isdead\", &j);\nf(\"runs\", &r);\n// f(\"flies\", &f);\n/* f(\"flies\", &f); */ /# f(\"flies\", &f); #/\n"}
	yes, no := true, false
	names := []string{"flies", "isDead", "Runs", "startWalk"}
	in := install(t, base...)
	got, err := in.Registered(names, []string{"scripts/zm/zm_m"})
	if want := []Function{{"flies", nil, &no}, {"isDead", []string{b, other}, &yes}, {"Runs", []string{other}, &no}, {"startWalk", []string{a}, &yes}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v got %+v, want %+v", err, got, want)
	}
	if got, err := in.Registered(names[1:2], nil); err != nil || !reflect.DeepEqual(got, []Function{{"isDead", []string{b, other}, nil}}) {
		t.Errorf("with no map: %v %+v", err, got)
	}
	if got, err := in.Registered(nil, nil); err != nil || len(got) != 0 {
		t.Errorf("a tree that calls nothing: %v %+v", err, got)
	}
	own := t.TempDir() // a map's copy hides the one it copies
	write(t, filepath.Join(own, filepath.FromSlash(b)), "f(\"other\", &o);\n")
	mine := in
	mine.Dirs = []string{own, in.Dirs[0]}
	if got, err := mine.Registered(names[1:2], []string{"scripts/zm/zm_m"}); err != nil || !reflect.DeepEqual(got, []Function{{"isDead", []string{other}, &no}}) {
		t.Errorf("the map's own copy: %v %+v", err, got)
	}
	if err := os.MkdirAll(filepath.Join(in.Dirs[0], "scripts", "x.gsc"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"scripts/x", "scripts/\x00"} {
		if _, err := in.Registered(names, []string{s}); err == nil {
			t.Errorf("%q can't be read: no error", s)
		}
	}
}
