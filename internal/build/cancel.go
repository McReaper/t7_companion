package build

import (
	"context"
	"fmt"
	"os"
	"time"
)

// cancelled is the error of the stage Cancel ended.
const cancelled = "cancelled"

// How often a build looks whether Cancel asked it to end, and how long Cancel
// waits for it to; variables so tests can wait less.
var (
	cancelPoll = 500 * time.Millisecond
	cancelWait = 20 * time.Second
)

// cancelMark is the file that asks the build of a state to end.
func cancelMark(state string) string { return state + ".cancel" }

// Cancel ends the build of the target that runs, and returns its state once it
// has: the build's own process ends the tool it runs, so what the stage leaves
// is settled as after any failure.
func Cancel(o *Options, name string) (State, error) {
	s, path, err := stateOf(o, name)
	if err != nil {
		return State{}, err
	}
	if s.Done || s.Lost {
		return State{}, fmt.Errorf("no build of %s runs: its last one started %s has ended (status reads it)", name, s.Started.Local().Format("15:04"))
	}
	if err := os.WriteFile(cancelMark(path), nil, 0o644); err != nil {
		return State{}, err
	}
	for deadline := time.Now().Add(cancelWait); time.Now().Before(deadline); time.Sleep(cancelPoll) {
		if s, _, err = readState(path); err != nil || s.Done || s.Lost {
			return s, err
		}
	}
	return State{}, fmt.Errorf("asked the build of %s (pid %d) to end, but it hasn't after %s: read it with status", name, s.PID, cancelWait)
}

// cancellable is the context of a build, done once Cancel asks it to end; stop
// ends the looking for it.
func (t *tracker) cancellable() (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	if t == nil {
		return ctx, cancel
	}
	ctx = context.WithValue(ctx, pidKey{}, t.runsIn)
	ended := make(chan struct{})
	go func() {
		tick := time.NewTicker(cancelPoll)
		defer tick.Stop()
		for {
			select {
			case <-ended:
				return
			case <-tick.C:
				if _, err := os.Stat(cancelMark(t.path)); err == nil {
					cancel()
				}
			}
		}
	}()
	return ctx, func() {
		close(ended)
		cancel()
		_ = os.Remove(cancelMark(t.path))
	}
}
