package build

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/install"
)

// What a build does unless asked otherwise.
const (
	DefaultStages = "compile,light,link"
	DefaultLight  = "medium"
)

// Options is one build: the target's install, which stages run, and how.
type Options struct {
	ToolsPath     string   `json:"tools_path,omitempty"`
	GamePath      string   `json:"game_path,omitempty"`
	Mod           bool     `json:"mod,omitempty"`
	Stages        string   `json:"stages,omitempty"` // DefaultStages unless asked otherwise
	OnlyEnts      bool     `json:"onlyents,omitempty"`
	Light         string   `json:"light,omitempty"` // DefaultLight
	Language      string   `json:"language,omitempty"`
	SkipGDT       bool     `json:"skip_gdt,omitempty"`
	GDTRebuild    bool     `json:"gdt_rebuild,omitempty"`
	FreshXpak     bool     `json:"fresh_xpak,omitempty"` // link: write the .xpak files from scratch
	Verbose       bool     `json:"-"`
	Dvars         []string `json:"dvars,omitempty"`          // run: name=value dvars to start the game with
	Modvars       []string `json:"modvars,omitempty"`        // run: name=value dvars the map's own script reads
	LauncherDvars bool     `json:"launcher_dvars,omitempty"` // run: also the Launcher's saved Dvar Options
}

// StageResult is what one stage did; Report.Stages lists them in pipeline order.
type StageResult struct {
	Name     string   `json:"name"`
	OK       bool     `json:"ok"`
	Seconds  float64  `json:"seconds"`
	Errors   []string `json:"errors,omitempty"`
	Note     string   `json:"note,omitempty"`
	Warnings []string `json:"warnings,omitempty"` // compile: cod2map's WARNING lines and .errlog; link: every ^3 entry of the errorlogs it wrote
	Missing  []string `json:"missing,omitempty"`  // link: looked up, found in no GDT, linked without
	output   string   // what the tool printed
	ended    bool     // t7kb ended the tool: cancelled, timed out, or stopped on a message box
}

// Report is a build's result: OK, or the stage that failed.
type Report struct {
	Target      string        `json:"target"`
	Kind        string        `json:"kind"`
	OK          bool          `json:"ok"`
	FailedStage string        `json:"failed_stage,omitempty"`
	Cancelled   bool          `json:"cancelled,omitempty"` // Cancel ended FailedStage
	Stages      []StageResult `json:"stages"`
}

// The stage runners, as variables so tests can drive runBuildReport's pipeline
// without the mod tools.
var (
	stageRunner = runStage
	lightRunner = runLight
	gameRunner  = runGame
)

// Run runs the mod-tools pipeline and returns the per-stage report. A
// non-nil error is only a preflight/validation failure (bad args, no tools path,
// tools not found) before any stage ran — stage failures are carried in the report
// (rep.OK / rep.FailedStage). stdout receives per-tool output only when o.verbose.
func Run(o *Options, name string, stdout io.Writer) (Report, error) {
	p, err := newBuildPlan(o, name, stdout)
	if err != nil {
		return Report{}, err
	}
	return p.run(nil), nil
}

// run runs the stages planned, in pipeline order, and stops at the first that
// fails, or that Cancel ends; t keeps the build's state as it goes.
func (p *buildPlan) run(t *tracker) Report {
	var stop func()
	p.ctx, stop = t.cancellable()
	defer stop()
	rep := Report{Target: p.name, Kind: p.target.Kind(), OK: true}
	stages := map[string]func() (StageResult, bool){"gdt": p.gdtStage, "compile": p.compileStage, "light": p.lightStage, "link": p.linkStage, "run": p.gameStage}
	for _, name := range p.planned() {
		t.running(name)
		sr := StageResult{Name: name, Errors: []string{cancelled}}
		if p.ctx.Err() == nil {
			sr, _ = stages[name]()
		}
		rep.Stages = append(rep.Stages, sr)
		if !sr.OK {
			rep.OK, rep.FailedStage, rep.Cancelled = false, sr.Name, p.ctx.Err() != nil
			break
		}
		t.ended(rep, false)
	}
	t.ended(rep, true)
	return rep
}

