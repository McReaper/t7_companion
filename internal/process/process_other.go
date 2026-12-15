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
