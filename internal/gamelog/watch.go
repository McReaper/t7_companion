package gamelog

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/install"
)

// Game is the running game as a watcher sees it, besides its logs.
type Game interface {
	// Running are the pids of the game's processes.
	Running() []int
	// Dialogs are the dialogs a process shows, one line each.
	Dialogs(pid int) []string
	// Exit is the exit code of a process Running listed that has ended;
	// ended is false while it runs.
	Exit(pid int) (code uint32, ended bool)
	// Started is when a process started; ok is false when it can't be read.
	Started(pid int) (at time.Time, ok bool)
}

// maxEvents is how many events one launch of the game says at most: past it,
// one line points to game_log.
const maxEvents = 20

// opened begins the header a launch writes in its log, `logfile opened on
// <date>`; headLen is how much of a log's start tells one launch from the next
// by it.
const (
	opened  = "logfile opened on "
	headLen = 128
)

// Watcher follows the game's logs and processes and says each problem once,
// as one line to Out: see the package doc.
type Watcher struct {
	Root  string                            // the game's root
	Game  Game                              // its processes
	Out   func(about []string, line string) // gets each event, and the mod and the map it is about
	start time.Time
	logs  map[string]*follow
	pids  map[int]bool
	said  map[string]bool // dialog lines said
	fatal []string        // the fatal errors the logs said, for the dialogs that repeat them
	last  *follow         // the log written last: the running game's
}

// follow is one log being followed.
type follow struct {
	name   string    // as an event names it, relative to the root
	wrote  time.Time // when the game last wrote it
	offset int64
	line   int
	head   []byte
	part   []byte // a line not yet ended
	launch *launch
}

// launch is what a log said since its last launch.
type launch struct {
	sorter
	scripts map[string]bool
	events  int
	mod     string          // the mod or map the game runs, as its search path names it at the launch
	mapName string          // the map its lines name last
	begun   bool            // a map load began, and hasn't ended
	lookups []Line          // the failed lookups since the last map load began
	others  int             // the other Error lines since then
	broke   int             // the script errors the launch had logged by then
	zoned   map[string]bool // once the map has loaded, the assets its zone lists that no line said missing
}

// fastfile is the line of a load that names its map, or the menu; shared are
// the fastfiles every map loads.
var (
	fastfile = regexp.MustCompile(`^Loading fastfile '((?:zm|mp|cp)_\w+|core_frontend)'`)
	shared   = regexp.MustCompile(`_(?:patch|mod|\w*common)$`)
	// searched is the line of the launch's search path that names what the
	// game runs, a map of usermaps/ included, long before a map loads.
	searched = regexp.MustCompile(`[\\/]mods/([^\\/]+)$`)
)

func newLaunch() *launch {
	return &launch{sorter: sorter{Summary: Summary{Noise: map[string]int{}}, seen: map[string]bool{}}, scripts: map[string]bool{}}
}

// Tick reads what the logs gained and looks at the game's processes once.
func (w *Watcher) Tick() {
	if w.logs == nil {
		w.start, w.logs, w.pids, w.said = time.Now(), map[string]*follow{}, map[int]bool{}, map[string]bool{}
	}
	for _, p := range append(install.Mod(w.Root, "*").Glob(LogName), filepath.Join(w.Root, LogName)) {
		w.readLog(p)
	}
	w.watchProcesses()
}

// readLog reads what the log at p gained since the last tick. A log already
// there when the watch began is followed from its end, its last launch read for
// what the game runs; one rewritten by a new launch, from its start.
func (w *Watcher) readLog(p string) {
	fi, err := os.Stat(p)
	if err != nil || fi.IsDir() {
		return
	}
	f := w.logs[p]
	if f == nil {
		rel, _ := filepath.Rel(w.Root, p)
		f = &follow{name: filepath.ToSlash(rel), launch: newLaunch()}
		w.logs[p] = f
		if fi.ModTime().Before(w.start) {
			f.offset, f.wrote, f.head = fi.Size(), fi.ModTime(), readHead(p)
			f.skip(p)
			if w.last == nil || w.last.wrote.Before(f.wrote) {
				w.last = f
			}
		}
	}
	if fi.Size() == f.offset {
		return
	}
	head := readHead(p)
	if fi.Size() < f.offset || !sameStart(head, f.head) {
		*f = follow{name: f.name, launch: newLaunch()}
	}
	if len(head) > len(f.head) {
		f.head = head
	}
	f.wrote = fi.ModTime()
	w.last = f
	w.readFrom(p, f)
}

