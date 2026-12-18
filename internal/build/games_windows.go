package build

import (
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const gameExe = "BlackOps3.exe"

// Games are the running game's processes, as a log watcher asks after them:
// each one is opened when first listed, so its exit code can still be read
// once it has ended.
type Games struct {
	procs map[int]windows.Handle
}

// NewGames follows the game's processes.
func NewGames() *Games { return &Games{procs: map[int]windows.Handle{}} }

// Running are the pids of the game's processes.
func (g *Games) Running() []int {
	pids := pidsOf(gameExe)
	for _, pid := range pids {
		if _, ok := g.procs[pid]; !ok {
			h, _ := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
			g.procs[pid] = h
		}
	}
	return pids
}

// Runs reports whether a process of the executable exe runs.
func Runs(exe string) bool { return len(pidsOf(exe)) > 0 }

// pidsOf are the pids of the processes of the executable exe.
func pidsOf(exe string) []int {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	var pids []int
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		if strings.EqualFold(windows.UTF16ToString(pe.ExeFile[:]), exe) {
			pids = append(pids, int(pe.ProcessID))
		}
	}
	return pids
}

// Dialogs are the dialogs the process shows, one line each, read as the run
// stage reads them: nothing is sent to the game until it shows one.
func (g *Games) Dialogs(pid int) []string {
	return dialogLines(gameWindows(pid))
}

// Exit is the exit code of a process Running listed, once it has ended; one
// that couldn't be opened ends with 0, unread.
func (g *Games) Exit(pid int) (uint32, bool) {
	h, ok := g.procs[pid]
	if !ok {
		return 0, true
	}
	if h != 0 {
		if ev, err := windows.WaitForSingleObject(h, 0); err == nil && ev == uint32(windows.WAIT_TIMEOUT) {
			return 0, false
		}
	}
	var code uint32
	if h != 0 {
		_ = windows.GetExitCodeProcess(h, &code)
		_ = windows.CloseHandle(h)
	}
	delete(g.procs, pid)
	return code, true
}

// started is when the process pid started, and false when it doesn't run; a
// process whose start can't be read started at the zero time.
func started(pid int) (time.Time, bool) {
	if pid <= 0 {
		return time.Time{}, false
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return time.Time{}, false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if ev, err := windows.WaitForSingleObject(h, 0); err != nil || ev != uint32(windows.WAIT_TIMEOUT) {
		return time.Time{}, false
	}
	var created, exited, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) != nil {
		return time.Time{}, true
	}
	return time.Unix(0, created.Nanoseconds()), true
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