// planned are the stages the build runs, in pipeline order: gdtdb's first
// when a stage reads assets.
func (p *buildPlan) planned() []string {
	var out []string
	if p.runsGDT() {
		out = append(out, "gdt")
	}
	for _, s := range []string{"compile", "light", "link", "run"} {
		if p.stages[s] {
			out = append(out, s)
		}
	}
	return out
}

// buildPlan is a validated build: where the tools and game are, which stages
// run, and the map's source and outputs.
type buildPlan struct {
	ctx                 context.Context // done once Cancel ends the build
	o                   *Options
	name                string
	stdout              io.Writer
	tools, game, bin    string
	target              install.Target
	stages              map[string]bool
	quality             string
	mapSrc, d3dbsp, led string
	dvars               []dvar // the game's dvars, for the run stage
	modvars             []dvar // the ones the map's own script reads
	language            string // the link's, and why when it wasn't asked for
	languageNote        string
}

func newBuildPlan(o *Options, name string, stdout io.Writer) (*buildPlan, error) {
	if len(name) < 2 {
		return nil, fmt.Errorf("map/mod name %q is too short", name)
	}
	tools, err := install.Tools(o.ToolsPath)
	if err != nil {
		return nil, err
	}
	p := &buildPlan{ctx: context.Background(), o: o, name: name, stdout: stdout, tools: tools, bin: filepath.Join(tools, "bin")}
	if p.game, err = install.Game(o.GamePath, tools); err != nil {
		return nil, err
	}
	p.target = install.Target{Root: p.game, Name: name, Mod: o.Mod}
	if _, err := os.Stat(filepath.Join(p.bin, "linker_modtools.exe")); err != nil {
		return nil, fmt.Errorf("mod tools not found at %s — build needs a Windows BO3 mod-tools install", p.bin)
	}
	if p.stages, err = parseStages(o.Stages); err != nil {
		return nil, err
	}
	if p.quality, err = normalizeLight(o.Light); err != nil {
		return nil, err
	}
	if p.dvars, err = gameDvars(o); err != nil {
		return nil, err
	}
	if p.modvars, err = parseDvars("modvar", o.Modvars); err != nil {
		return nil, err
	}
	p.language, p.languageNote = linkLanguage(o.Language, p.game)
	p.mapSrc, p.d3dbsp, p.led = p.target.Source(), p.target.Compiled(".d3dbsp"), p.target.Compiled(".led")
	return p, nil
}

// MapRead is the .map a build compiles or bakes, "" for one that reads none or
// can't start.
func MapRead(o *Options, name string) string {
	p, err := newBuildPlan(o, name, io.Discard)
	if err != nil || o.Mod || !p.stages["compile"] && !p.stages["light"] {
		return ""
	}
	return p.mapSrc
}

// runsGDT reports whether gdtdb /update runs first, as the Launcher does
// before every build group that reads assets.
func (p *buildPlan) runsGDT() bool {
	return !p.o.SkipGDT && (p.stages["compile"] || p.stages["light"] || p.stages["link"])
}

// gdtStage runs gdtdb /update first, as the Launcher does before every build group.
func (p *buildPlan) gdtStage() (StageResult, bool) {
	if !p.runsGDT() {
		return StageResult{}, false
	}
	// Run gdtdb from its OWN directory, like the stock Launcher: it ties recorded asset paths to
	// its cwd, so a different cwd makes a Launcher-built db flag every asset as a phantom duplicate.
	gdtdbDir := filepath.Join(p.tools, "gdtdb")
	arg := "/update"
	if p.o.GDTRebuild {
		arg = "/rebuild" // recovery: /update does index GDTs edited outside APE (verified); this is for a db that lost everything
	}
	return stageRunner(p.ctx, "gdt", gdtdbDir, filepath.Join(gdtdbDir, "gdtdb.exe"), 10*time.Minute, p.o.Verbose, p.stdout, arg), true
}