// skip passes over the lines a log already has, and keeps what its last launch
// runs: every watch of a game says its lines are about the same mod and map,
// one that began after the launch too.
func (f *follow) skip(p string) {
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	f.line = bytes.Count(b, []byte{'\n'})
	if i := bytes.LastIndex(b, []byte(opened)); i >= 0 {
		b = b[i:]
	}
	for l := range bytes.Lines(b) {
		f.launch.runs(lineText(l))
	}
}

// sameStart reports whether two reads of a log's start agree as far as both go:
// a launch that rewrote the log changed its header.
func sameStart(a, b []byte) bool {
	n := min(len(a), len(b))
	return bytes.Equal(a[:n], b[:n])
}

func (w *Watcher) readFrom(p string, f *follow) {
	file, err := os.Open(p)
	if err != nil {
		return
	}
	defer file.Close()
	if _, err := file.Seek(f.offset, io.SeekStart); err != nil {
		return
	}
	b, err := io.ReadAll(file)
	if err != nil {
		return
	}
	f.offset += int64(len(b))
	b = append(f.part, b...)
	for {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			break
		}
		f.line++
		w.line(f, Line{f.line, lineText(b[:i])})
		b = b[i+1:]
	}
	f.part = append([]byte(nil), b...)
}

// lineText is a line of a log without the engine's prefix.
func lineText(b []byte) string {
	return strings.TrimSpace(logPrefix.ReplaceAllString(strings.TrimRight(string(b), "\r\n"), ""))
}

// runs keeps the mod and the map a line names as what the game runs.
func (ln *launch) runs(text string) {
	if m := searched.FindStringSubmatch(text); m != nil && ln.mod == "" {
		ln.mod = m[1]
	}
	if m := fastfile.FindStringSubmatch(text); m != nil && !shared.MatchString(m[1]) {
		ln.mapName = m[1]
	}
}

// line says what one line of a log is worth saying.
func (w *Watcher) line(f *follow, l Line) {
	ln := f.launch
	switch {
	case strings.HasPrefix(l.Text, opened):
		f.launch = newLaunch()
		return
	case strings.HasSuffix(l.Text, "Game Initialization -------"):
		ln.loading()
	case ln.begun && len(l.Text) > 20 && strings.Trim(l.Text, "-") == "": // the rule that closes it, ModLoad done after it only in some launches
		w.loaded(f, l)
	case strings.HasPrefix(l.Text, "Com_ERROR: "):
		w.fatal = append(w.fatal, errorText(l.Text))
		w.say(f, fmt.Sprintf("fatal error, %s line %d: %s", f.name, l.N, strings.TrimPrefix(l.Text, "Com_ERROR: ")))
		return
	}
	ln.runs(l.Text)
	if _, asset, ok := lookupOf(l.Text); ok {
		ln.lookups = append(ln.lookups, l)
		if key := strings.ToLower(asset); ln.zoned[key] { // the client looks some up seconds after the load
			delete(ln.zoned, key)
			w.say(f, fmt.Sprintf("%s: the game didn't find %s, which its zone lists, %s line %d", ln.mapName, asset, f.name, l.N))
		}
	} else if errorLine.MatchString(l.Text) && !cfgExec.MatchString(l.Text) && !strings.HasPrefix(l.Text, "Error: throwing script exception") && ln.sre == nil && !sreStart.MatchString(l.Text) {
		ln.others++
	}
	before := len(ln.Script)
	ln.line(l)
	for _, s := range ln.Script[before:] {
		if !ln.scripts[s.Text] {
			ln.scripts[s.Text] = true
			w.say(f, fmt.Sprintf("%s, %s line %d", s.Text, f.name, s.N))
		}
	}
}

// loading starts counting a map load's problems afresh.
func (ln *launch) loading() {
	ln.begun, ln.lookups, ln.others, ln.broke, ln.zoned = true, nil, 0, len(ln.Script), nil
}

