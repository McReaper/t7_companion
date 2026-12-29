package build

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/gamelog"
	"github.com/McReaper/t7_companion/internal/process"
)

// showBoxes has the processes that on names show an assertion's box, and
// stages look for one often.
func showBoxes(t *testing.T, on func(pid int) bool) {
	t.Helper()
	oldPoll, oldDialogs := toolPoll, toolDialogs
	t.Cleanup(func() { toolPoll, toolDialogs = oldPoll, oldDialogs })
	toolPoll = 20 * time.Millisecond
	toolDialogs = func(pid int) []gamelog.Dialog {
		if !on(pid) {
			return nil
		}
		return []gamelog.Dialog{{Title: "ASSERTION FAILURE... (this text is on the clipboard)", Text: "unhandled case 37"}}
	}
}

const boxSays = ` stopped on a message box, "ASSERTION FAILURE...": unhandled case 37`

func TestAToolStoppedOnABoxFailsItsStageAtOnce(t *testing.T) {
	bin := t.TempDir()
	exe := fakeTool(t, bin, linkerExe)
	t.Setenv("T7KB_FAKE_TOOL", "says-and-waits")
	var pid atomic.Int64
	since := time.Now()
	showBoxes(t, func(p int) bool { pid.Store(int64(p)); return time.Since(since) > time.Second })
	sr := runStage(t.Context(), "link", bin, exe, time.Minute, false, io.Discard)
	want := []string{linkerExe + boxSays, "output: line 3", "output: line 4", "output: line 5", "output: line 6", "output: line 7"}
	if sr.OK || !sr.ended || !slices.Equal(sr.Errors, want) || sr.Seconds > 10 {
		t.Errorf("%+v\nwant %q", sr, want)
	}
	if process.Alive(int(pid.Load()), time.Now()) {
		t.Errorf("the tool (pid %d) still runs", pid.Load())
	}
}

func TestABakeStoppedOnABoxFailsAtOnceAndAMappersRadiantDoesNot(t *testing.T) {
	oldPoll, oldRadiants := lightPoll, radiants
	t.Cleanup(func() { lightPoll, radiants = oldPoll, oldRadiants })
	lightPoll = 50 * time.Millisecond
	if runtime.GOOS != "windows" {
		radiants = procRadiants
	}
	bin, led := t.TempDir(), filepath.Join(t.TempDir(), "zm_test.led")
	fakeTool(t, bin, radiantExe)
	mappers := fakeTool(t, t.TempDir(), radiantExe)
	t.Setenv("T7KB_FAKE_LED", led)
	t.Setenv("T7KB_FAKE_TOOL", "stuck")
	other := startFake(t, mappers)

	showBoxes(t, func(pid int) bool { return pid == other })
	t.Setenv("T7KB_FAKE_TOOL", "led")
	if sr := runLight(t.Context(), bin, "zm_test.map", led, "medium"); !sr.OK {
		t.Errorf("a box of the mapper's Radiant is the mapper's: %+v", sr)
	}

	// The process started waits on the one that bakes, which shows the box.
	started := 0
	ctx := context.WithValue(t.Context(), pidKey{}, func(pid int) { started = pid })
	showBoxes(t, func(pid int) bool { return pid != other && pid != started })
	_ = os.Remove(led)
	t.Setenv("T7KB_FAKE_TOOL", "stuck-worker")
	sr := runLight(ctx, bin, "zm_test.map", led, "medium")
	if sr.OK || sr.Name != "light" || !slices.Equal(sr.Errors, []string{radiantExe + boxSays}) || sr.Seconds > 10 {
		t.Errorf("%+v", sr)
	}
	time.Sleep(200 * time.Millisecond)
	if left := radiants(); len(left) != 1 || left[0].PID != other {
		t.Errorf("the mapper's Radiant alone (pid %d) is left: %+v", other, left)
	}
}

func TestTheWatchSaysABoxOnceAndLeavesABuildsToIt(t *testing.T) {
	w, said := recordWatch(t, nil)
	pids := map[string][]int{linkerExe: {7}}
	w.PIDs = func(exe string) []int { return pids[exe] }
	title := "ASSERTION FAILURE... (this text is on the clipboard)"
	old := toolDialogs
	t.Cleanup(func() { toolDialogs = old })
	toolDialogs = func(int) []gamelog.Dialog { return []gamelog.Dialog{{Title: title, Text: "unhandled case 37"}} }
	says := func(what string, want ...string) {
		t.Helper()
		*said = nil
		w.Tick()
		if !slices.Equal(*said, want) {
			t.Errorf("%s: %q\nwant %q", what, *said, want)
		}
	}
	line := `linker_modtools.exe (pid 7) stopped on a message box and waits for an answer, "ASSERTION FAILURE...": unhandled case 37`
	says("a link from the Launcher", line)
	says("the same box, a look later")
	pids[linkerExe] = nil
	says("the box was closed")
	pids[linkerExe] = []int{7}
	says("the same assertion in a later link", line)

	w.boxes = nil
	w.Builds = func() []State {
		return []State{{Target: "zm_x", Kind: "usermap", Running: "link", Started: w.start.Add(-time.Hour)}}
	}
	says("a link of a build t7kb runs")

	pids = map[string][]int{radiantExe: {9}}
	says("Radiant's assertion", strings.NewReplacer(linkerExe, radiantExe, "pid 7", "pid 9").Replace(line))
	title = "Save changes?"
	says("a question of Radiant's to the mapper")
}
