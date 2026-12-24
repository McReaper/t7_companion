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

// Started is when a process started: none does here.
func (g *Games) Started(int) (time.Time, bool) { return time.Time{}, false }

// Runs reports whether a process of the executable runs: the mod tools run on
// Windows only.
func Runs(string) bool { return false }

// processesOf are the processes of the executable: none here.
func processesOf(string) []process { return nil }

// alive reports whether the process pid still runs. Its start isn't looked at:
// builds run on Windows only.
func alive(pid int, _ time.Time) bool {
	return pid > 0 && syscall.Kill(pid, 0) == nil
}

// Detach makes a command run on its own, in a session of its own, so it
// outlives the starting process.
func Detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
