package build

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/process"
)

// procRadiants lists the stand-in Radiants on Linux, where the build itself
// lists none.
func procRadiants() []process.Process {
	var out []process.Process
	exes, _ := filepath.Glob("/proc/[0-9]*/exe")
	for _, l := range exes {
		exe, err := os.Readlink(l) // fails on a process that has ended
		if err != nil || filepath.Base(exe) != radiantExe {
			continue
		}
		stat, _ := os.ReadFile(filepath.Join(filepath.Dir(l), "stat"))
		_, rest, _ := strings.Cut(string(stat), ") ")
		pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(l)))
		parent, _ := strconv.Atoi(strings.Fields(rest + " 0 0")[1])
		out = append(out, process.Process{PID: pid, Parent: parent})
	}
	return out
}

// A look can fall between the process started and the one that bakes: the bake
// is dead at the second in a row that finds neither.
func TestABakeIsDeadAtTheSecondLookWithoutIt(t *testing.T) {
	old := radiants
	t.Cleanup(func() { radiants = old })
	b := bake{cmd: &exec.Cmd{Process: &os.Process{}}} // pid 0, as the one it sees
	one := slices.Grow(b.before, 1)[:1]
	for i, look := range []struct{ running, dead bool }{{false, false}, {false, false}, {true, false}, {false, false}, {true, false}, {false, false}, {false, true}} {
		radiants = showing(one[:0])
		if look.running {
			radiants = showing(one)
		}
		if got := b.died(t.Context()); got != look.dead {
			t.Errorf("look %d: dead %v, want %v", i, got, look.dead)
		}
	}
}

func showing[T any](list []T) func() []T { return func() []T { return list } }

func TestRunLight(t *testing.T) {
	oldTimeout, oldPoll, oldRadiants := lightTimeout, lightPoll, radiants
	t.Cleanup(func() { lightTimeout, lightPoll, radiants = oldTimeout, oldPoll, oldRadiants })
	lightTimeout, lightPoll = 20*time.Second, 50*time.Millisecond
	if runtime.GOOS != "windows" {
		radiants = procRadiants
	}

	bin := t.TempDir()
	fakeTool(t, bin, radiantExe)
	led := filepath.Join(t.TempDir(), "zm_test.led")
	out := filepath.Join(t.TempDir(), "rec")
	t.Setenv("T7KB_FAKE_OUT", out)
	t.Setenv("T7KB_FAKE_LED", led)

	bakes := func(t *testing.T, mode string) (pids []int) {
		t.Setenv("T7KB_FAKE_TOOL", mode)
		_ = os.Remove(led)
		ctx := context.WithValue(t.Context(), pidKey{}, func(pid int) { pids = append(pids, pid) })
		sr := runLight(ctx, bin, "C:/bo3/map_source/zm/zm_test.map", led, "high")
		if !sr.OK || sr.Name != "light" || sr.Note != "wrote zm_test.led" {
			t.Errorf("%+v", sr)
		}
		rec := record(t, out)
		if rec["args"] != "-ledSilent +high +localprobes +forceclean +recompute C:/bo3/map_source/zm/zm_test.map" {
			t.Errorf("args %q", rec["args"])
		}
		if !sameDir(t, rec["cwd"], bin) {
			t.Errorf("cwd %q, want %q", rec["cwd"], bin)
		}
		return slices.Compact(pids)
	}
	t.Run("waits for the .led the bake writes", func(t *testing.T) {
		if pids := bakes(t, "led"); len(pids) != 1 {
			t.Errorf("one process bakes: %v", pids)
		}
	})
	t.Run("the process started ends before the one that bakes", func(t *testing.T) {
		if pids := bakes(t, "detach"); len(pids) != 2 {
			t.Errorf("the build follows the process started, then the one that bakes: %v", pids)
		}
	})

	for _, c := range []struct{ name, mode, quality, why string }{
		{"a bake that dies fails at once, whatever an old .led holds", "late", "medium", " (exit status 2): it crashed, or the map has no lighting"},
		{"a bake that dies in high says to try lower", "late", "high", " (exit status 2): it crashed, or the map has no lighting. high can run out of memory on a large map: try light=medium"},
		{"a bake that says why it exported nothing", "refuses", "high", " (exit status 255): Error: Failed to export zm_test.map because Unable to process the zone file."},
		{"a bake that says it exported, and wrote nothing", "claims", "medium", `: it crashed, or the map has no lighting (Radiant printed "LED Exported for zm_test.map" all the same)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("T7KB_FAKE_TOOL", c.mode)
			writeFile(t, led, "old")
			sr := runLight(t.Context(), bin, "zm_test.map", led, c.quality)
			want := "the bake's process ended after N s without writing zm_test.led" + c.why
			got := regexp.MustCompile(`after \d+ s`).ReplaceAllString(strings.Join(sr.Errors, "\n"), "after N s")
			if sr.OK || sr.Name != "light" || got != want || sr.Seconds > 10 {
				t.Errorf("%+v", sr)
			}
		})
	}

	t.Run("a reason that isn't called an error is still the reason", func(t *testing.T) {
		const sun = "No lighting data to export. Map may be missing a sun volume."
		if got := whyNone(sun, "high"); got != sun {
			t.Error(got)
		}
	})

	t.Run("cancelled, it ends the processes of the bake, and no other", func(t *testing.T) {
		mappers := fakeTool(t, t.TempDir(), radiantExe) // a Radiant opened by hand, before the bake
		t.Setenv("T7KB_FAKE_TOOL", "stuck")
		other := startFake(t, mappers)
		t.Setenv("T7KB_FAKE_TOOL", "stuck-worker")
		ctx, cancel := context.WithCancel(t.Context())
		before := radiants()
		time.AfterFunc(500*time.Millisecond, cancel)
		sr := runLight(ctx, bin, "zm_test.map", led, "medium")
		if sr.OK || !slices.Equal(sr.Errors, []string{cancelled}) {
			t.Errorf("%+v", sr)
		}
		time.Sleep(200 * time.Millisecond)
		left := radiants()
		if !slices.ContainsFunc(left, func(p process.Process) bool { return p.PID == other }) {
			t.Error("it ended the mapper's Radiant")
		}
		for _, p := range left {
			if !slices.Contains(before, p) {
				t.Errorf("process %+v of the bake still runs", p)
			}
		}
	})

	t.Run("a bake that never ends stops the wait in the end", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "stuck")
		lightTimeout = 500 * time.Millisecond
		before := radiants()
		sr := runLight(t.Context(), bin, "zm_test.map", led, "medium")
		if sr.OK || len(sr.Errors) != 1 || !strings.HasPrefix(sr.Errors[0], "no zm_test.led after 500ms") {
			t.Errorf("%+v", sr)
		}
		for _, p := range radiants() { // the stand-in still runs
			if proc, err := os.FindProcess(p.PID); err == nil && !slices.Contains(before, p) {
				_ = proc.Kill()
			}
		}
		time.Sleep(200 * time.Millisecond) // so its directory can be removed
	})

	t.Run("radiant isn't there", func(t *testing.T) {
		sr := runLight(t.Context(), t.TempDir(), "zm_test.map", led, "medium")
		if sr.OK || len(sr.Errors) != 1 || !strings.HasPrefix(sr.Errors[0], "could not launch radiant_modtools: ") {
			t.Errorf("%+v", sr)
		}
	})
}

// startFake starts a stand-in the test ends.
func startFake(t *testing.T, exe string) int {
	t.Helper()
	c := exec.Command(exe)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	return c.Process.Pid
}
