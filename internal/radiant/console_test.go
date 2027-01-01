package radiant

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// starting is what MTPlugins logs as it starts in a Radiant, from a thread of
// its own, its main thread named seconds after that one's first lines.
func starting(pid, own, main int) string {
	return fmt.Sprintf("[12:00:00.000 t%d] ==== RadiantPlugins host attached to Radiant, pid %d ====\n", own, pid) +
		fmt.Sprintf("[12:00:00.100 t%d] hook: Sys_Printf installed at 0x0000000140D33210\n", own) +
		printed(main, "Changelist: 3421987") +
		fmt.Sprintf("[12:00:01.000 t%d] mt: GetMsgProc alive on tid %d\n", main, main) +
		fmt.Sprintf("[12:00:01.000 t%d] mt: main window 0x0000000014B603D2 (tid %d) 'Radiant' hook=ok\n", own, main)
}

func printed(tid int, text string) string {
	return fmt.Sprintf("[12:00:02.000 t%d] radiant: %s\n", tid, text)
}

// logFile is a log MTPlugins writes, with CRLF line ends.
type logFile struct {
	t    *testing.T
	path string
}

func newLog(t *testing.T, text string) *logFile {
	f := &logFile{t, filepath.Join(t.TempDir(), "RadiantPlugins.log")}
	f.write(text)
	return f
}

func (f *logFile) write(text string) {
	f.t.Helper()
	if err := os.WriteFile(f.path, []byte(strings.ReplaceAll(text, "\n", "\r\n")), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *logFile) add(text string) {
	f.t.Helper()
	b, err := os.ReadFile(f.path)
	if err != nil {
		f.t.Fatal(err)
	}
	f.write(strings.ReplaceAll(string(b), "\r", "") + text)
}

func wantLines(t *testing.T, what string, got []ConsoleLine, want ...ConsoleLine) {
	t.Helper()
	if len(got)+len(want) > 0 && !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %v\nwant %v", what, got, want)
	}
}

func TestConsoleLogReadsWhatIsAddedAndNothingFromBefore(t *testing.T) {
	f := newLog(t, starting(7, 70, 71)+printed(71, `Map_LoadFile: C:/bo3/map_source/zm/zm_a.map`)+printed(71, "ERROR: old"))
	l := OpenConsole(f.path)
	wantLines(t, "what was there is no news", l.Read())
	if !l.Hears(7) || l.Map(7) != `C:/bo3/map_source/zm/zm_a.map` || l.Hears(8) || l.Map(8) != "" {
		t.Errorf("it tells who runs: hears %v, map %q", l.Hears(7), l.Map(7))
	}
	f.add("[12:00:03.000 t71] hook: map now 'x'\n" + printed(71, "ERROR: new") + printed(71, "(the last line 24 more times)") + "a line with no head\n\n[12:00:04.000 t71] radiant: ERR")
	wantLines(t, "a line cut short waits", l.Read(), ConsoleLine{7, "ERROR: new", 1}, ConsoleLine{7, "ERROR: new", 24})
	wantLines(t, "nothing more", l.Read())
	f.add("OR: late\n" + printed(71, "Map_New"))
	wantLines(t, "its end came", l.Read(), ConsoleLine{7, "ERROR: late", 1}, ConsoleLine{7, "Map_New", 1})
	if l.Map(7) != "" {
		t.Errorf("a new map has no file: %q", l.Map(7))
	}
}

func TestConsoleLogTellsTwoRadiantsApart(t *testing.T) {
	f := newLog(t, starting(7, 70, 71))
	l := OpenConsole(f.path)
	l.threadOf = func(tid int) int { return map[int]int{95: 7, 96: 4321}[tid] } // 96 is another program's by now
	f.add(starting(9, 90, 91) + printed(71, "of 7") + printed(91, "of 9") + printed(95, "a worker of 7") + printed(96, "a worker that ended"))
	wantLines(t, "by their threads", l.Read(), ConsoleLine{9, "Changelist: 3421987", 1}, ConsoleLine{7, "of 7", 1}, ConsoleLine{9, "of 9", 1},
		ConsoleLine{7, "a worker of 7", 1}, ConsoleLine{9, "a worker that ended", 1})
}

// Windows gives an ended process's pid and thread ids again.
func TestConsoleLogHearsARadiantOfAReusedPidAnew(t *testing.T) {
	f := newLog(t, starting(7, 70, 71)+printed(71, "Map_LoadFile: C:/a.map"))
	l := OpenConsole(f.path)
	f.add("[12:00:00.000 t71] ==== RadiantPlugins host attached to Radiant, pid 7 ====\n")
	l.Read()
	if l.Hears(7) || l.Map(7) != "" {
		t.Errorf("hears %v, map %q", l.Hears(7), l.Map(7))
	}
}

