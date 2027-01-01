package process

import (
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Of are the processes of the executable exe. One with no thread left is no
// process any more: a game that crashed can stay listed so for hours.
func Of(exe string) []Process {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	var out []Process
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		if pe.Threads > 0 && strings.EqualFold(windows.UTF16ToString(pe.ExeFile[:]), exe) {
			out = append(out, Process{PID: int(pe.ProcessID), Parent: int(pe.ParentProcessID)})
		}
	}
	return out
}

// StartOf is when the process an open handle is on started; ok is false when it
// can't be read.
func StartOf(h windows.Handle) (time.Time, bool) {
	var created, exited, kernel, user windows.Filetime
	if h == 0 || windows.GetProcessTimes(h, &created, &exited, &kernel, &user) != nil {
		return time.Time{}, false
	}
	return time.Unix(0, created.Nanoseconds()), true
}

// Alive reports whether the process pid still runs, and started by the time
// given: one that started later was given the pid of one that has ended.
func Alive(pid int, by time.Time) bool {
	if pid <= 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if at, ok := StartOf(h); ok && at.After(by) {
		return false
	}
	ev, err := windows.WaitForSingleObject(h, 0)
	return err == nil && ev == uint32(windows.WAIT_TIMEOUT)
}

// StartDetached starts exe on its own and returns its pid: out of the starting
// process's group so it outlives it, and out of its job when the job allows
// it, as an MCP server's host may close its job, and every process in it, when
// it exits. Its console is one no window shows: the console tools it runs
// share it, where a process with no console at all (DETACHED_PROCESS) would
// make Windows open a window for each of them.
func StartDetached(exe string, args ...string) (int, error) {
	start := func(flags uint32) (int, error) {
		c := exec.Command(exe, args...)
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW, HideWindow: true}
		if err := c.Start(); err != nil {
			return 0, err
		}
		pid := c.Process.Pid
		_ = c.Process.Release()
		return pid, nil
	}
	pid, err := start(windows.CREATE_BREAKAWAY_FROM_JOB)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) { // a job that forbids breakaway
		pid, err = start(0)
	}
	return pid, err
}
