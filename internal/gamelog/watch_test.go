package gamelog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeGame is the game's processes for a watcher.
type fakeGame struct {
	running []int
	dialogs map[int][]string
	exits   map[int]uint32
}

func (g *fakeGame) Running() []int                { return g.running }
func (g *fakeGame) Dialogs(pid int) []string      { return g.dialogs[pid] }
func (g *fakeGame) Started(int) (time.Time, bool) { return time.Time{}, false }
func (g *fakeGame) Exit(pid int) (uint32, bool) {
	code, ok := g.exits[pid]
	return code, ok
}

// watching is a watcher over a game root, and what it said.
type watching struct {
	t    *testing.T
	root string
	game *fakeGame
	w    *Watcher
	said []string
}

func watch(t *testing.T) *watching {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "usermaps", "zm_test", "zone_source", "zm_test.zone"), testZone)
	g := &fakeGame{dialogs: map[int][]string{}, exits: map[int]uint32{}}
	wt := &watching{t: t, root: root, game: g}
	wt.w = &Watcher{Root: root, Game: g, Out: func(_ []string, s string) { wt.said = append(wt.said, s) }}
	return wt
}

// tick ticks and returns what the watcher said during it.
func (wt *watching) tick() []string {
	before := len(wt.said)
	wt.w.Tick()
	if len(wt.said) == before {
		return nil
	}
	return wt.said[before:]
}

// write writes a log afresh, its time after the watch began.
func (wt *watching) write(rel, body string) {
	wt.t.Helper()
	p := filepath.Join(wt.root, rel)
	writeFile(wt.t, p, body)
	setTime(wt.t, p, time.Now().Add(time.Second))
}

// appendTo adds to a log, its time after the watch began too: a file's time can
// be a few milliseconds behind the clock.
func (wt *watching) appendTo(rel, body string) {
	wt.t.Helper()
	p := filepath.Join(wt.root, rel)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		wt.t.Fatal(err)
	}
	_, err = f.WriteString(body)
	if err := errors.Join(err, f.Close()); err != nil {
		wt.t.Fatal(err)
	}
	setTime(wt.t, p, time.Now().Add(time.Second))
}

const sre = "******* script error *******\nError: cannot cast undefined to bool\n******* Call stack *******\n" +
	"Error: \tfile 'scripts/zm/zm_test.gsc', line 77 :: \nError: ************************************\n"

func TestWatchSaysWhatALogGainsFromThenOn(t *testing.T) {
	wt := watch(t)
	old := filepath.Join(wt.root, LogName)
	writeFile(t, old, "logfile opened on Mon Oct 19 22:10:03 2026\n"+sre)
	setTime(t, old, time.Now().Add(-time.Hour))
	if said := wt.tick(); said != nil {
		t.Fatalf("a log already there is followed from its end: %q", said)
	}
	wt.appendTo(LogName, "Error: Could not find fx \"fx/stock\".\n"+sre+sre)
	want := "script error: cannot cast undefined to bool | file 'scripts/zm/zm_test.gsc', line 77 ::, console_mp.log line 8"
	if said := wt.tick(); len(said) != 1 || said[0] != want {
		t.Errorf("a script error once, at the file's line, stock noise silent:\n%q\nwant %q", said, want)
	}
	wt.appendTo(LogName, "ERROR: half a line")
	if said := wt.tick(); said != nil {
		t.Errorf("a line not ended yet waits: %q", said)
	}

	// a new launch rewrites the log: read from its start, its errors new again
	wt.write(LogName, "Build 0\nlogfile opened on Tue Oct 20 01:52:15 2026\n"+sre)
	if said := wt.tick(); len(said) != 1 || !strings.HasSuffix(said[0], "console_mp.log line 3") {
		t.Errorf("the next launch's script error: %q", said)
	}
}

// begin is how the log says a map's load begins, over the name of the map; rule
// is the line that ends it (as real logs have them, with and without the
// `ModLoad done: <map>` some launches add after it).
const (
	begin = "Loading fastfile 'zm_test'\n------- Game Initialization -------\ngamename: Call of Duty\n"
	rule  = "-----------------------------------\n"
)

