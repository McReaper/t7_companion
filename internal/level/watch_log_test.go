package level

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/radiant"
	"github.com/McReaper/t7_companion/internal/radiant/radianttest"
)

// logWatch is a Watcher over a machine and the log MTPlugins writes there,
// with a clock the test moves.
type logWatch struct {
	t    *testing.T
	w    *Watcher
	m    *radianttest.Machine
	path string
	at   time.Time
	said []string
}

const mapA = "C:/bo3/map_source/zm/zm_a.map"

func newLogWatch(t *testing.T, before string, fakes ...*radianttest.Fake) *logWatch {
	t.Helper()
	l := &logWatch{t: t, m: radianttest.NewMachine(fakes...), path: filepath.Join(t.TempDir(), "RadiantPlugins.log"), at: time.Unix(1000, 0)}
	now = func() time.Time { return l.at }
	t.Cleanup(func() { now = time.Now })
	l.add(before)
	l.w = &Watcher{Machine: l.m, Quiet: 2 * time.Second, Console: l.path, Out: func(_ []string, s string) { l.said = append(l.said, s) }}
	l.w.Tick()
	return l
}

func (l *logWatch) add(text string) {
	l.t.Helper()
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		l.t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(text); err != nil {
		l.t.Fatal(err)
	}
}

// says ticks through the seconds, and checks what the watch said since.
func (l *logWatch) says(what string, seconds int, want ...string) {
	l.t.Helper()
	for range seconds {
		l.w.Tick()
		l.at = l.at.Add(time.Second)
	}
	if len(l.said)+len(want) > 0 && !reflect.DeepEqual(l.said, want) {
		l.t.Errorf("%s:\n got %q\nwant %q", what, l.said, want)
	}
	l.said = nil
}

// console is what Radiant pid prints, as MTPlugins logs it; its thread is ten
// times its pid.
func console(pid int, lines ...string) (out string) {
	for _, s := range lines {
		out += fmt.Sprintf("[12:00:02.000 t%d] radiant: %s\n", pid*10, s)
	}
	return out
}

func attach(pid int) string {
	return fmt.Sprintf("[12:00:00.000 t%d] ==== RadiantPlugins host attached to Radiant, pid %d ====\n", pid*10, pid)
}

func dropped(n int) (lines []string) {
	for i := range n {
		lines = append(lines, fmt.Sprintf("ERROR: Too many shadowing omni lights. Shadow for light at %d.00 0.00 0.00 is being dropped", i))
	}
	return lines
}

const inLog = "; all in bin/plugins/RadiantPlugins.log"

func TestWatcherHearsALoadOfManyErrorsAsOneLine(t *testing.T) {
	l := newLogWatch(t, attach(3)+console(3, "ERROR: an old session's"), radianttest.New(7, `C:\bo3\map_source\zm\zm_a.map`))
	l.says("an old session is no news", 3)
	l.add(attach(7) + console(7, "Map_LoadFile: "+mapA, "ERROR: Brush_BuildWindings: degenerate brush"))
	l.says("the load goes on", 10)
	l.add(console(7, "ERROR: Can't find xmodel 'x' in gdtDB", "Load time: 35.0 s"))
	l.says("the lights lose their shadow once the view draws", 1)
	l.add(console(7, append(dropped(270), dropped(270)...)...))
	l.says("the whole load", 4, "Radiant (pid 7) printed 542 error(s): Brush_BuildWindings: degenerate brush | Can't find xmodel 'x' in gdtDB | "+
		"Too many shadowing omni lights. Shadow for light at 0.00 0.00 0.00 is being dropped (and 269 more like it: 1.00 0.00 0.00; 2.00 0.00 0.00; …; 540 lines in all)"+inLog)

	l.add(console(7, dropped(300)...))
	l.says("the same again, and no load", 4)
	l.add(console(7, "ERROR: Can't find xmodel 'x' in gdtDB", "ERROR: Can't find xmodel 'y' in gdtDB"))
	l.says("a new one among them", 4, "Radiant (pid 7) printed 1 error(s): Can't find xmodel 'y' in gdtDB; and 1 line(s) of errors said before"+inLog)
	l.add(console(7, "Map_LoadFile: "+mapA, "ERROR: Can't find xmodel 'x' in gdtDB", "Load time: 3.0 s"))
	l.says("a load again, not all mended", 4, "Radiant (pid 7) printed the same errors as before on zm/zm_a.map, 1 line(s)"+inLog)
	l.add(console(7, "Map_LoadFile: "+mapA, "Load time: 3.0 s"))
	l.says("a clean load", 4)
	l.add(console(7, "ERROR: Can't find xmodel 'x' in gdtDB"))
	l.says("an old one long after a clean load", 4)
}

