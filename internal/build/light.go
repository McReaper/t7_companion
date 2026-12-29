package build

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	seen   bool // one of its processes was seen running
	gone   int  // looks in a row that saw none
}

// runLight launches the LED bake and waits by polling for the .led output —
// radiant_modtools detaches, so the end of the process started says nothing —
// until no process of the bake is left to write it.
func runLight(ctx context.Context, bin, mapSrc, led, quality string) StageResult {
	b := &bake{exit: make(chan error, 1), before: radiants(), start: time.Now()}
	prior := fileMTime(led)
	b.cmd = exec.Command(filepath.Join(bin, radiantExe), "-ledSilent", "+"+quality, "+localprobes", "+forceclean", "+recompute", mapSrc)
	b.cmd.Dir = bin
	if err := b.cmd.Start(); err != nil {
		return b.failed("could not launch radiant_modtools: " + err.Error())
	}
	runsIn(ctx, b.cmd.Process.Pid)
	go func() { b.exit <- b.cmd.Wait() }()

	name := filepath.Base(led)
	for time.Since(b.start) < lightTimeout {
		if mt := fileMTime(led); mt.After(prior) && mt.After(b.start) {
			return StageResult{Name: "light", OK: true, Seconds: b.seconds(), Note: "wrote " + name}
		}
		if box := b.boxes(); box != nil {
			b.kill()
			return b.failed(box...)
		}
		if b.died(ctx) {
			return b.failed(fmt.Sprintf("the bake's process ended after %.0f s without writing %s%s: it crashed, or the map has no lighting%s",
				b.seconds(), name, b.exitCode(), tryLower(quality)))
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

// own are the bake's processes still running: the one t7kb started and the ones
// it started, never another Radiant, which is the mapper's.
func (b *bake) own() []int {
	var pids []int
	for _, p := range radiants() {
		if pid := b.cmd.Process.Pid; (p.PID == pid || p.Parent == pid) && !slices.Contains(b.before, p) {
			pids = append(pids, p.PID)
		}
	}
	return pids
}

// boxes are the message boxes the bake has stopped on, nil for none.
func (b *bake) boxes() []string {
	var out []string
	for _, pid := range b.own() {
		out = append(out, boxesOf(radiantExe, pid)...)
	}
	return out
}

// kill ends the bake's processes: another Radiant may hold the mapper's unsaved
// work.
func (b *bake) kill() {
	for _, pid := range b.own() {
		if proc, err := os.FindProcess(pid); err == nil {
			_ = proc.Kill()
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

func (b *bake) failed(why ...string) StageResult {
	return StageResult{Name: "light", Seconds: b.seconds(), Errors: why}
}

// tryLower is what to try after a bake that died in high.
func tryLower(quality string) string {
	if quality == "high" {
		return ". high can run out of memory on a large map: try light=medium"
	}
	return ""
}