// compileStage runs cod2map (maps only).
func (p *buildPlan) compileStage() (StageResult, bool) {
	if !p.stages["compile"] {
		return StageResult{}, false
	}
	if p.o.Mod {
		return stageSkipped("compile", "not applicable to a mod"), true
	}
	args := []string{"-platform", "pc", "-navmesh", "-navvolume"}
	if p.o.OnlyEnts {
		args = []string{"-platform", "pc", "-onlyents"}
	}
	args = append(args, "-loadFrom", p.mapSrc, p.d3dbsp)
	start := time.Now()
	sr := p.cod2map(args)
	switch {
	case !sr.ended && gdtLocked.MatchString(sr.output):
		sr.OK, sr.Errors, sr.Note = false, []string{gdtLockedError}, ""
	case !sr.OK:
	case !fileMTime(p.d3dbsp).After(start.Add(-2 * time.Second)): // cod2map exits 0 even when it skips navmesh; trust the .d3dbsp mtime
		sr.OK = false
		sr.Errors = append(sr.Errors, "cod2map reported success but "+filepath.Base(p.d3dbsp)+" was not written")
	default:
		sr.Note = "wrote " + filepath.Base(p.d3dbsp)
		compileVerdict(&sr, sr.output, strings.TrimSuffix(p.mapSrc, filepath.Ext(p.mapSrc))+".errlog", start)
	}
	if slices.ContainsFunc(sr.Errors, unnamedBrush.MatchString) {
		sr.Errors = append(sr.Errors, askMapCheck)
	}
	return sr, true
}

// cod2map runs cod2map, once more when it found the GDT database locked: it
// reads each material there, and an open Radiant holds the database for a
// moment after a GDT changed.
func (p *buildPlan) cod2map(args []string) StageResult {
	run := func() StageResult {
		return stageRunner(p.ctx, "compile", p.bin, filepath.Join(p.bin, "cod2map64.exe"), 15*time.Minute, p.o.Verbose, p.stdout, args...)
	}
	sr := run()
	if !sr.ended && gdtLocked.MatchString(sr.output) {
		first := sr.Seconds
		sr = run()
		sr.Seconds = round1(first + sr.Seconds)
	}
	return sr
}

// lightStage bakes the lighting (maps only).
func (p *buildPlan) lightStage() (StageResult, bool) {
	if !p.stages["light"] {
		return StageResult{}, false
	}
	if p.o.Mod {
		return stageSkipped("light", "not applicable to a mod"), true
	}
	return lightRunner(p.ctx, p.bin, p.mapSrc, p.led, p.quality), true
}

// gameStage starts the game on the build, and names the log it wrote.
func (p *buildPlan) gameStage() (StageResult, bool) {
	if !p.stages["run"] {
		return StageResult{}, false
	}
	start := time.Now()
	args := append(dvarArgs(withGameLog(p.dvars)), modvarArgs(p.modvars)...)
	sr := gameRunner(p.ctx, p.game, append(args, gameArgs(p.name, p.o.Mod)...))
	noteRunLog(&sr, p.game, p.name, start)
	return sr, true
}

// gameDvars are the dvars the run stage starts the game with: the Launcher's
// saved ones if asked, overridden by the explicit ones.
func gameDvars(o *Options) ([]dvar, error) {
	extra, err := parseDvars("dvar", o.Dvars)
	if err != nil {
		return nil, err
	}
	var base []dvar
	if o.LauncherDvars {
		if base, err = readLauncherDvars(); err != nil {
			return nil, err
		}
	}
	return mergeDvars(base, extra), nil
}

// outputGrace is how long a process the tool started may hold its output open
// after the tool has ended.
var outputGrace = 5 * time.Second