func TestWatcherSaysTheErrorsOfALoadThatHangs(t *testing.T) {
	l := newLogWatch(t, attach(7), radianttest.New(7, `C:\bo3\map_source\zm\zm_a.map`))
	l.add(console(7, "Map_LoadFile: "+mapA, "ERROR: a", "ERROR: b", "ERROR: c", "ERROR: d", "ERROR: e", "ERROR: f", "ERROR: g"))
	l.says("it may go on", 29)
	l.says("it printed nothing for long", 3, "Radiant (pid 7) printed 7 error(s): a | b | c | d | e | and 2 other kinds"+inLog)
}

// The bridge's console is left unheard when the log has it, or each error
// would be said twice.
func TestWatcherHearsAConsoleOnce(t *testing.T) {
	f := radianttest.New(7, `C:\bo3\map_source\zm\zm_a.map`)
	l := newLogWatch(t, attach(7)+console(7, "Map_New"), f)
	f.Event("console", "ERROR: a")
	l.add(console(7, "ERROR: a"))
	time.Sleep(50 * time.Millisecond) // the event comes on its own connection
	l.says("the log's alone", 4, "Radiant (pid 7) printed 1 error(s): a"+inLog)
	f.Event("map", `loaded C:\bo3\map_source\zm\zm_b.map`)
	time.Sleep(50 * time.Millisecond)
	l.add(console(7, "Map_LoadFile: C:/bo3/map_source/zm/zm_b.map", "Load time: 1.0 s", "ERROR: a", radiant.BakeEnd+" (0.80 s)"))
	l.says("another map's, by a bake", 4, "Radiant (pid 7) printed 1 error(s): a"+inLog,
		"Radiant (pid 7) finished a bake (All Probes Done (0.80 s)): map_view under real lighting shows it",
		"Radiant (pid 7) opened zm/zm_b.map: map_find reads what is in it")
}

// The Launcher's light bake runs a Radiant with no bridge. A t7kb build's does
// too, and its report has the errors.
func TestWatcherHearsARadiantWithoutTheBridge(t *testing.T) {
	launchers, build := radianttest.New(7, ""), radianttest.New(8, "")
	l := newLogWatch(t, "")
	l.m.Run(&radianttest.Started{Fake: launchers, Silent: true})
	l.m.Run(&radianttest.Started{Fake: build, Silent: true})
	l.w.Builds = func() []int { return []int{8} }
	bake := func(pid int) string {
		return attach(pid) + console(pid, "Map_LoadFile: "+mapA, "ERROR: Can't find xmodel 'x' in gdtDB", "Load time: 1.0 s", radiant.BakeEnd+" (0.80 s)")
	}
	l.add(console(7, "ERROR: from before the log began") + bake(7) + bake(8))
	l.says("the Launcher's alone", 4, "Radiant (pid 7) printed 1 error(s): Can't find xmodel 'x' in gdtDB"+inLog)
	l.add(console(7, "ERROR: last words"))
	l.w.Builds = nil
	l.m.Exit(7)
	l.m.Exit(8)
	l.says("it ends", 2, "Radiant (pid 7) printed 1 error(s): last words"+inLog)
	if len(l.w.follows) != 0 {
		t.Errorf("still followed: %v", l.w.follows)
	}
}