func TestConsoleLogFindsItsPlaceInALogThatWasCut(t *testing.T) {
	old := starting(7, 70, 71) + strings.Repeat(printed(71, "ERROR: old"), 50)
	f := newLog(t, old)
	l := OpenConsole(f.path)
	f.write(old[len(old)/2:] + printed(71, "ERROR: new"))
	wantLines(t, "its head cut", l.Read(), ConsoleLine{7, "ERROR: new", 1})
	f.write(printed(71, "ERROR: first"))
	wantLines(t, "made anew", l.Read(), ConsoleLine{7, "ERROR: first", 1})
	if err := os.Remove(f.path); err != nil {
		t.Fatal(err)
	}
	wantLines(t, "gone", l.Read())
	f.write(starting(8, 80, 81))
	wantLines(t, "back", l.Read(), ConsoleLine{8, "Changelist: 3421987", 1})
}

func TestConsoleLogOfAnOlderMTPluginsHearsNoConsole(t *testing.T) {
	f := newLog(t, "[12:00:00.000 t70] ==== RadiantPlugins host attached to Radiant, pid 7 ====\n[12:00:00.100 t70] init: done\n")
	l := OpenConsole(f.path)
	if l.Hears(7) {
		t.Error("the log of MTPlugins 1.1 holds no console")
	}
	none := OpenConsole(filepath.Join(t.TempDir(), "none.log"))
	if wantLines(t, "no log", none.Read()); none.Hears(7) {
		t.Error("no log hears nobody")
	}
}

func TestIsProblem(t *testing.T) {
	for line, want := range map[string]bool{
		"ERROR: Can't find xmodel 'x' in gdtDB":                               true,
		"WARNING: an empty material was found on a brush":                     true,
		"Error: you cannot manipulate fixed size entities":                    true,
		"ERROR!!!! Couldn't open 'x'!":                                        true,
		"ERROR: Can't find xmodel '' in gdtDB":                                false,
		"WARNING: Environment variable 'TA_ASSET_CACHE' not set - disabling":  false,
		`WARNING: Failed to open file d:\bo3\\share\raw\maps\zm\zm_a.led`:     false,
		`WARNING: Failed to open file d:\bo3\x.map`:                           true,
		`Qt Warning: QLayout::addChildLayout: layout "" already has a parent`: false,
		"Loading prefab _prefabs/error_room.map...":                           false,
		"ErrorReport: none":                  false,
		"Removed duplicate faces from brush": false,
	} {
		if got := IsProblem(line); got != want {
			t.Errorf("%q: %v", line, got)
		}
	}
}

func TestProblemsFoldTheOnesAlike(t *testing.T) {
	var p Problems
	for i := range 270 {
		for range 2 {
			p.Add(fmt.Sprintf("ERROR: Shadow for light at %d.50 -%d.00 36.47 is being dropped", i, i), 1)
		}
	}
	for i := range 12 {
		p.Add(fmt.Sprintf("ERROR: Can't find xmodel 'lamp_%02d' in gdtDB", i), 1)
	}
	p.Add("ERROR: Can't find material 'm' in gdtDB", 1)
	p.Add("ERROR: Brush_BuildWindings: degenerate brush", 3)
	p.Add("ERROR: Failed to register techset 't' for material 'a'", 1)
	p.Add("ERROR: Failed to register techset 't' for material 'b'", 1)
	p.Add("ERROR: Color 1.#QNAN 2.00", 1)
	p.Add("ERROR: Color 3.00 2.00", 1)
	want := []string{
		"ERROR: Shadow for light at 0.50 -0.00 36.47 is being dropped (and 269 more like it: 1.50 -1.00 36.47; 2.50 -2.00 36.47; …; 540 lines in all)",
		"ERROR: Can't find xmodel 'lamp_00' in gdtDB (and 11 more like it: 'lamp_01'; 'lamp_02'; 'lamp_03'; 'lamp_04'; 'lamp_05'; 'lamp_06'; 'lamp_07'; …)",
		"ERROR: Can't find material 'm' in gdtDB",
		"ERROR: Brush_BuildWindings: degenerate brush (printed 3 times)",
		"ERROR: Failed to register techset 't' for material 'a' (and 1 more like it: 'b')",
		"ERROR: Color 1.#QNAN 2.00 (and 1 more like it: 3.00 2.00)",
	}
	if got := p.Kinds(); !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	if p.Printed() != 540+12+1+3+2+2 {
		t.Errorf("%d lines", p.Printed())
	}
	said := map[string]bool{}
	p.Subjects(said)
	p.Add("ERROR: Shadow for light at 9999.00 1.00 1.00 is being dropped", 1)
	p.Add("ERROR: Can't find xmodel 'lamp_99' in gdtDB", 2)
	if got, want := p.Except(said).Kinds(), []string{"ERROR: Can't find xmodel 'lamp_99' in gdtDB (printed 2 times)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("another position is no news, another name is: %q", got)
	}
}
