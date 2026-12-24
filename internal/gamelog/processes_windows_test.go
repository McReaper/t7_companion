package gamelog

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// A stand-in game's start, read as game_log compares it to the log's time.
func TestProcessesSayWhenTheGameStartedAndHowItEnded(t *testing.T) {
	c := exec.Command(standInGame(t), "-test.run=^TestStandInGame$")
	c.Env = append(os.Environ(), standInEnv+"=1")
	before := time.Now()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	after := time.Now()

	g := NewProcesses()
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
	if d := g.Dialogs(c.Process.Pid); d != nil {
		t.Errorf("it shows no dialog: %q", d)
	}
	if code, ended := g.Exit(c.Process.Pid); ended {
		t.Errorf("it still runs: ended with %d", code)
	}
	_ = c.Process.Kill()
	_ = c.Wait()
	if code, ended := g.Exit(c.Process.Pid); !ended || code != 1 {
		t.Errorf("killed, it ended with 1: %d %v", code, ended)
	}
	if code, ended := g.Exit(c.Process.Pid); !ended || code != 0 {
		t.Errorf("a process no longer followed ended, its code unread: %d %v", code, ended)
	}
}

const standInEnv = "T7KB_STAND_IN_GAME"

// TestStandInGame is what the stand-in game runs: nothing, until it is ended.
func TestStandInGame(t *testing.T) {
	if os.Getenv(standInEnv) != "" {
		time.Sleep(time.Minute)
	}
}

// standInGame is this test binary under the game's name.
func standInGame(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), gameExe)
	if err := os.WriteFile(exe, b, 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}