func TestWatchSaysTheMapsOwnProblemsOnceItLoaded(t *testing.T) {
	wt := watch(t)
	wt.tick()
	line := 1
	wt.write(LogName, "logfile opened on Tue Oct 20 01:52:15 2026\n")
	for _, c := range []struct{ name, log, want string }{
		{"a zoned asset missing", begin + "Error: Could not find xmodel \"P7_My_Crate\".\nError: Could not find fx \"fx/stock\".\n" + rule + "ModLoad done: zm_test\n",
			"zm_test loaded (console_mp.log line 7), but the game didn't find 1 asset(s) its zone lists: P7_My_Crate; game_log zm_test has the lines"},
		{"a /devmap reload, its own load", begin + "ERROR: the sun is missing\n" + rule,
			"zm_test loaded (console_mp.log line 13) after 1 Error line(s) of no known kind; game_log zm_test has them"},
		{"a clean load, stock noise and all", begin + "Error: Could not find fx \"fx/stock\".\n" + rule,
			"zm_test loaded (console_mp.log line 18): no script error, no missing asset so far"},
		{"a rule outside a load", rule, ""},
		{"a script error, said as it comes, and counted", begin + sre + rule, "zm_test loaded (console_mp.log line 28) after 1 script error(s)"},
		{"the same again, its block left open", begin + strings.TrimSuffix(sre, "Error: ************************************\n") + rule,
			"zm_test loaded (console_mp.log line 36) after 1 script error(s)"},
		{"the next load counts its own", begin + rule, "zm_test loaded (console_mp.log line 40): no script error, no missing asset so far"},
	} {
		wt.appendTo(LogName, c.log)
		line += strings.Count(c.log, "\n")
		said := strings.Join(wt.tick(), "\n")
		if c.want == "" && said != "" || !strings.HasSuffix(said, c.want) || strings.Count(said, " loaded (") > 1 {
			t.Errorf("%s, up to line %d:\n%q\nwant %q", c.name, line, said, c.want)
		}
	}
}

// The client looks some assets up seconds after the load.
func TestWatchSaysAZonedAssetMissingAfterTheLoad(t *testing.T) {
	wt := watch(t)
	wt.tick()
	wt.write(LogName, "logfile opened on Tue Oct 20 01:52:15 2026\n"+begin+rule)
	wt.tick()
	wt.appendTo(LogName, "Error: Could not find fx \"fx/stock\".\nError: Could not find xmodel \"p7_my_crate\".\nError: Could not find xmodel \"p7_my_crate\".\n")
	want := "zm_test: the game didn't find p7_my_crate, which its zone lists, console_mp.log line 7"
	if said := wt.tick(); len(said) != 1 || said[0] != want {
		t.Errorf("%q, want once %q", said, want)
	}
}

func TestWatchSaysAModsLoadWithItsOwnZones(t *testing.T) {
	wt := watch(t)
	writeFile(t, filepath.Join(wt.root, "mods", "my_mod", "zone_source", "zm_mod.zone"), "xmodel,p7_modded\n")
	wt.tick()
	wt.write("mods/my_mod/console_mp.log", "logfile opened on Tue Oct 20 01:52:15 2026\n"+begin+"Error: Could not find xmodel \"p7_modded\".\n"+rule)
	want := "zm_test loaded (mods/my_mod/console_mp.log line 6), but the game didn't find 1 asset(s) its zone lists: p7_modded; game_log my_mod has the lines"
	if said := wt.tick(); len(said) != 1 || said[0] != want {
		t.Errorf("%q\nwant %q", said, want)
	}
	wt.write(LogName, "logfile opened on Tue Oct 20 01:52:16 2026\n------- Game Initialization -------\nERROR: x\n"+rule)
	want = "the map loaded (console_mp.log line 4) after 1 Error line(s) of no known kind; game_log has them"
	if said := wt.tick(); len(said) != 1 || said[0] != want {
		t.Errorf("a map no line names: %q\nwant %q", said, want)
	}
}

func TestWatchLeavesTheMenuOutAndNamesTheMap(t *testing.T) {
	wt := watch(t)
	wt.tick()
	init := "------- Game Initialization -------\n"
	wt.write(LogName, "logfile opened on Tue Oct 20 01:52:15 2026\nLoading fastfile 'core_frontend'\n"+init+rule+
		"Loading fastfile 'fr_zm_test'\nLoading fastfile 'zm_test'\nLoading fastfile 'zm_levelcommon'\nLoading fastfile 'zm_patch'\n"+init+rule)
	want := "zm_test loaded (console_mp.log line 10): no script error, no missing asset so far"
	if said := wt.tick(); len(said) != 1 || said[0] != want {
		t.Errorf("the menu isn't said, the map is: %q\nwant %q", said, want)
	}
}

