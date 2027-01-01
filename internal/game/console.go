package game

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/gamelog"
)

// How long the console gets to echo a line, how often the log is read, and
// when what the log says after a line is taken to be all of it: nothing it
// hadn't said for quiet, as a map may repeat a line for ever, or answerMax; variables so tests can wait less.
var (
	echoWait  = 1500 * time.Millisecond
	logPoll   = 50 * time.Millisecond
	quiet     = time.Second
	answerMax = 5 * time.Second
)

// probes is how many times the console is looked for, its key pressed before
// each: an even number, so a console never found is left as it was.
const probes = 4

// errConsole is a console that echoed nothing.
var errConsole = errors.New("the game's console took no line: nothing was run. Is the map still loading, or the game in a menu or a video that holds the keyboard?")

// Console is the open game's console, and the log that echoes it.
type Console struct {
	Window Window
	Log    *gamelog.Follower
}

// Run opens the console, types line in it and closes it: what the log says
// from the line's echo on, until it goes quiet.
func (c Console) Run(ctx context.Context, line string) ([]gamelog.Line, error) {
	after, err := c.enter(ctx, line)
	if err != nil {
		return nil, err
	}
	until, last, heard := time.Now().Add(answerMax), time.Now(), map[string]bool{}
	for time.Now().Before(until) && time.Since(last) < quiet {
		ls, err := c.Log.Next()
		if err != nil {
			return after, err
		}
		after = append(after, ls...)
		for _, l := range ls {
			if !heard[l.Text] {
				heard[l.Text], last = true, time.Now()
			}
		}
		if err := wait(ctx, logPoll); err != nil {
			return after, err
		}
	}
	return after, c.Window.ConsoleKey()
}

// Load types line, which loads a map, and leaves the console to the load, which
// closes it.
func (c Console) Load(ctx context.Context, line string) ([]gamelog.Line, error) {
	return c.enter(ctx, line)
}

// enter types line once the console is known to be open: nothing says whether
// it is, its key opens and closes it, and a line typed while it is closed is
// lost. The game's log echoes each line the console takes, as ]<line>, so a
// line that does nothing is typed first. It returns the log's lines after the
// echo.
func (c Console) enter(ctx context.Context, line string) ([]gamelog.Line, error) {
	for range probes {
		if err := c.Window.ConsoleKey(); err != nil {
			return nil, err
		}
		_, ok, err := c.echoed(ctx, fmt.Sprintf("/t7kb_ping %d", time.Now().UnixMilli()%1e6))
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		after, ok, err := c.echoed(ctx, line)
		if err == nil && !ok {
			err = fmt.Errorf("the console was open, but the log didn't echo %s within %s: read the log before typing it again", line, echoWait)
		}
		return after, err
	}
	return nil, errConsole
}

// echoed types line and waits for its echo: the log's lines after it.
func (c Console) echoed(ctx context.Context, line string) ([]gamelog.Line, bool, error) {
	if _, err := c.Log.Next(); err != nil { // what came before isn't an answer
		return nil, false, err
	}
	if err := c.Window.Type(line); err != nil {
		return nil, false, err
	}
	for until := time.Now().Add(echoWait); ; {
		ls, err := c.Log.Next()
		if err != nil {
			return nil, false, err
		}
		for i, l := range ls {
			if strings.EqualFold(l.Text, "]"+line) {
				return ls[i+1:], true, nil
			}
		}
		if time.Now().After(until) {
			return nil, false, nil
		}
		if err := wait(ctx, logPoll); err != nil {
			return nil, false, err
		}
	}
}

// Line is a console line as it must be typed: it starts with /, or the game
// takes it for chat and runs nothing.
func Line(s string) (string, error) {
	s = strings.TrimSpace(s)
	if strings.ContainsFunc(s, func(r rune) bool { return r < ' ' }) {
		return "", errors.New("one line at a time")
	}
	s = strings.TrimLeft(s, "/\\")
	if s == "" {
		return "", errors.New("no line to type")
	}
	return "/" + s, nil
}
