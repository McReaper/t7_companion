package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/McReaper/t7_companion/internal/build"
	"github.com/McReaper/t7_companion/internal/radiant"
)

// The build's entry points; tests swap them to see what each surface asks for.
var (
	buildRun     = build.RunTracked
	buildStart   = func(o *build.Options, name string) (build.State, error) { return build.Start(o, name, spawnBuild) }
	buildStatus  = build.Status
	buildResume  = build.Resume
	buildMapRead = build.MapRead
)

// buildStarted is build's answer when it starts the build in the background.
type buildStarted struct {
	Started string   `json:"started"` // the target and its kind
	PID     int      `json:"pid"`
	Stages  []string `json:"stages"`
	Warning string   `json:"warning,omitempty"` // see unsavedMap
	Next    string   `json:"next"`
}

// builtReport is build's answer with wait: its report, and the warning said
// before it ran.
type builtReport struct {
	build.Report
	Warning string `json:"warning,omitempty"` // see unsavedMap
}

// buildStartedNext says where the build's verdict comes from.
const buildStartedNext = "the build runs on its own: the t7kb plugin's watch says each link and compile verdict, when the build ends " +
	"and, with run, when the map has loaded, clean or not: end your turn and wait for that line, and call game_log only on a problem it reports; " +
	"build with status reads how far it got, and its report once done"

// buildOp is build's one operation, for both surfaces: by default it starts
// the build in the background and answers at once; with wait it runs it here
// and answers its report; with status it reads the state of the target's last
// build. A build that reads a .map Radiant holds unsaved changes to runs, and
// its answer warns of them.
func buildOp(ctx context.Context, o *build.Options, name string, wait, status bool, stdout io.Writer) (any, error) {
	if status {
		s, err := buildStatus(o, name)
		s.Tools, s.Options = "", build.Options{}
		return s, err
	}
	warning := unsavedMap(ctx, buildMapRead(o, name))
	if wait {
		rep, err := buildRun(o, name, stdout)
		return builtReport{rep, warning}, err
	}
	s, err := buildStart(o, name)
	if err != nil {
		return nil, err
	}
	return buildStarted{Started: s.Target + " (" + s.Kind + ")", PID: s.PID, Stages: s.Planned, Warning: warning, Next: buildStartedNext}, nil
}

// unsavedMap warns when a Radiant holds unsaved changes to the .map a build
// reads: the build compiles or lights the file as last saved, without them.
// The build still runs, as the work is the mapper's to save; with no Radiant,
// or none running the bridge, it says nothing.
func unsavedMap(ctx context.Context, mapFile string) string {
	if mapFile == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	insts, _ := radiant.List(ctx, radiantMachine)
	for _, in := range insts {
		if in.State.Modified && radiant.SamePath(in.State.Map, mapFile) {
			return fmt.Sprintf("the Radiant of pid %d has unsaved changes to %s: this build reads the map as last saved, without them; "+
				"save them (map_command File/Save) and build again to include them", in.PID, in.State.Map)
		}
	}
	return ""
}

// spawnBuild starts this binary on the build a state holds, detached, so it
// outlives the MCP server or the terminal that started it.
func spawnBuild(state string) (int, error) {
	exe, err := os.Executable()
	if err != nil {
		return 0, err
	}
	c := exec.Command(exe, "build", "--resume", state)
	build.Detach(c)
	if err := c.Start(); err != nil {
		return 0, err
	}
	pid := c.Process.Pid
	_ = c.Process.Release()
	return pid, nil
}
