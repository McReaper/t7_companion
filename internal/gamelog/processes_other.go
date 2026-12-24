//go:build !windows

package gamelog

import "time"

// Processes are the running game's processes: the game runs on Windows only.
type Processes struct{}

// NewProcesses follows the game's processes.
func NewProcesses() *Processes { return &Processes{} }

// Running are the pids of the game's processes: none here.
func (g *Processes) Running() []int { return nil }

// Dialogs are the dialogs the process shows: none here.
func (g *Processes) Dialogs(int) []string { return nil }

// Exit is the exit code of an ended process.
func (g *Processes) Exit(int) (uint32, bool) { return 0, true }

// Started is when a process started: none does here.
func (g *Processes) Started(int) (time.Time, bool) { return time.Time{}, false }
