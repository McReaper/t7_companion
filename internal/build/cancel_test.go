package build

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCancelEndsTheBuildThatRuns(t *testing.T) {
	root, f := stateFixture(t, nil)
	oldPoll, oldWait := cancelPoll, cancelWait
	t.Cleanup(func() { cancelPoll, cancelWait = oldPoll, oldWait })
	cancelPoll, cancelWait = 10*time.Millisecond, 10*time.Second
	o := &Options{ToolsPath: root, Stages: "compile,link,run", Light: "medium"}
	if _, err := Cancel(o, "zm_test"); err == nil || !strings.Contains(err.Error(), "t7kb has run no build of zm_test") {
		t.Errorf("nothing to cancel: %v", err)
	}

	linking := make(chan struct{})
	prev := stageRunner
	stageRunner = func(ctx context.Context, label, dir, exe string, timeout time.Duration, v bool, out io.Writer, args ...string) StageResult {
		if label != "link" {
			return prev(ctx, label, dir, exe, timeout, v, out, args...)
		}
		close(linking)
		<-ctx.Done()
		return StageResult{Name: label, Errors: []string{cancelled}}
	}
	ran := make(chan Report)
	go func() {
		rep, err := RunTracked(o, "zm_test", io.Discard)
		if err != nil {
			t.Error(err)
		}
		ran <- rep
	}()
	<-linking
	s, err := Cancel(o, "zm_test")
	if err != nil || !s.Done || !s.Report.Cancelled || s.Report.OK || s.Report.FailedStage != "link" {
		t.Errorf("the state of the build it ended: %+v %v", s, err)
	}
	if rep := <-ran; !rep.Cancelled || len(rep.Stages) != 3 {
		t.Errorf("the build's own report: %+v", rep)
	}
	if slices.ContainsFunc(f.calls, func(c string) bool { return strings.HasPrefix(c, "run ") }) {
		t.Errorf("no stage runs after the cancelled one: %q", f.calls)
	}
	path, _ := statePath(root, false, "zm_test")
	if left, _ := filepath.Glob(path + ".*"); len(left) != 0 {
		t.Errorf("it leaves nothing beside the state: %q", left)
	}
	if _, err := Cancel(o, "zm_test"); err == nil || !strings.Contains(err.Error(), "no build of zm_test runs") {
		t.Errorf("the build has ended: %v", err)
	}
}

func TestCancelOfABuildThatDoesNotAnswer(t *testing.T) {
	root, _ := stateFixture(t, map[int]bool{4242: true})
	oldPoll, oldWait := cancelPoll, cancelWait
	t.Cleanup(func() { cancelPoll, cancelWait = oldPoll, oldWait })
	cancelPoll, cancelWait = 5*time.Millisecond, 50*time.Millisecond
	o := &Options{ToolsPath: root, Stages: "link", Light: "medium", SkipGDT: true}
	if _, err := Start(o, "zm_test", func(path string) (int, error) {
		s, _, _ := readState(path)
		s.PID = 4242
		return 4242, writeState(path, s)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := Cancel(o, "zm_test"); err == nil || !strings.Contains(err.Error(), "asked the build of zm_test (pid 4242) to end, but it hasn't after 50ms") {
		t.Errorf("%v", err)
	}
	path, _ := statePath(root, false, "zm_test")
	if _, err := os.Stat(cancelMark(path)); err != nil {
		t.Errorf("the build still finds what it was asked: %v", err)
	}

	// Its process ends, and the next build isn't the one cancelled.
	processAlive = func(pid int, _ time.Time) bool { return pid == os.Getpid() }
	if rep, err := RunTracked(o, "zm_test", io.Discard); err != nil || !rep.OK || rep.Cancelled {
		t.Errorf("the next build runs: %+v %v", rep, err)
	}
}

// A build cancelled between two stages starts no other.
func TestACancelledBuildStartsNoStage(t *testing.T) {
	root, f := stateFixture(t, nil)
	o := &Options{ToolsPath: root, Stages: "link", Light: "medium"}
	p, err := newBuildPlan(o, "zm_test", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	oldPoll := cancelPoll
	t.Cleanup(func() { cancelPoll = oldPoll })
	cancelPoll = 5 * time.Millisecond
	path := filepath.Join(t.TempDir(), "s.json")
	prev := stageRunner
	stageRunner = func(ctx context.Context, label, dir, exe string, timeout time.Duration, v bool, out io.Writer, args ...string) StageResult {
		writeFile(t, cancelMark(path), "")
		<-ctx.Done() // the tool ended well all the same
		return prev(ctx, label, dir, exe, timeout, v, out, args...)
	}
	rep := p.run(&tracker{path: path, s: State{Target: "zm_test"}})
	if rep.OK || !rep.Cancelled || rep.FailedStage != "link" || !slices.Equal(rep.Stages[1].Errors, []string{cancelled}) || len(f.calls) != 1 {
		t.Errorf("%+v after %q", rep, f.calls)
	}
}
