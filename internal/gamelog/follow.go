package gamelog

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"
)

// Follower reads what one log gains, for a caller that types in the game's
// console and wants what the game says to it.
type Follower struct {
	path   string
	offset int64
	line   int
	part   []byte // a line not yet ended
}

// Follow follows the log at path from its end.
func Follow(path string) (*Follower, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	end := bytes.LastIndexByte(b, '\n') + 1
	return &Follower{path: path, offset: int64(len(b)), line: bytes.Count(b, []byte{'\n'}), part: b[end:]}, nil
}

// Next is the lines the log gained since the last call, without the engine's
// prefix; one still being written comes once it has ended.
func (f *Follower) Next() ([]Line, error) {
	file, err := os.Open(f.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if fi, err := file.Stat(); err == nil && fi.Size() < f.offset { // rewritten by a new launch
		f.offset, f.line, f.part = 0, 0, nil
	}
	if _, err := file.Seek(f.offset, io.SeekStart); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	f.offset += int64(len(b))
	b = append(f.part, b...)
	var out []Line
	for {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			break
		}
		f.line++
		out = append(out, Line{f.line, lineText(b[:i])})
		b = b[i+1:]
	}
	f.part = bytes.Clone(b)
	return out, nil
}

// Load follows one map load through the lines of a log.
type Load struct {
	begun bool
	Map   string // the map its lines name last
	Ended string // the error that ended it: a fatal one, or no such map
	Done  bool   // the map has loaded
}

// Line reads one line of the log, as Follower gives it.
func (l *Load) Line(text string) {
	ln := launch{mapName: l.Map}
	ln.runs(text)
	l.Map = ln.mapName
	switch {
	case strings.HasPrefix(text, "Com_ERROR: "):
		l.Ended = strings.TrimLeft(strings.TrimPrefix(text, "Com_ERROR: "), "\x15") // a mark some begin with
	case strings.HasPrefix(text, "Error: Can't find map "):
		l.Ended = strings.TrimPrefix(text, "Error: ")
	case strings.HasSuffix(text, "Game Initialization -------"):
		l.begun = true
	case l.begun && loadEnds(text):
		l.Done = true
	}
}

// loadEnds reports whether a line is the rule that closes a load's `Game
// Initialization`; `ModLoad done` follows it only in some launches.
func loadEnds(text string) bool { return len(text) > 20 && strings.Trim(text, "-") == "" }

// Runs is the mod or map a launch was started for, and the map it loaded last,
// "" for its menu.
func (l Launch) Runs() (mod, mapName string) {
	ln := newLaunch()
	for _, t := range l.Lines {
		ln.runs(lineText([]byte(t.Text)))
	}
	if ln.mapName == "core_frontend" {
		return ln.mod, ""
	}
	return ln.mod, ln.mapName
}

// loads is the echo of a console line that loads a map.
var loads = regexp.MustCompile(`(?i)^\]/?(?:devmap|map|map_restart|fast_restart)\b`)

// Loading reports whether the launch is loading a map, or its menu, as far as
// it says: the game crashed once when typed into then.
func (l Launch) Loading() bool {
	loading := true
	var load Load
	for _, t := range l.Lines {
		text := lineText([]byte(t.Text))
		if loads.MatchString(text) || strings.HasSuffix(text, "Game Initialization -------") {
			loading, load = true, Load{}
		}
		load.Line(text)
		if load.Done || load.Ended != "" || load.Map == "core_frontend" {
			loading = false
		}
	}
	return loading
}