func TestWatchDoesNotCountCleanLoadsTowardsItsCap(t *testing.T) {
	wt := watch(t)
	wt.tick()
	wt.write(LogName, "logfile opened on Tue Oct 20 01:52:15 2026\n"+strings.Repeat(begin+rule, maxEvents+5))
	if said := wt.tick(); len(said) != maxEvents+5 {
		t.Errorf("%d loads said, want %d", len(said), maxEvents+5)
	}
	wt.appendTo(LogName, sre)
	if said := wt.tick(); len(said) != 1 || !strings.HasPrefix(said[0], "script error: ") {
		t.Errorf("the script error after them: %q", said)
	}
}

func TestWatchSaysAFatalErrorOnceThoughItsDialogRepeatsIt(t *testing.T) {
	wt := watch(t)
	wt.game.running = []int{7}
	wt.tick()
	wt.write(LogName, "logfile opened on Tue Oct 20 22:36:40 2026\nCom_ERROR: ERROR: Could not find zone 'fr_zm_test'\n")
	wt.game.dialogs[7] = []string{`the game opened a dialog, "Erreur fatale": ERROR: Could not find zone 'fr_zm_test' [OK]`}
	if said := wt.tick(); len(said) != 1 || said[0] != "fatal error, console_mp.log line 2: ERROR: Could not find zone 'fr_zm_test'" {
		t.Errorf("the log's line, not its dialog's too: %q", said)
	}
	wt.game.dialogs[7] = append(wt.game.dialogs[7], `the game opened a dialog, "Mode Sans échec": Votre jeu ne s'est pas éteint correctement. [Oui] [Non]`)
	if said := wt.tick(); len(said) != 1 || !strings.HasPrefix(said[0], `BlackOps3.exe (pid 7): the game opened a dialog, "Mode Sans échec"`) {
		t.Errorf("a dialog the log doesn't say: %q", said)
	}
	if said := wt.tick(); said != nil {
		t.Errorf("a dialog once: %q", said)
	}
}

func TestWatchSaysAGameThatEndedWithAnErrorCode(t *testing.T) {
	wt := watch(t)
	wt.game.running = []int{7, 8}
	wt.tick()
	wt.game.running = nil
	if said := wt.tick(); said != nil {
		t.Errorf("an ending not read yet says nothing: %q", said)
	}
	wt.game.exits = map[int]uint32{7: 0xC0000005, 8: 0}
	if said := wt.tick(); len(said) != 1 || said[0] != "BlackOps3.exe (pid 7) ended with exit code 0xC0000005: the game's crashes.log may say why" {
		t.Errorf("a crash, not a clean quit: %q", said)
	}
	if said := wt.tick(); said != nil {
		t.Errorf("once: %q", said)
	}
}

func TestWatchFollowsAModsLogAndStopsAtItsCap(t *testing.T) {
	wt := watch(t)
	wt.tick()
	var b strings.Builder
	b.WriteString("logfile opened on Tue Oct 20 01:52:15 2026\n")
	for i := range maxEvents + 5 {
		fmt.Fprintf(&b, "******* script error *******\nError: problem %d\nError: ****************\n", i)
	}
	wt.write("mods/my_mod/console_mp.log", b.String())
	said := wt.tick()
	if len(said) != maxEvents || !strings.HasSuffix(said[0], "mods/my_mod/console_mp.log line 2") ||
		said[maxEvents-1] != "more problems in mods/my_mod/console_mp.log since this launch of the game: game_log has them" {
		t.Errorf("%d events then one pointer to game_log: %d, first %q, last %q", maxEvents, len(said), said[0], said[len(said)-1])
	}
}

func TestSameStart(t *testing.T) {
	if !sameStart([]byte("abc"), []byte("abcdef")) || sameStart([]byte("abd"), []byte("abcdef")) || !sameStart(nil, []byte("x")) {
		t.Error("compared as far as both go")
	}
}

// A new launch's log can outgrow the old one between two ticks: its header
// tells it apart, and its blank lines don't stall the read.
func TestWatchTellsALongerNewLaunchByItsHeader(t *testing.T) {
	wt := watch(t)
	wt.tick()
	wt.write(LogName, "logfile opened on Mon Oct 19 22:10:03 2026\n\nERROR: one\n")
	wt.tick()
	wt.write(LogName, "logfile opened on Tue Oct 20 01:52:15 2026\n\n\n"+sre+"filler line that makes this launch longer than the last\n")
	if said := wt.tick(); len(said) != 1 || !strings.HasSuffix(said[0], "console_mp.log line 4") {
		t.Errorf("the longer new launch, read from its start past its blank lines: %q", said)
	}
}
