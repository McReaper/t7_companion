// Package process finds programs that run by the name of their executable, and
// starts one of t7kb's own beside it. The mod tools and the game run on Windows
// only: elsewhere none of them is ever found.
package process

// Process is a running process and the one that started it.
type Process struct{ PID, Parent int }

// PIDs are the pids of the processes of the executable exe.
func PIDs(exe string) []int {
	var pids []int
	for _, p := range Of(exe) {
		pids = append(pids, p.PID)
	}
	return pids
}

// Runs reports whether a process of the executable exe runs.
func Runs(exe string) bool { return len(Of(exe)) > 0 }
