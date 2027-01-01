package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/game"
	"github.com/McReaper/t7_companion/internal/gamelog"
	"github.com/McReaper/t7_companion/internal/install"
)

// gameFind is the open game's window, as game.Find; a variable so tests can
// stand in.
var gameFind = game.Find

// How long the tools wait on the open game, as variables so tests can wait
// less: for a map to load, for the text game_view starts on, and how often they
// look.
var (
	gameLoadMax  = 5 * time.Minute
	gameAfterMax = 2 * time.Minute
	gameLook     = 200 * time.Millisecond
)

// inMenu: each of the four loads tried from the menu stopped the game on a
// fatal error, a usermap's and a stock map's under a mod.
const inMenu = "the game is in its menu, where loading a map from the console stops it on a fatal error: close it and start it on the map " +
	"(t7kb:build's run), or ask the user to load the map from the menu"

const noGame = "no game is open: t7kb:build's run starts one (stages \"run\"); ask the user before the first start of a session"

// openGame is the game the user has open, that answers.
type openGame struct {
	root   string
	window game.Window
	procs  gamelog.Game
}

// openedGame finds the open game: an error when there is none, or when it is
// stopped on a dialog, which no picture and no line gets it out of.
func openedGame(toolsPath string) (*openGame, error) {
	root, err := install.Game("", toolsPath)
	if err != nil {
		return nil, err
	}
	w, pid := gameFind()
	if pid == 0 {
		return nil, errors.New(noGame)
	}
	g := &openGame{root: root, window: w, procs: gameProcs()}
	if err := g.stopped(pid); err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("BlackOps3.exe runs (pid %d) but shows no window of its own: it is starting, or it plays inside Radiant "+
			"(MTPlugins' Play Test), where these tools don't reach it", pid)
	}
	return g, nil
}

// stopped is an error when the game is stopped on a dialog, or has ended.
func (g *openGame) stopped(pid int) error {
	if !slices.Contains(g.procs.Running(), pid) {
		return fmt.Errorf("the game (pid %d) has closed", pid)
	}
	if d := g.procs.Dialogs(pid); len(d) > 0 {
		said := strings.ReplaceAll(strings.Join(d, "; "), "\x15", "") // the engine's mark of a developer error
		return fmt.Errorf("the game is stopped, and waits on the user: %s", said)
	}
	return nil
}

// log is the log the open game writes, and its last launch so far.
func (g *openGame) log() (gamelog.File, gamelog.Launch, error) {
	cur, _, ok := gamelog.Find(g.root, "")
	g.procs.Running()
	if at, known := g.procs.Started(g.window.PID()); !ok || known && cur.Modified.Before(at) {
		return cur, gamelog.Launch{}, fmt.Errorf("the open game writes no %s: it was started without the logfile dvar. "+
			"t7kb:build's run sets it; by hand, +set logfile 2", gamelog.LogName)
	}
	l, err := gamelog.Read(cur.Path)
	return cur, l, err
}

// console is the open game's console, unless the user may be playing or a map
// is loading.
func (g *openGame) console(inFront bool) (game.Console, gamelog.File, gamelog.Launch, error) {
	var none game.Console
	if g.window.Front() && !inFront {
		return none, gamelog.File{}, gamelog.Launch{}, errors.New("the game's window is in front: the user may be playing. " +
			"Ask them, then pass in_front")
	}
	file, l, err := g.log()
	if err != nil {
		return none, file, l, err
	}
	if l.Loading() {
		return none, file, l, errors.New("the game is loading a map: it can crash when typed into now. Try again once it has loaded")
	}
	f, err := gamelog.Follow(file.Path)
	return game.Console{Window: g.window, Log: f}, file, l, err
}

// gameRestartArgs are what game_restart loads.
type gameRestartArgs struct {
	ToolsPath, Map string
	InFront        bool
}

