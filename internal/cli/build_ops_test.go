package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/build"
	"github.com/McReaper/t7_companion/internal/radiant/radianttest"
)

// standInBuild replaces the build's entry points: each records what it was
// asked, and answers as a build of zm_x would.
func standInBuild(t *testing.T) *[]string {
	t.Helper()
	oldRun, oldStart, oldStatus, oldResume, oldMapRead := buildRun, buildStart, buildStatus, buildResume, buildMapRead
	t.Cleanup(func() {
		buildRun, buildStart, buildStatus, buildResume, buildMapRead = oldRun, oldStart, oldStatus, oldResume, oldMapRead
	})
	buildMapRead = func(*build.Options, string) string { return "" }
	var calls []string
	buildRun = func(_ *build.Options, name string, _ io.Writer) (build.Report, error) {
		calls = append(calls, "wait "+name)
		return build.Report{Target: name, Kind: "usermap", OK: true, Stages: []build.StageResult{{Name: "link", OK: true}}}, nil
	}
	buildStart = func(_ *build.Options, name string) (build.State, error) {
		calls = append(calls, "start "+name)
		return build.State{Target: name, Kind: "usermap", PID: 42, Planned: []string{"gdt", "link"}}, nil
	}
	buildStatus = func(_ *build.Options, name string) (build.State, error) {
		calls = append(calls, "status "+name)
		return build.State{Tools: "C:/bo3", Target: name, Kind: "usermap", PID: 42, Started: time.Unix(0, 0), Running: "link",
			Options: build.Options{Stages: "link"}}, nil
	}
	buildResume = func(path string, _ io.Writer) (build.Report, error) {
		calls = append(calls, "resume "+path)
		return build.Report{}, nil
	}
	return &calls
}

func TestBuildStartsWaitsOrReadsItsStatusOnBothSurfaces(t *testing.T) {
	calls := standInBuild(t)
	run := func(args ...string) string {
		t.Helper()
		root := newRootCmd()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(append([]string{"build"}, args...))
		if err := root.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	if out := run("zm_x"); !strings.Contains(out, `"started": "zm_x (usermap)"`) || !strings.Contains(out, `"pid": 42`) || !strings.Contains(out, "plugin's watch") {
		t.Errorf("the default starts the build and says where its verdict comes from: %s", out)
	}
	if out := run("zm_x", "--wait"); !strings.Contains(out, "build OK") {
		t.Errorf("--wait prints the report: %s", out)
	}
	out := run("zm_x", "--status")
	if !strings.Contains(out, `"running": "link"`) || strings.Contains(out, "C:/bo3") || strings.Contains(out, "options") {
		t.Errorf("--status reads the state, without its install or options: %s", out)
	}
	run("--resume", "state.json")
	for _, args := range []map[string]any{{"name": "zm_x"}, {"name": "zm_x", "wait": true}, {"name": "zm_x", "status": true}} {
		res := callBuildTool(t, args)
		var v map[string]any
		if res.IsError || json.Unmarshal([]byte(resultText(res)), &v) != nil {
			t.Errorf("%v: %s", args, resultText(res))
		}
	}
	want := "start zm_x|wait zm_x|status zm_x|resume state.json|start zm_x|wait zm_x|status zm_x"
	if got := strings.Join(*calls, "|"); got != want {
		t.Errorf("each surface asks for the same:\n got %s\nwant %s", got, want)
	}
	root := newRootCmd()
	root.SetOut(io.Discard)
	root.SetArgs([]string{"build"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "needs the map's or mod's name") {
		t.Errorf("no name: %v", err)
	}
}

func TestBuildStartErrorsAreTheToolsErrors(t *testing.T) {
	standInBuild(t)
	buildStart = func(*build.Options, string) (build.State, error) {
		return build.State{}, errString("a build of zm_x runs already")
	}
	if res := callBuildTool(t, map[string]any{"name": "zm_x"}); !res.IsError || !strings.Contains(resultText(res), "runs already") {
		t.Errorf("a refused start is a tool error: %s", resultText(res))
	}
}

// spawnedChild marks a process a test spawned as t7kb: TestMain ends it at
// once, as the test binary would otherwise run every test again, spawning in
// turn.
const spawnedChild = "T7KB_TEST_SPAWNED_CHILD"

func TestMain(m *testing.M) {
	if os.Getenv(spawnedChild) == "1" {
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// The detached build is this binary again, on the state: here the test
// binary, which TestMain ends at once.
func TestSpawnBuildStartsADetachedProcess(t *testing.T) {
	t.Setenv(spawnedChild, "1")
	pid, err := spawnBuild("no-state.json")
	if err != nil || pid <= 0 {
		t.Errorf("spawned %d: %v", pid, err)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

// A build that reads a .map Radiant holds unsaved changes to still runs, and
// both surfaces warn that the changes aren't in it.
func TestBuildWarnsOfUnsavedChangesRadiantHolds(t *testing.T) {
	calls := standInBuild(t)
	const zmX = `C:\bo3\map_source\zm\zm_x.map`
	reads := zmX
	buildMapRead = func(*build.Options, string) string { return reads }
	f := radianttest.New(40, `c:/BO3/map_source/zm/zm_x.map`)
	onMachine(t, f)
	f.Update(func(f *radianttest.Fake) { f.Modified = true })
	want := "the Radiant of pid 40 has unsaved changes to c:/BO3/map_source/zm/zm_x.map: this build reads the map as last saved, without them; " +
		"save them (map_command File/Save) and build again to include them"

	res := callBuildTool(t, map[string]any{"name": "zm_x"})
	var started buildStarted
	if err := json.Unmarshal([]byte(resultText(res)), &started); err != nil || started.Warning != want {
		t.Errorf("the started build warns:\n%s\nwant %q", resultText(res), want)
	}
	res = callBuildTool(t, map[string]any{"name": "zm_x", "wait": true})
	if text := resultText(res); res.IsError || !strings.Contains(text, `"warning": "`+want+`"`) || !strings.Contains(text, `"target": "zm_x"`) {
		t.Errorf("the report warns beside the build's fields: %s", text)
	}
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"build", "zm_x", "--wait"})
	if err := root.Execute(); err != nil || !strings.Contains(out.String(), "build OK") || !strings.Contains(out.String(), "warning: "+want) {
		t.Errorf("the CLI prints the warning after the report: %v\n%s", err, out.String())
	}
	if got := strings.Join(*calls, "|"); got != "start zm_x|wait zm_x|wait zm_x" {
		t.Errorf("each build ran all the same: %s", got)
	}

	for _, tc := range []struct {
		why      string
		reads    string
		modified bool
	}{
		{"saved", zmX, false},
		{"another map's changes", `C:\bo3\map_source\zm\zm_y.map`, true},
		{"a build that reads no .map", "", true},
	} {
		reads = tc.reads
		f.Update(func(f *radianttest.Fake) { f.Modified = tc.modified })
		if text := resultText(callBuildTool(t, map[string]any{"name": "zm_x"})); strings.Contains(text, "warning") {
			t.Errorf("%s: no warning, got %s", tc.why, text)
		}
	}
}
