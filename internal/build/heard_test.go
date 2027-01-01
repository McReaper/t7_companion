package build

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/radiant"
)

func TestTheBakesErrorsAreInItsResult(t *testing.T) {
	oldPoll, oldRadiants := lightPoll, radiants
	t.Cleanup(func() { lightPoll, radiants = oldPoll, oldRadiants })
	lightPoll = 50 * time.Millisecond
	if runtime.GOOS != "windows" {
		radiants = procRadiants
	}
	root := t.TempDir()
	bin, led, log := filepath.Join(root, "bin"), filepath.Join(root, "zm_test.led"), radiant.ConsolePath(root)
	if err := os.MkdirAll(filepath.Dir(log), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeTool(t, bin, radiantExe)
	t.Setenv("T7KB_FAKE_LED", led)
	const unheard = "what Radiant printed could not be read, so the bake may have warned of something: MTPlugins 1.2.0 or later writes it to " + radiant.ConsoleName
	others := "[12:00:00.000 t1] ==== RadiantPlugins host attached to Radiant, pid 1 ====\n[12:00:00.000 t1] radiant: ERROR: another Radiant's\n"
	for _, c := range []struct {
		name, mode, log, console string
		ok                       bool
		note                     string
		warnings                 []string
	}{
		{"errors, each kind once", "led", log, "Lightstate 1\nERROR: no shadow at 1 2 3\nERROR: no shadow at 4 5 6\nWARNING: empty map\n", true,
			"wrote zm_test.led; what Radiant printed is in " + radiant.ConsoleName, []string{"ERROR: no shadow at 1 2 3 (and 1 more like it: 4 5 6)", "WARNING: empty map"}},
		{"none", "led", log, "Lightstate 1\n", true, "wrote zm_test.led", nil},
		{"a bake that dies", "late", log, "ERROR: no memory\n", false, "what Radiant printed is in " + radiant.ConsoleName, []string{"ERROR: no memory"}},
		{"an older MTPlugins", "led", log, "", true, "wrote zm_test.led; " + unheard, nil},
		{"no MTPlugins", "led", "", "", true, "wrote zm_test.led; " + unheard, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			_ = os.Remove(led)
			writeFile(t, log, others)
			t.Setenv("T7KB_FAKE_TOOL", c.mode)
			t.Setenv("T7KB_FAKE_LOG", c.log)
			t.Setenv("T7KB_FAKE_CONSOLE", c.console)
			sr := runHeardLight(t.Context(), bin, "zm_test.map", led, "medium")
			if sr.OK != c.ok || sr.Note != c.note || !slices.Equal(sr.Warnings, c.warnings) {
				t.Errorf("%+v", sr)
			}
		})
	}
	if sr := runHeardLight(t.Context(), root, "zm_test.map", led, "medium"); sr.OK || sr.Note != "" || !strings.HasPrefix(sr.Errors[0], "could not launch") {
		t.Errorf("a Radiant that never ran has nothing to hear: %+v", sr)
	}
}

func TestBakesAreTheRadiantsOfBuildsUnderWay(t *testing.T) {
	light := State{Running: "light", Plan: []StagePlan{{Name: "compile", PID: 1}, {Name: "light", PID: 2}}}
	done, lost, link, early := light, light, light, light
	done.Done, lost.Lost, link.Running = true, true, "compile"
	early.Plan = []StagePlan{{Name: "light"}}
	if got := Bakes([]State{done, lost, link, early, light}); !slices.Equal(got, []int{2}) {
		t.Errorf("%v", got)
	}
}