// runStage runs one tool to completion, capturing combined output, and returns a
// stageResult whose OK reflects the exit code and whose Errors hold any parsed
// error lines. dir is the working directory (cwd=bin for the mod tools).
func runStage(ctx context.Context, label, dir, exe string, timeout time.Duration, verbose bool, stdout io.Writer, args ...string) StageResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ctx, end := context.WithCancelCause(ctx)
	defer end(nil)

	c := exec.CommandContext(ctx, exe, args...)
	c.Dir = dir
	c.WaitDelay = outputGrace
	var buf bytes.Buffer
	if verbose {
		fmt.Fprintf(stdout, "» %s %s\n", filepath.Base(exe), strings.Join(args, " "))
		c.Stdout = io.MultiWriter(&buf, stdout)
		c.Stderr = io.MultiWriter(&buf, stdout)
	} else {
		c.Stdout = &buf
		c.Stderr = &buf
	}

	err := c.Start()
	if err == nil {
		runsIn(ctx, c.Process.Pid)
		go endOnBox(ctx, filepath.Base(exe), c.Process.Pid, end)
		err = c.Wait()
	}
	sr := StageResult{Name: label, Seconds: round1(time.Since(start).Seconds()), output: buf.String()}
	var box stopped
	switch {
	case errors.As(context.Cause(ctx), &box):
		sr.ended, sr.Errors = true, append(box, tail(buf.String())...)
	case ctx.Err() == context.DeadlineExceeded:
		sr.ended = true
		sr.Errors = []string{fmt.Sprintf("timed out after %s", timeout)}
	case ctx.Err() != nil:
		sr.ended, sr.Errors = true, []string{cancelled}
	case err != nil && !errors.Is(err, exec.ErrWaitDelay): // it ended well, a process it started still holding its output
		sr.Errors = failureLines(buf.String(), err)
	default:
		sr.OK = true
		if e := extractErrors(buf.String()); len(e) > 0 {
			sr.Note = e[0] // a non-fatal ERROR/WARNING the tool logged but still exited 0 on
		}
	}
	return sr
}

func stageSkipped(name, why string) StageResult {
	return StageResult{Name: name, OK: true, Note: "skipped (" + why + ")"}
}

// extractErrors pulls the actionable error lines out of a tool's noisy output:
// the linker's UNRECOVERABLE/SCRIPT/ERR(...) lines and any ERROR:/unresolved
// external, with Quake-style ^N color codes stripped. Capped so the summary
// stays compact.
func extractErrors(out string) []string {
	var errs []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(out, "\n") {
		t := stripColor(strings.TrimSpace(strings.ReplaceAll(raw, "\r", "")))
		if t == "" {
			continue
		}
		low := strings.ToLower(t)
		hit := strings.Contains(t, "UNRECOVERABLE ERROR") ||
			strings.HasPrefix(t, "ERROR:") ||
			strings.Contains(t, "SCRIPT ERROR") ||
			strings.HasPrefix(t, "ERR(") ||
			strings.Contains(low, "error linking") ||
			strings.Contains(low, "unresolved external") ||
			strings.Contains(low, "could not find scriptparsetree")
		if hit && !seen[t] {
			seen[t] = true
			errs = append(errs, t)
			if len(errs) >= 8 {
				break
			}
		}
	}
	return errs
}

// unknownFailure ends a failed tool's result when no line of its output
// matched extractErrors: the patterns t7kb knows are incomplete, and the fix
// for that is upstream.
const unknownFailure = "no line of this output matched an error t7kb knows: once you find the cause, " +
	"offer the user t7kb:contribute to teach t7kb's build tool this error"

// failureLines is what a failed tool said: its actionable error lines or,
// when none matches, its whole console output — an unknown message still
// reaches the agent — then the exit status and unknownFailure.
func failureLines(out string, err error) []string {
	if errs := extractErrors(out); len(errs) > 0 {
		return errs
	}
	var lines []string
	for _, raw := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		if l := stripColor(strings.TrimSpace(raw)); l != "" {
			lines = append(lines, l)
		}
	}
	return append(lines, err.Error(), unknownFailure)
}

func stripColor(s string) string {
	if !strings.Contains(s, "^") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '^' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func parseStages(s string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(strings.ToLower(p))
		if p == "" {
			continue
		}
		switch p {
		case "compile", "light", "link", "run":
			out[p] = true
		default:
			return nil, fmt.Errorf("unknown stage %q (want compile,light,link,run)", p)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no stages selected")
	}
	return out, nil
}

func normalizeLight(q string) (string, error) {
	switch strings.ToLower(q) {
	case "low", "medium", "high":
		return strings.ToLower(q), nil
	default:
		return "", fmt.Errorf("light quality %q must be low, medium, or high", q)
	}
}

func fileMTime(path string) time.Time {
	if fi, err := os.Stat(path); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

func round1(f float64) float64 { return float64(int(f*10+0.5)) / 10 }
