package level

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/McReaper/t7_companion/internal/radiant"
)

// retryAfter is how long the watch waits before connecting again to a bridge
// that refused it (an older plugin, a Radiant closing).
const retryAfter = 30 * time.Second

// now is the watch's clock; a variable so tests can set it.
var now = time.Now

func since(t time.Time) time.Duration { return now().Sub(t) }

// Watcher says, one line each, what happens in each Radiant whose bridge runs
// or whose console MTPlugins logs: see the package doc's "Watching Radiant".
type Watcher struct {
	Machine radiant.Machine
	Out     func(about []string, line string) // gets each line, and the maps it is about
	Quiet   time.Duration                     // how long Radiant's console stays quiet before a burst of its errors is said
	Console string                            // the log MTPlugins writes the consoles to (radiant.ConsolePath), "" for none
	Builds  func() []int                      // the Radiants a t7kb build bakes with, whose errors its report has; nil for none
	log     *radiant.ConsoleLog
	follows map[int]*follow
	failed  map[int]time.Time // a bridge that refused the watch, and when
}

// follow is one Radiant the watch hears: through its bridge, through the log
// MTPlugins writes, or both.
type follow struct {
	c       *radiant.Client // nil without the bridge
	mu      sync.Mutex
	events  []radiant.Event // received since the last tick
	closed  bool
	mapPath string // the map it has open
	loaded  string // the map the console's errors are about: the log says a load before the bridge does
	depth   int
	errors  radiant.Problems // the console's errors since the last burst said
	last    time.Time        // when the last error, or the end of a load or a bake, came
	loading time.Time        // when the last line of a map's load came, zero outside one
	again   bool             // a map was loaded, or a bake run, since the last burst
	said    map[string]bool  // the subjects of the errors said since the map was opened
	build   bool             // a build's: its report has the errors
}

// Tick connects to each Radiant whose bridge listens and isn't followed yet,
// and says what the followed ones sent since the last tick.
func (w *Watcher) Tick() {
	if w.follows == nil {
		w.follows, w.failed = map[int]*follow{}, map[int]time.Time{}
		if w.Console != "" {
			w.log = radiant.OpenConsole(w.Console)
		}
	}
	pids, _ := w.Machine.Bridges()
	for _, pid := range pids {
		if f := w.follows[pid]; (f == nil || f.c == nil) && since(w.failed[pid]) >= retryAfter {
			w.connect(pid)
		}
	}
	w.readLog()
	pids = pids[:0]
	for pid := range w.follows {
		pids = append(pids, pid)
	}
	slices.Sort(pids)
	for _, pid := range pids {
		w.drain(pid, w.follows[pid])
	}
}

// connect follows a Radiant from now on: what it has open already is no news.
func (w *Watcher) connect(pid int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := radiant.Connect(ctx, w.Machine, pid)
	if err != nil {
		w.failed[pid] = now()
		return
	}
	st, err := c.State(ctx)
	if err == nil {
		_, err = c.Call(ctx, "subscribe console map", nil)
	}
	if err != nil {
		c.Close()
		w.failed[pid] = now()
		return
	}
	f := w.follow(pid)
	f.c, f.depth = c, st.PrefabDepth
	if st.Map != "" {
		f.opens(st.Map)
	}
	go f.pump()
}

// follow is the Radiant of that pid as the watch hears it, from now on.
func (w *Watcher) follow(pid int) *follow {
	if w.follows[pid] == nil {
		f := &follow{said: map[string]bool{}}
		if w.log != nil {
			f.loaded = w.log.Map(pid)
		}
		w.follows[pid] = f
	}
	return w.follows[pid]
}

// readLog hears the consoles MTPlugins wrote to its log since the last tick: a
// Radiant without the bridge has no other, the Launcher's light bake among
// them, and MTPlugins 1.2.0 leaves the bridge none.
func (w *Watcher) readLog() {
	if w.log == nil {
		return
	}
	lines := w.log.Read()
	var builds []int
	if w.Builds != nil && len(lines) > 0 {
		builds = w.Builds()
	}
	for _, l := range lines {
		if l.PID == 0 { // the log began after that Radiant did
			continue
		}
		f := w.follow(l.PID)
		f.build = f.build || slices.Contains(builds, l.PID)
		if p, ok := strings.CutPrefix(l.Text, "Map_LoadFile: "); ok {
			f.loads(p)
		}
		w.console(l.PID, f, l.Text, l.Times)
	}
}

// opens notes the map a Radiant has open.
func (f *follow) opens(path string) {
	f.mapPath = path
	f.loads(path)
}

// loads notes the map a Radiant loads: another one's errors are all new.
func (f *follow) loads(path string) {
	if !radiant.SamePath(path, f.loaded) {
		f.said = map[string]bool{}
	}
	f.loaded = path
}

// pump keeps the connection's events until it closes, so a burst of the
// console between two ticks is never dropped.
func (f *follow) pump() {
	for e := range f.c.Events() {
		f.mu.Lock()
		f.events = append(f.events, e)
		f.mu.Unlock()
	}
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
}

