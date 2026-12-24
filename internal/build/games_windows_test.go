package build

import (
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"
)

// After a restart of Windows a build's pid can be another program's: that one
// started later than the build could have.
func TestAliveTellsAReusedPid(t *testing.T) {
	now := time.Now()
	if !alive(os.Getpid(), now) || alive(os.Getpid(), now.Add(-24*time.Hour)) {
		t.Error("this process runs, and didn't yesterday")
	}
}

// A stand-in game's start, read as game_log compares it to the log's time.
func TestGamesSayWhenAProcessStarted(t *testing.T) {
	c := exec.Command(fakeTool(t, t.TempDir(), gameExe))
	t.Setenv("T7KB_FAKE_TOOL", "stuck")
	before := time.Now()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	after := time.Now()

	g := NewGames()
	if !slices.Contains(g.Running(), c.Process.Pid) {
		t.Fatal("the stand-in game isn't listed")
	}
	at, ok := g.Started(c.Process.Pid)
	if !ok || at.Before(before.Add(-time.Second)) || at.After(after.Add(time.Second)) {
		t.Errorf("started %s %v, want between %s and %s", at, ok, before, after)
	}
	if _, ok := g.Started(-1); ok {
		t.Error("a process Running never listed has no start")
	}
}
