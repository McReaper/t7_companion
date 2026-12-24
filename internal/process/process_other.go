//go:build !windows

package process

import (
	"os/exec"
	"syscall"
	"time"
)

// Of are the processes of the executable: none here.
func Of(string) []Process { return nil }

// Alive reports whether the process pid still runs. Its start isn't looked at:
// builds run on Windows only.
func Alive(pid int, _ time.Time) bool {
	return pid > 0 && syscall.Kill(pid, 0) == nil
}

// Detach makes a command run on its own, in a session of its own, so it
// outlives the starting process.
func Detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