// gameRestartOut is game_restart's answer: the load, and what went wrong in it.
type gameRestartOut struct {
	Map          string         `json:"map"`
	Linked       string         `json:"linked,omitempty"`        // when the fastfile it loaded was written
	ModNotTaken  string         `json:"mod_not_taken,omitempty"` // the mod was linked since the game started
	Loaded       bool           `json:"loaded"`
	Seconds      float64        `json:"seconds"`
	Stopped      string         `json:"stopped,omitempty"` // why it hasn't loaded
	ScriptErrors []gamelog.Line `json:"script_errors,omitempty"`
	MapProblems  []gamelog.Line `json:"map_problems,omitempty"`
	Unlisted     string         `json:"unlisted,omitempty"`
	StockLookups string         `json:"stock_lookups_failed,omitempty"`
	Log          string         `json:"log"`
	Lines        string         `json:"lines,omitempty"`
}

var mapName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// gameRestart loads a map's last link in the open game, and waits for it.
func gameRestart(ctx context.Context, a gameRestartArgs) (*gameRestartOut, error) {
	g, err := openedGame(a.ToolsPath)
	if err != nil {
		return nil, err
	}
	c, file, l, err := g.console(a.InFront)
	if err != nil {
		return nil, err
	}
	mod, name := l.Runs()
	if name == "" {
		return nil, errors.New(inMenu)
	}
	if a.Map != "" {
		if name = a.Map; !mapName.MatchString(name) {
			return nil, fmt.Errorf("%q is no map's name", a.Map)
		}
	}
	if um := install.Map(g.root, name); mod != name && isFolder(um.Dir()) {
		return nil, fmt.Errorf("the open game runs %s, and reaches no file of usermaps/%s: close it and start it on that map (t7kb:build's run)", orStock(mod), name)
	}
	out := &gameRestartOut{Map: name, Log: file.Path, Linked: lastWritten([]string{filepath.Join(install.Map(g.root, name).Zone(), name+".ff")}), ModNotTaken: g.modSince(mod)}
	start := time.Now()
	lines, err := c.Load(ctx, "/devmap "+name)
	if err != nil {
		return nil, err
	}
	lines, err = g.waitLoad(ctx, c, lines, out)
	out.Seconds = float64(int(time.Since(start).Seconds()*10)) / 10
	target, ok := install.Find(g.root, mod)
	if !ok {
		target = install.Map(g.root, name)
	}
	s := gamelog.Sort(gamelog.Launch{Lines: lines}, name, gamelog.Zoned(target))
	out.ScriptErrors, out.MapProblems = capLines(s.Script, gameMaxScript), capLines(s.Own, gameMaxProblems)
	if n := len(s.Script) - len(out.ScriptErrors) + len(s.Own) - len(out.MapProblems); n > 0 {
		out.Unlisted = fmt.Sprintf("%d more: game_log has them", n)
	}
	out.StockLookups = stockLookups(s)
	if len(lines) > 0 {
		out.Lines = fmt.Sprintf("%d-%d", lines[0].N, lines[len(lines)-1].N)
	}
	return out, err
}

func orStock(mod string) string {
	if mod == "" {
		return "no map or mod of the install's"
	}
	return mod
}

