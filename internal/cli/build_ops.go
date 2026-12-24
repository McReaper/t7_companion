package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/McReaper/t7_companion/internal/build"
	"github.com/McReaper/t7_companion/internal/process"
	"github.com/McReaper/t7_companion/internal/radiant"
)

// The build's entry points; tests swap them to see what each surface asks for.
var (
	buildRun    = build.RunTracked
	buildStart  = func(o *build.Options, name string) (build.State, error) { return build.Start(o, name, spawnBuild) }
	buildStatus = build.Status
	buildResume = build.Resume
	buildCancel = build.Cancel
)

// buildStarted is build's answer when it starts the build in the background.
type buildStarted struct {
	Started string   `json:"started"` // the target and its kind
	PID     int      `json:"pid"`
	Stages  []string `json:"stages"`
	Next    string   `json:"next"`
}

// buildStartedNext says where the build's verdict comes from.
const buildStartedNext = "the build runs on its own: the t7kb plugin's watch says each link and compile verdict, when the build ends and, after a run, that the map has loaded; " +
	"build with status reads how far it got, and its report once done; with cancel it ends"

// buildAsk is what build is asked instead of starting one in the background:
// to run it here, or to read or end the target's last one.
type buildAsk struct{ wait, status, cancel bool }

// buildOp is build's one operation, for both surfaces: by default it starts
// the build in the background and answers at once; with wait it runs it here
// and answers its report; with status it reads the state of the target's last
// build, and with cancel ends it. A build that compiles a map Radiant holds
// unsaved changes to is refused.
func buildOp(o *build.Options, name string, ask buildAsk, stdout io.Writer) (any, error) {
	if ask.cancel || ask.status {
		read := buildStatus
		if ask.cancel {
			read = buildCancel
		}
		s, err := read(o, name)
		s.Tools, s.Options, s.Last = "", build.Options{}, nil
		return s, err
	}
	if err := savedInRadiant(build.MapRead(o, name)); err != nil {
		return nil, err
	}
	if ask.wait {
		return buildRun(o, name, stdout)
	}
	s, err := buildStart(o, name)
	if err != nil {
		return nil, err
	}
	return buildStarted{Started: s.Target + " (" + s.Kind + ")", PID: s.PID, Stages: s.Planned, Next: buildStartedNext}, nil
}

// radiantAnswer bounds the look at the Radiants running before a build.
const radiantAnswer = 5 * time.Second

// savedInRadiant is an error when a Radiant holds changes to the map that its
// file lacks: the compile and the bake read the file, and would say ok without them. A
// Radiant that can't be asked (no bridge) stops no build.
func savedInRadiant(mapPath string) error {
	if mapPath == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), radiantAnswer)
	defer cancel()
	insts, _ := radiant.List(ctx, radiantMachine)
	for _, in := range insts {
		if in.State.Modified && radiant.SamePath(in.State.Map, mapPath) {
			return fmt.Errorf("the Radiant of pid %d has unsaved changes to %s, which the build wouldn't see: "+
				"save them (map_command File/Save) and build again", in.PID, filepath.Base(mapPath))
		}
	}
	return nil
}

// spawnBuild starts this binary on the build a state holds, detached, so it
// outlives the MCP server or the terminal that started it.
func spawnBuild(state string) (int, error) {
	exe, err := os.Executable()
	if err != nil {
		return 0, err
	}
	c := exec.Command(exe, "build", "--resume", state)
	process.Detach(c)
	if err := c.Start(); err != nil {
		return 0, err
	}
	pid := c.Process.Pid
	_ = c.Process.Release()
	return pid, nil
}
