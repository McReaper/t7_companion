package gamelog

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// window is a visible top-level window of the game.
type window struct {
	Class, Title string
	Controls     []control // its child controls that have text, in Windows' order
}

// control is a window's child control: a message box's message is a Static
// control's text, its answers Buttons'.
type control struct{ Class, Text string }

// The window classes read: what every message box is, and the
// console the game opens beside a fatal error, holding its log.
const (
	dialogClass  = "#32770"
	consoleClass = "CoD Black Ops III WinConsole"
)

// consoleLines is how many of the console's last lines a dialog's report
// carries: the context of an error the dialog states in one line.
const consoleLines = 5

// DialogErrors is what the dialogs of the game's process pid say, nil when it
// shows none, for whoever started it: a fatal error is one, and so is a
// question, and the game waits on either.
func DialogErrors(pid int) []string { return dialogErrors(processWindows(pid)) }

// dialogErrors is what the game's dialogs say, nil when it shows none: each
// one's title, message and buttons, then the last lines of the console the
// game opens beside a fatal error.
func dialogErrors(ws []window) []string {
	out := dialogLines(ws)
	if out == nil {
		return nil
	}
	var console []string
	for _, w := range ws {
		if w.Class == consoleClass {
			for _, c := range w.Controls {
				console = append(console, strings.Split(c.Text, "\n")...)
			}
		}
	}
	return append(out, consoleTail(console, out)...)
}

// Dialog is a message box a process shows: its title, and what it says.
type Dialog struct{ Title, Text string }

// clipboardNote is what the mod tools add to the title of an assertion's box.
// The clipboard is the user's: a box is read from its window alone.
const clipboardNote = " (this text is on the clipboard)"

func (d Dialog) String() string {
	return strings.TrimSpace(fmt.Sprintf("%q: %s", strings.TrimSuffix(d.Title, clipboardNote), d.Text))
}

// ToolDialogs are the message boxes of a mod tool's process, nil when it shows
// none: a tool states a failed assertion in one, and waits on its answer.
func ToolDialogs(pid int) []Dialog { return toolDialogs(processWindows(pid)) }

// exeLine is the line of an assertion that gives the tool's own path.
var exeLine = regexp.MustCompile(`(?m)^[A-Za-z]:\\.*\.exe\s*$`)

func toolDialogs(ws []window) []Dialog {
	var out []Dialog
	for _, w := range ws {
		if w.Class == dialogClass {
			for i, c := range w.Controls {
				w.Controls[i].Text = exeLine.ReplaceAllString(c.Text, "")
			}
			text, _ := w.said()
			out = append(out, Dialog{w.Title, text})
		}
	}
	return out
}

// dialogLines are the game's dialogs, one line each.
func dialogLines(ws []window) []string {
	var out []string
	for _, w := range ws {
		if w.Class == dialogClass {
			out = append(out, dialogLine(w))
		}
	}
	return out
}

// dialogLine is a dialog in one line: `the game opened a dialog, "Erreur
// fatale": ERROR: Could not find zone 'fr_zm_x' [OK]`.
func dialogLine(w window) string {
	text, buttons := w.said()
	return strings.TrimSpace(fmt.Sprintf("the game opened a dialog, %q: %s %s", w.Title, text, buttons))
}

// said is what a dialog's controls say, in one line each: its message, and
// its buttons in brackets.
func (w window) said() (message, answers string) {
	var text, buttons []string
	for _, c := range w.Controls {
		t := strings.Join(strings.Fields(c.Text), " ")
		if c.Class == "Button" {
			buttons = append(buttons, "["+strings.ReplaceAll(t, "&", "")+"]") // "&Oui": & marks the key that presses it
		} else if t != "" {
			text = append(text, t)
		}
	}
	return strings.Join(text, " "), strings.Join(buttons, " ")
}

// consoleTail is the console's last consoleLines non-empty lines, as
// "console: …", leaving out the ones a dialog already says.
func consoleTail(lines, said []string) []string {
	var out []string
	for i := len(lines) - 1; i >= 0 && len(out) < consoleLines; i-- {
		l := strings.TrimSpace(lines[i])
		if l != "" && !saidIn(l, said) {
			out = append(out, "console: "+l)
		}
	}
	slices.Reverse(out)
	return out
}

func saidIn(l string, said []string) bool {
	for _, s := range said {
		if strings.Contains(s, l) {
			return true
		}
	}
	return false
}