func isFolder(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// lastWritten is when the newest of the files was written, "" when none exists.
func lastWritten(files []string) string {
	if at := newest(files); !at.IsZero() {
		return at.Format(time.DateTime)
	}
	return ""
}

func newest(files []string) (at time.Time) {
	for _, f := range files {
		if fi, err := os.Stat(f); err == nil && fi.ModTime().After(at) {
			at = fi.ModTime()
		}
	}
	return at
}

// modSince says when the mod the game runs was linked after the game started:
// a load reads the map's fastfiles again, never the mod's, which the game reads
// once, as it starts.
func (g *openGame) modSince(mod string) string {
	if mod == "" {
		return ""
	}
	linked := newest(install.Mod(g.root, mod).Glob("zone", "*.ff"))
	started, known := g.procs.Started(g.window.PID())
	if !known || !linked.After(started) {
		return ""
	}
	return fmt.Sprintf("mods/%s was linked at %s, after the game started (%s): the game goes on with the mod it read then. Close it and start it again to see that link",
		mod, linked.Format(time.DateTime), started.Format(time.DateTime))
}

// afterLoad is how long a load is followed once it ended: a script's first
// errors come then, once its main has waited a frame.
// afterError is how long the dialog of a fatal error gets to open.
var (
	afterLoad  = 2 * time.Second
	afterError = 2 * time.Second
)

// waitLoad follows the load until the map has loaded, a fatal error, a dialog,
// or the game's end stops it, or gameLoadMax passes, and says which in out.
func (g *openGame) waitLoad(ctx context.Context, c game.Console, lines []gamelog.Line, out *gameRestartOut) ([]gamelog.Line, error) {
	var load gamelog.Load
	for _, l := range lines {
		load.Line(l.Text)
	}
	until := time.Now().Add(gameLoadMax)
	for {
		ls, err := c.Log.Next()
		if err != nil {
			return lines, err
		}
		for _, l := range ls {
			load.Line(l.Text)
		}
		lines = append(lines, ls...)
		if load.Done && !out.Loaded && out.Stopped == "" {
			out.Loaded, until = true, time.Now().Add(afterLoad)
		}
		if err := g.stopped(g.window.PID()); err != nil {
			out.Stopped, out.Loaded = err.Error(), false
			return lines, nil
		}
		if load.Ended != "" && out.Stopped == "" { // the dialog that may follow says more
			out.Stopped, out.Loaded, until = load.Ended, false, time.Now().Add(afterError)
		}
		if time.Now().After(until) {
			if !out.Loaded && out.Stopped == "" {
				out.Stopped = fmt.Sprintf("still loading after %s: game_log reads what it says, game_view shows it", gameLoadMax)
			}
			return lines, nil
		}
		select {
		case <-ctx.Done():
			return lines, ctx.Err()
		case <-time.After(gameLook):
		}
	}
}

// gameCommandArgs are the line game_command types.
type gameCommandArgs struct {
	ToolsPath, Line string
	InFront         bool
}

// saidLine is a line of the log, and how many times in a row it came.
type saidLine struct {
	gamelog.Line
	Times int `json:"times,omitempty"`
}

// gameCommandOut is game_command's answer.
type gameCommandOut struct {
	Typed   string     `json:"typed"`
	Said    []saidLine `json:"said"` // the log's lines after its echo
	More    int        `json:"more,omitempty"`
	Stopped string     `json:"stopped,omitempty"`
	Log     string     `json:"log"`
}

// gameMaxSaid is how many of the log's lines game_command gives.
const gameMaxSaid = 40

// gameCommand types a line in the open game's console.
func gameCommand(ctx context.Context, a gameCommandArgs) (*gameCommandOut, error) {
	line, err := game.Line(a.Line)
	if err != nil {
		return nil, err
	}
	g, err := openedGame(a.ToolsPath)
	if err != nil {
		return nil, err
	}
	c, file, _, err := g.console(a.InFront)
	if err != nil {
		return nil, err
	}
	lines, err := c.Run(ctx, line)
	out := &gameCommandOut{Typed: line, Log: file.Path, Said: saidAfter(lines)}
	if n := len(out.Said) - gameMaxSaid; n > 0 {
		out.Said, out.More = out.Said[:gameMaxSaid], n
	}
	if stop := g.stopped(g.window.PID()); stop != nil { // the line may have been quit
		out.Stopped = stop.Error()
		return out, nil
	}
	return out, err
}

// saidAfter are the lines, one that repeats the line before it counted.
func saidAfter(lines []gamelog.Line) []saidLine {
	out := []saidLine{}
	for _, l := range lines {
		if l.Text == "" {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Text == l.Text {
			out[n-1].Times = max(out[n-1].Times, 1) + 1
			continue
		}
		out = append(out, saidLine{Line: l})
	}
	return out
}
