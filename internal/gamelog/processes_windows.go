package gamelog

import (
	"time"

	"golang.org/x/sys/windows"

	"github.com/McReaper/t7_companion/internal/process"
)

const gameExe = "BlackOps3.exe"

// Processes are the running game's processes, as a log watcher asks after them:
// each one is opened when first listed, so its exit code can still be read
// once it has ended.
type Processes struct {
	procs map[int]windows.Handle
}

// NewProcesses follows the game's processes.
func NewProcesses() *Processes { return &Processes{procs: map[int]windows.Handle{}} }

// Running are the pids of the game's processes.
func (g *Processes) Running() []int {
	pids := process.PIDs(gameExe)
	for _, pid := range pids {
		if _, ok := g.procs[pid]; !ok {
			h, _ := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
			g.procs[pid] = h
		}
	}
	return pids
}

// Dialogs are the dialogs the process shows, one line each, read as the run
// stage reads them: nothing is sent to the game until it shows one.
func (g *Processes) Dialogs(pid int) []string {
	return dialogLines(processWindows(pid))
}

// Exit is the exit code of a process Running listed, once it has ended; one
// that couldn't be opened ends with 0, unread.
func (g *Processes) Exit(pid int) (uint32, bool) {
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

// Started is when a process Running listed started.
func (g *Processes) Started(pid int) (time.Time, bool) {
	return process.StartOf(g.procs[pid])
}