// loaded says that the map has loaded: with the assets its zone lists that the
// game didn't find, else how many other Error lines or script errors the load
// printed, else that it had none, so an agent waiting on a run hears it either
// way. A clean load is no problem: it doesn't count towards maxEvents.
func (w *Watcher) loaded(f *follow, l Line) {
	ln := f.launch
	ln.begun = false
	name := ln.mapName
	if name == "core_frontend" {
		return // the game's menu
	}
	mod, isMod := strings.CutPrefix(path.Dir(f.name), "mods/")
	if !isMod {
		mod = name
	}
	log := strings.TrimSpace("game_log " + mod)
	if name == "" {
		name = "the map"
	}
	ln.zoned = Zoned(install.Target{Root: w.Root, Name: mod, Mod: isMod})
	var mine []string
	for _, lk := range ln.lookups {
		_, asset, _ := lookupOf(lk.Text)
		if key := strings.ToLower(asset); ln.zoned[key] {
			mine = append(mine, asset)
			delete(ln.zoned, key)
		}
	}
	broke := len(ln.Script) - ln.broke // a repeated one too, though it is said once a launch
	if ln.sre != nil {
		broke++
	}
	switch {
	case len(mine) > 0:
		w.say(f, fmt.Sprintf("%s loaded (%s line %d), but the game didn't find %d asset(s) its zone lists: %s; %s has the lines",
			name, f.name, l.N, len(mine), strings.Join(mine[:min(len(mine), 3)], ", "), log))
	case ln.others > 0:
		w.say(f, fmt.Sprintf("%s loaded (%s line %d) after %d Error line(s) of no known kind; %s has them", name, f.name, l.N, ln.others, log))
	case broke > 0:
		w.say(f, fmt.Sprintf("%s loaded (%s line %d) after %d script error(s)", name, f.name, l.N, broke))
	default:
		w.Out(f.about(), fmt.Sprintf("%s loaded (%s line %d): no script error, no missing asset so far", name, f.name, l.N))
	}
}

// say says one event, up to maxEvents for a launch.
func (w *Watcher) say(f *follow, s string) {
	ln := f.launch
	ln.events++
	switch {
	case ln.events < maxEvents:
		w.Out(f.about(), s)
	case ln.events == maxEvents:
		w.Out(f.about(), fmt.Sprintf("more problems in %s since this launch of the game: game_log has them", f.name))
	}
}

// about is what the game a log is of runs: its mod, then the map; nothing for
// no log.
func (f *follow) about() []string {
	if f == nil {
		return nil
	}
	mod, _ := strings.CutPrefix(path.Dir(f.name), "mods/")
	var out []string
	for _, name := range []string{mod, f.launch.mod, f.launch.mapName} {
		if name != "." && name != "" && name != "core_frontend" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// watchProcesses says the dialogs the game opens, those a fatal error the log
// said already repeats left out, and a process that ended with an error code.
func (w *Watcher) watchProcesses() {
	running := map[int]bool{}
	for _, pid := range w.Game.Running() {
		running[pid], w.pids[pid] = true, true
		for _, d := range w.Game.Dialogs(pid) {
			key := fmt.Sprint(pid, d)
			if !w.said[key] && !w.repeatsFatal(d) {
				w.Out(w.last.about(), fmt.Sprintf("BlackOps3.exe (pid %d): %s", pid, d))
			}
			w.said[key] = true
		}
	}
	for pid := range w.pids {
		if running[pid] {
			continue
		}
		if code, ended := w.Game.Exit(pid); ended {
			if code != 0 {
				w.Out(w.last.about(), fmt.Sprintf("BlackOps3.exe (pid %d) ended with exit code 0x%X: the game's crashes.log may say why", pid, code))
			}
			delete(w.pids, pid)
		}
	}
}

func (w *Watcher) repeatsFatal(dialog string) bool {
	for _, f := range w.fatal {
		if strings.Contains(dialog, f) {
			return true
		}
	}
	return false
}

// errorText is an Error line from its first `Error:`, without the engine's
// prefix: `Com_ERROR: ERROR: Could not find zone …` as its dialog says it.
func errorText(t string) string {
	if i := errorLine.FindStringIndex(t); i != nil {
		return t[i[0]:]
	}
	return t
}

func readHead(p string) []byte {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	b := make([]byte, headLen)
	n, _ := io.ReadFull(f, b)
	return b[:n]
}
