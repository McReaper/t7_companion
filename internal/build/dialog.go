package build

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/gamelog"
)

// How often a stage looks for a message box of the tool it runs, and what the
// boxes of a process say; variables so tests can wait less and open one.
var (
	toolPoll    = time.Second
	toolDialogs = gamelog.ToolDialogs
)

// stopped is why a stage ended its tool: it had stopped on a message box, which
// nobody answers in a build. One line a box.
type stopped []string

func (s stopped) Error() string { return strings.Join(s, "; ") }

// boxesOf are the message boxes a tool's process has stopped on, nil for none.
func boxesOf(exe string, pid int) stopped {
	var out stopped
	for _, d := range toolDialogs(pid) {
		out = append(out, fmt.Sprintf("%s stopped on a message box, %s", exe, d))
	}
	return out
}

// endOnBox looks at the tool's process until ctx ends, and ends it with the
// message box it stops on as the cause.
func endOnBox(ctx context.Context, exe string, pid int, end context.CancelCauseFunc) {
	tick := time.NewTicker(toolPoll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if box := boxesOf(exe, pid); box != nil {
				end(box)
				return
			}
		}
	}
}

// lastSaid is how many of its last lines a tool ended on a box is quoted for:
// the box names the assertion, not the asset the tool was at.
const lastSaid = 5

// assertBegin starts the copy of the box's text in what a tool prints.
const assertBegin = "ASSERTBEGIN"

// tail are the last lines a tool printed before an assertion, "output: …" each.
func tail(out string) []string {
	out, _, _ = strings.Cut(out, assertBegin)
	var lines []string
	for l := range strings.Lines(strings.ReplaceAll(out, "\r", "\n")) {
		if l = stripColor(strings.TrimSpace(l)); l != "" {
			lines = append(lines, "output: "+l)
		}
	}
	return lines[max(0, len(lines)-lastSaid):]
}

// failedAssertion is in the title of the box of a failed assertion or sanity
// check: any other box of a Radiant is a question to the mapper, who is there.
const failedAssertion = "FAILURE"

// sayBoxes says, once, each message box a mod tool stopped on, whoever started
// it, and ends none: the tool waits on it, and writes no record. The box of a
// tool that a build t7kb runs is at is that build's to report.
func (w *RecordWatcher) sayBoxes() {
	if w.PIDs == nil {
		return
	}
	shown := map[string]bool{}
	for stage, exe := range map[string]string{"compile": compilerExe, "light": radiantExe, "link": linkerExe} {
		if slices.ContainsFunc(w.states, func(s State) bool { return !s.Done && !s.Lost && s.Running == stage }) {
			continue
		}
		for _, pid := range w.PIDs(exe) {
			for _, d := range toolDialogs(pid) {
				if exe == radiantExe && !strings.Contains(d.Title, failedAssertion) {
					continue
				}
				key := fmt.Sprint(pid, " ", d)
				if shown[key] = true; !w.boxes[key] {
					w.Out(nil, fmt.Sprintf("%s (pid %d) stopped on a message box and waits for an answer, %s", exe, pid, d))
				}
			}
		}
	}
	w.boxes = shown
}
