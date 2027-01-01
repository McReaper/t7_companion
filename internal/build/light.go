package build

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/process"
)

const radiantExe = "radiant_modtools.exe"

// How long runLight waits for the .led, how often it looks, and the processes
// it finds; variables so tests can wait less and list their own.
var (
	lightTimeout = 30 * time.Minute
	lightPoll    = 2 * time.Second
	radiants     = func() []process.Process { return process.Of(radiantExe) }
)

// bake is a light bake under way.
type bake struct {
	cmd    *exec.Cmd
	exit   chan error        // how the process t7kb started ended
	before []process.Process // the Radiants running before it
	start  time.Time
	seen   bool  // one of its processes was seen running
	gone   int   // looks in a row that saw none
	said   *said // its output: why it exported nothing
}

// runLight launches the LED bake and waits by polling for the .led output —
// radiant_modtools detaches, so the end of the process started says nothing —
// until no process of the bake is left to write it.
func runLight(ctx context.Context, bin, mapSrc, led, quality string) StageResult {
	b := &bake{exit: make(chan error, 1), before: radiants(), start: time.Now()}
	prior := fileMTime(led)
	b.cmd = exec.Command(filepath.Join(bin, radiantExe), "-ledSilent", "+"+quality, "+localprobes", "+forceclean", "+recompute", mapSrc)
	b.cmd.Dir = bin
	started := b.hear()
	err := b.cmd.Start()
	started()
	if err != nil {
		return b.failed("could not launch radiant_modtools: " + err.Error())
	}
	runsIn(ctx, b.cmd.Process.Pid)
	go func() { b.exit <- b.cmd.Wait() }()

	name := filepath.Base(led)
	for time.Since(b.start) < lightTimeout {
		if mt := fileMTime(led); mt.After(prior) && mt.After(b.start) {
			return StageResult{Name: "light", OK: true, Seconds: b.seconds(), Note: "wrote " + name}
		}
		if b.died(ctx) {
			return b.failed(fmt.Sprintf("the bake's process ended after %.0f s without writing %s%s: %s",
				b.seconds(), name, b.exitCode(), whyNone(b.printed(), quality)))
		}
		select {
		case <-ctx.Done():
			b.kill()
			return b.failed(cancelled)
		case <-time.After(lightPoll):
		}
	}
	return b.failed("no " + name + " after " + lightTimeout.String() + " — radiant may have failed silently or the map has no lighting")
}

// died reports whether the bake's processes, once seen, are gone for two looks
// in a row: the process started ends once it has started the one that bakes. A
// Radiant the mapper opens meanwhile counts as the bake's, as nothing tells
// them apart for sure: the wait then lasts as long as it could.
func (b *bake) died(ctx context.Context) bool {
	running := slices.DeleteFunc(radiants(), func(p process.Process) bool { return slices.Contains(b.before, p) })
	switch {
	case len(running) > 0:
		b.seen, b.gone = true, 0
		if !slices.ContainsFunc(running, func(p process.Process) bool { return p.PID == b.cmd.Process.Pid }) {
			runsIn(ctx, running[0].PID)
		}
	case b.seen:
		b.gone++
	}
	return b.gone >= 2
}

// kill ends the process t7kb started and the ones it started: never another
// Radiant, which may hold the mapper's unsaved work.
func (b *bake) kill() {
	for _, p := range radiants() {
		if p.Parent == b.cmd.Process.Pid && !slices.Contains(b.before, p) {
			if proc, err := os.FindProcess(p.PID); err == nil {
				_ = proc.Kill()
			}
		}
	}
	_ = b.cmd.Process.Kill()
}

// exitCode is how the process t7kb started ended, "" when it ended well.
func (b *bake) exitCode() string {
	select {
	case err := <-b.exit:
		if err != nil {
			return " (" + err.Error() + ")"
		}
	default:
	}
	return ""
}

func (b *bake) seconds() float64 { return round1(time.Since(b.start).Seconds()) }

func (b *bake) failed(why string) StageResult {
	return StageResult{Name: "light", Seconds: b.seconds(), Errors: []string{why}}
}

// whyNone is why no .led came: what Radiant printed, unless that says it went
// well. It can print "LED Exported for <map>" and write nothing.
func whyNone(printed, quality string) string {
	if printed != "" && !strings.HasPrefix(printed, "LED Exported") {
		return printed
	}
	why := "it crashed, or the map has no lighting" + tryLower(quality)
	if printed != "" {
		why += fmt.Sprintf(" (Radiant printed %q all the same)", printed)
	}
	return why
}

// tryLower is what to try after a bake that died in high.
func tryLower(quality string) string {
	if quality == "high" {
		return ". high can run out of memory on a large map: try light=medium"
	}
	return ""
}

// said is what Radiant writes to its output.
type said struct {
	text bytes.Buffer // read once done closes
	done chan struct{}
}

// hear gives the bake's Radiant an output to write to. A pipe of our own: Wait
// would wait for one of exec's until the last process holding it ends.
func (b *bake) hear() (started func()) {
	r, w, err := os.Pipe()
	if err != nil {
		return func() {}
	}
	s := &said{done: make(chan struct{})}
	b.cmd.Stdout, b.said = w, s
	return func() {
		_ = w.Close()
		go func() {
			defer close(s.done)
			_, _ = io.Copy(&s.text, r)
			_ = r.Close()
		}()
	}
}

// printed is what the bake's Radiant, now gone, wrote to its output, on one
// line: "Error: Failed to export <map> because <why>". It is in no log.
func (b *bake) printed() string {
	if b.said == nil {
		return ""
	}
	select {
	case <-b.said.done:
		lines := strings.FieldsFunc(b.said.text.String(), func(r rune) bool { return r == '\r' || r == '\n' })
		return strings.Join(lines, " | ")
	case <-time.After(time.Second): // another process holds it
		return ""
	}
}
