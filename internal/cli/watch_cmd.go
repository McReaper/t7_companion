package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/McReaper/t7_companion/internal/build"
	"github.com/McReaper/t7_companion/internal/gamelog"
	"github.com/McReaper/t7_companion/internal/install"
	"github.com/McReaper/t7_companion/internal/level"
	"github.com/McReaper/t7_companion/internal/process"
	"github.com/McReaper/t7_companion/internal/radiant"
)

// watchEvery is how often the watch looks at what it follows; a variable so
// tests can wait less.
var watchEvery = time.Second

// watchSettle is how long a build's records stay as they are before the watch
// reads them, and watchQuiet how long Radiant's console stays quiet before a
// burst of its errors is said; variables so tests can wait less.
var (
	watchSettle = 3 * time.Second
	watchQuiet  = 2 * time.Second
)

// toolRuns says whether a mod tool's process runs, and buildStates are the
// builds t7kb ran on an install; variables so tests can stand in.
var (
	toolRuns    = process.Runs
	buildStates = build.States
)

// source is one thing the watch follows: each tick reads what it gained and
// says what is worth saying.
type source interface{ Tick() }

func newWatchCmd() *cobra.Command {
	var toolsPath string
	c := &cobra.Command{Use: "watch", Short: "Say each problem the game has, each build's verdict and what Radiant reports as it happens, one line each, until stopped",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt)
			defer stop()
			return watch(ctx, toolsPath, c.OutOrStdout(), gameProcs(), toolRuns)
		}}
	c.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)")
	return c
}

// aboutVar, set to 1, has the watch write each line as JSON, with what it is
// about. The plugin sets it, to tell the agent each line concerns: a variable
// and not an option, which an older t7kb would refuse where it ignores this.
const aboutVar = "T7KB_WATCH_ABOUT"

// said is a line of the watch and what it is about, the closest first: a map
// or a mod by name, or "build:<target>" for a build t7kb ran, in lower case.
type said struct {
	About []string `json:"about"`
	Line  string   `json:"line"`
}

// sayTo writes each line to out, as text or, for aboutVar, as JSON.
func sayTo(out io.Writer) func([]string, string) {
	if os.Getenv(aboutVar) != "1" {
		return func(_ []string, line string) { fmt.Fprintln(out, line) }
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return func(about []string, line string) {
		s := said{About: []string{}, Line: line}
		for _, a := range about {
			s.About = append(s.About, strings.ToLower(a))
		}
		_ = enc.Encode(s)
	}
}

// watch says to out, as they happen, the game's problems, the verdict of each
// build the mod tools run and what each Radiant whose bridge runs reports,
// until ctx ends.
func watch(ctx context.Context, toolsPath string, out io.Writer, g gamelog.Game, runs func(string) bool) error {
	root, err := install.Game("", toolsPath)
	if err != nil {
		return err
	}
	say := sayTo(out)
	sources := []source{&gamelog.Watcher{Root: root, Game: g, Out: say}, radiantWatcher(toolsPath, say)}
	if tools, err := install.Tools(toolsPath); err == nil {
		sources = append(sources, &build.RecordWatcher{Root: tools, Runs: runs, Out: say, Settle: watchSettle,
			Builds: func() []build.State { return buildStates(tools) }})
	}
	t := time.NewTicker(watchEvery)
	defer t.Stop()
	for {
		for _, s := range sources {
			s.Tick()
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// radiantWatcher is what watches the Radiants, with the log of their consoles
// when the mod tools are known.
func radiantWatcher(toolsPath string, say func([]string, string)) *level.Watcher {
	w := &level.Watcher{Machine: radiantMachine, Out: say, Quiet: watchQuiet}
	if tools, err := install.Tools(toolsPath); err == nil {
		w.Console = radiant.ConsolePath(tools)
		w.Builds = func() []int { return build.Bakes(buildStates(tools)) }
	}
	return w
}
