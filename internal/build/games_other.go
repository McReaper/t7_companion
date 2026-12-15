//go:build !windows

package build

import (
	"os/exec"
	"syscall"
	"time"
)

// Games are the running game's processes: the game runs on Windows only.
type Games struct{}

// NewGames follows the game's processes.
func NewGames() *Games { return &Games{} }

// Running are the pids of the game's processes: none here.
func (g *Games) Running() []int { return nil }

// Dialogs are the dialogs the process shows: none here.
func (g *Games) Dialogs(int) []string { return nil }

// Exit is the exit code of an ended process.
func (g *Games) Exit(int) (uint32, bool) { return 0, true }

// Runs reports whether a process of the executable runs: the mod tools run on
// Windows only.
func Runs(string) bool { return false }

// started is when the process pid started, and false when it doesn't run.
// Builds run on Windows only: here the start is unknown, the zero time.
func started(pid int) (time.Time, bool) {
	return time.Time{}, pid > 0 && syscall.Kill(pid, 0) == nil
}

// StartDetached starts exe in a session of its own, so it outlives the
// starting process, and returns its pid.
func StartDetached(exe string, args ...string) (int, error) {
	c := exec.Command(exe, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return 0, err
	}
	pid := c.Process.Pid
	_ = c.Process.Release()
	return pid, nil
}