// drain says what one Radiant sent since the last tick.
func (w *Watcher) drain(pid int, f *follow) {
	f.mu.Lock()
	events, closed := f.events, f.closed
	f.events = nil
	f.mu.Unlock()
	for _, e := range events {
		switch e.Name {
		case "map":
			w.mapEvent(pid, f, e.Args)
		case "console":
			if w.log == nil || !w.log.Hears(pid) { // else the log said it
				w.console(pid, f, strings.TrimSpace(e.Args), 1)
			}
		}
	}
	if f.c == nil {
		closed = !w.Machine.Running(pid)
	}
	if closed || since(f.last) >= w.Quiet && since(f.loading) >= loadStall {
		w.sayErrors(pid, f)
	}
	if closed && f.c == nil {
		delete(w.follows, pid)
	} else if closed {
		w.Out(aboutMaps(f.mapPath), fmt.Sprintf("Radiant (pid %d), on %s, closed: radiant_open opens a map again", pid, mapName(f.mapPath)))
		delete(w.follows, pid)
	}
}

// mapEvent says a map Radiant opened, or a prefab it entered or left; a save
// says nothing.
func (w *Watcher) mapEvent(pid int, f *follow, args string) {
	kind, rest, _ := strings.Cut(args, " ")
	switch kind {
	case "loaded":
		if !strings.EqualFold(strings.ReplaceAll(rest, `\`, "/"), strings.ReplaceAll(f.mapPath, `\`, "/")) {
			w.Out(aboutMaps(rest, f.mapPath), fmt.Sprintf("Radiant (pid %d) opened %s: map_find reads what is in it", pid, mapName(rest)))
		}
		f.opens(rest)
		f.depth = 0
	case "scope":
		d, path, _ := strings.Cut(rest, " ")
		var depth int
		if _, err := fmt.Sscan(d, &depth); err != nil || depth == f.depth {
			return
		}
		if depth > 0 {
			w.Out(aboutMaps(f.mapPath), fmt.Sprintf("Radiant (pid %d) entered the prefab %s: the map tools act on it until Radiant leaves it", pid, mapName(path)))
		} else {
			w.Out(aboutMaps(f.mapPath), fmt.Sprintf("Radiant (pid %d) left its prefabs, back on %s", pid, mapName(path)))
		}
		f.depth = depth
	}
}

// loadStall is how long a map's load may print nothing before the errors it
// has printed are said without waiting for its end.
const loadStall = 30 * time.Second

// console keeps the console's errors for their burst's line, and says a bake
// once it ends, after the errors it printed. A map's errors come all along its
// load, seconds apart: they wait for its end.
func (w *Watcher) console(pid int, f *follow, line string, times int) {
	at := now()
	if !f.loading.IsZero() {
		f.loading = at
	}
	switch {
	case radiant.IsProblem(line):
		f.errors.Add(strings.TrimPrefix(line, "ERROR: "), times)
		f.last = at
	case strings.HasPrefix(line, "Map_LoadFile: "):
		f.again, f.loading = true, at
	case strings.HasPrefix(line, "Load time: "):
		f.last, f.loading = at, time.Time{}
	case strings.HasPrefix(line, radiant.BakeEnd):
		f.again = true
		w.sayErrors(pid, f)
		if f.c != nil { // a headless Radiant ends one per lighting state, and shows none
			w.Out(aboutMaps(f.mapPath), fmt.Sprintf("Radiant (pid %d) finished a bake (%s): map_view under real lighting shows it", pid, line))
		}
	}
}

// maxKinds is how many kinds of errors a line names; the rest are counted.
const maxKinds = 5

// sayErrors says a burst of errors in one line: the kinds the map's errors said
// before didn't have, and how many lines were of those. A burst with nothing
// new is said only after a load or a bake, as silence there means they are
// gone.
func (w *Watcher) sayErrors(pid int, f *follow) {
	all, again := f.errors, f.again
	f.errors, f.again = radiant.Problems{}, false
	if all.Printed() == 0 || f.build {
		return
	}
	fresh := all.Except(f.said)
	all.Subjects(f.said)
	old := all.Printed() - fresh.Printed()
	kinds := fresh.Kinds()
	line := fmt.Sprintf("Radiant (pid %d) printed %d error(s): %s", pid, fresh.Printed(), strings.Join(kinds[:min(len(kinds), maxKinds)], " | "))
	if len(kinds) > maxKinds {
		line += fmt.Sprintf(" | and %d other kinds", len(kinds)-maxKinds)
	}
	switch {
	case len(kinds) == 0 && !again:
		return
	case len(kinds) == 0:
		line = fmt.Sprintf("Radiant (pid %d) printed the same errors as before on %s, %d line(s)", pid, mapName(f.loaded), old)
	case old > 0:
		line += fmt.Sprintf("; and %d line(s) of errors said before", old)
	}
	if w.log != nil && w.log.Hears(pid) {
		line += "; all in " + radiant.ConsoleName
	}
	w.Out(aboutMaps(f.loaded), line)
}

// aboutMaps are the maps a line is about, by name: a Radiant's line is for who
// works on the map it has open and, as it opens another, on the one it had.
func aboutMaps(paths ...string) []string {
	var out []string
	for _, p := range paths {
		if p != "" {
			name := p[strings.LastIndexAny(p, `/\`)+1:]
			out = append(out, strings.TrimSuffix(strings.ToLower(name), ".map"))
		}
	}
	return out
}

// mapName is a map as a line names it: from map_source on when it is under
// one (a prefab's folders tell it from another), else its file's name.
// Radiant's paths are Windows ones, read here on any OS.
func mapName(path string) string {
	if path == "" {
		return "no map"
	}
	p := strings.ReplaceAll(path, `\`, "/")
	if i := strings.Index(strings.ToLower(p), "/map_source/"); i >= 0 {
		return p[i+len("/map_source/"):]
	}
	return p[strings.LastIndex(p, "/")+1:]
}
