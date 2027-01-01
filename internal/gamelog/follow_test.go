package gamelog

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFollowerGivesWhatALogGains(t *testing.T) {
	p := filepath.Join(t.TempDir(), LogName)
	writeFile(t, p, "one\ntwo\nhal")
	f, err := Follow(p)
	if err != nil {
		t.Fatal(err)
	}
	add := func(s string) []Line {
		t.Helper()
		w, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.WriteString(s)
		_ = w.Close()
		got, err := f.Next()
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := add(""); got != nil {
		t.Errorf("nothing new: %v", got)
	}
	if got := add("f\r\n[  12][    DB]  four\nfi"); !slices.Equal(got, []Line{{3, "half"}, {4, "four"}}) {
		t.Errorf("the line that was cut, then a new one: %v", got)
	}
	if got := add("ve\n"); !slices.Equal(got, []Line{{5, "five"}}) {
		t.Errorf("its end: %v", got)
	}
	writeFile(t, p, "new\n") // a new launch
	if got := add(""); !slices.Equal(got, []Line{{1, "new"}}) {
		t.Errorf("rewritten: %v", got)
	}
	_ = os.Remove(p)
	if _, err := f.Next(); err == nil {
		t.Error("the log is gone")
	}
	if _, err := Follow(p); err == nil {
		t.Error("no log to follow")
	}
}

const (
	loadStart = "------- Game Initialization -------"
	loadEnd   = "-----------------------------------"
)

func TestLoadAndLoading(t *testing.T) {
	menu := []string{`Loading fastfile 'core_frontend'`}
	loaded := []string{"Loading fastfile 'zm_a'", loadStart, "x", loadEnd}
	for _, c := range []struct {
		name    string
		lines   []string
		loading bool
		ended   string
		done    bool
	}{
		{"starting", []string{"----- FS_Startup -----", "----------------------"}, true, "", false},
		{"in the menu", menu, false, "", false},
		{"loaded", loaded, false, "", true},
		{"a reload begun", append(slices.Clone(loaded), "]/devmap zm_a"), true, "", true},
		{"no such map", append(slices.Clone(menu), "]/devmap zm_b", `Error: Can't find map "zm_b".`), false, `Can't find map "zm_b".`, false},
		{"a fatal error", []string{"Loading fastfile 'zm_a'", "Com_ERROR: \x15DEV: no asset"}, false, "DEV: no asset", false},
	} {
		var l Launch
		var load Load
		for i, s := range c.lines {
			l.Lines = append(l.Lines, Line{i + 1, s})
			load.Line(s)
		}
		if l.Loading() != c.loading || load.Ended != c.ended || load.Done != c.done {
			t.Errorf("%s: loading %v, %+v", c.name, l.Loading(), load)
		}
	}
}

func TestRunsIsTheModAndTheMapOfALaunch(t *testing.T) {
	l := Launch{Lines: []Line{{1, `D:\BO3\mods/my_mod`}, {2, "Loading fastfile 'zm_zod'"}}}
	if mod, m := l.Runs(); mod != "my_mod" || m != "zm_zod" {
		t.Errorf("in a map: %q %q", mod, m)
	}
	l.Lines = append(l.Lines, Line{3, "Loading fastfile 'core_frontend'"})
	if mod, m := l.Runs(); mod != "my_mod" || m != "" {
		t.Errorf("back in the menu: %q %q", mod, m)
	}
}
