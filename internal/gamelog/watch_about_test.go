package gamelog

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// TestWatchSaysWhatTheGameRuns: a line is about the mod or map the game runs,
// known from the log's search path before any map loads, then its map.
func TestWatchSaysWhatTheGameRuns(t *testing.T) {
	wt := watch(t)
	var about [][]string
	wt.w.Out = func(a []string, _ string) { about = append(about, a) }
	check := func(what string, want ...[]string) {
		t.Helper()
		wt.tick()
		if !reflect.DeepEqual(about, want) {
			t.Errorf("%s:\n got %q\nwant %q", what, about, want)
		}
		about = nil
	}
	wt.game.running = []int{3}
	wt.game.dialogs[3] = []string{"a first dialog"}
	check("a game that has logged nothing", nil)

	const launch = "logfile opened on Mon Jan 1\n" +
		"[ 1][ ] D:\\BO3\\mods/zm_mine\n[ 2][ ] D:\\BO3\\mods/zm_mine/zone\n"
	wt.write("console_mp.log", launch+"Com_ERROR: Could not find zone 'fr_zm_mine'\n")
	check("an error before any map loads", []string{"zm_mine"})

	wt.write("console_mp.log", launch+"Loading fastfile 'core_frontend'\nLoading fastfile 'zm_test'\nCom_ERROR: other\nother D:\\BO3\\mods/late\nCom_ERROR: again\n")
	check("another map than the mod's, the menu left out", []string{"zm_mine", "zm_test"}, []string{"zm_mine", "zm_test"})

	wt.write("mods/my_mod/console_mp.log", "logfile opened on Tue Jan 2\nLoading fastfile 'zm_test'\nCom_ERROR: modded\n")
	check("a mod's own log", []string{"my_mod", "zm_test"})

	wt.game.running, wt.game.exits[3] = nil, 5
	check("a process that ends is the last log's", []string{"my_mod", "zm_test"})
}

// TestLateWatchSaysTheSame: a watch that began while the game ran says its
// lines are about the same mod and map as one that saw the launch, else each
// session would leave the line to the other.
func TestLateWatchSaysTheSame(t *testing.T) {
	t.Run("a map's run", func(t *testing.T) { lateWatch(t, "console_mp.log", "zm_mine", "zm_test") })
	t.Run("a mod's run", func(t *testing.T) { lateWatch(t, "mods/my_mod/console_mp.log", "my_mod", "zm_mine", "zm_test") })
}

func lateWatch(t *testing.T, log string, want ...string) {
	early, late := watch(t), watch(t)
	late.w.Root = early.root
	type heard struct {
		about []string
		line  string
	}
	var first, second []heard
	early.w.Out = func(a []string, l string) { first = append(first, heard{a, l}) }
	late.w.Out = func(a []string, l string) { second = append(second, heard{a, l}) }
	games := []*fakeGame{early.game, late.game}
	check := func(what string) {
		t.Helper()
		first, second = nil, nil
		early.tick()
		late.tick()
		if len(first) != 1 || !reflect.DeepEqual(first[0].about, want) {
			t.Errorf("%s: the early watch said %q, want one line about %q", what, first, want)
		}
		if !reflect.DeepEqual(first, second) {
			t.Errorf("%s:\nearly %q\n late %q", what, first, second)
		}
	}

	// what other runs left, then the run, launched after the early watch began
	early.tick()
	logs := []string{"console_mp.log", "mods/a_mod/console_mp.log", "mods/my_mod/console_mp.log"}
	for _, rel := range logs {
		early.write(rel, "logfile opened on Mon Jan 1\nLoading fastfile 'zm_older'\n")
	}
	early.tick()
	early.write(log, "logfile opened on Mon Jan 1 again\n[ 1][ ] D:\\BO3\\mods/zm_before\nLoading fastfile 'zm_before'\n"+
		"[ 0][ ] logfile opened on Tue Jan 2\r\n[ 1][ ] D:\\BO3\\mods/zm_mine\r\nLoading fastfile 'zm_test'\r\nLoading fastfile 'zm_common'\r\n")
	early.tick()
	for _, rel := range logs {
		ago := time.Hour
		if rel == log {
			ago = time.Minute
		}
		setTime(t, filepath.Join(early.root, rel), time.Now().Add(-ago))
	}
	for _, g := range games {
		g.running = []int{7}
	}
	late.tick()

	for _, g := range games {
		g.dialogs[7] = []string{"dialog: Error"}
	}
	check("a dialog before the log says more")
	early.appendTo(log, "Com_ERROR: late\n")
	check("an error of the run")
	for _, g := range games {
		g.running, g.exits[7] = nil, 5
	}
	check("the crash")
}
