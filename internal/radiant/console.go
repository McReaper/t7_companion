package radiant

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// ConsolePath is the file MTPlugins' host writes Radiant's console to, in the
// install of that root.
func ConsolePath(root string) string {
	return filepath.Join(root, "bin", "plugins", "RadiantPlugins.log")
}

// ConsoleName is that file as an answer names it, from the root.
const ConsoleName = "bin/plugins/RadiantPlugins.log"

// ConsoleLine is a line of a Radiant's console.
type ConsoleLine struct {
	PID   int
	Text  string
	Times int // how many times Radiant printed it in a row
}

// ConsoleLog reads what MTPlugins' host adds to its log: see the package
// doc's "The console on disk".
type ConsoleLog struct {
	path     string
	threadOf func(tid int) int // the process of a running thread, 0 for none
	at       int64             // what has been read
	tail     []byte            // the last bytes read, to find the place again once the file was cut
	threads  map[int]int       // the threads the log itself places in a Radiant, by id
	newest   int               // the last Radiant that started
	heard    map[int]*heard
}

// heard is what the log holds of one Radiant.
type heard struct {
	console bool   // its console is in the log
	mapPath string // the last map it loaded
	last    string // the last line of its console
}

// tailSize is how many of the last bytes read are kept.
const tailSize = 256

// OpenConsole starts reading the log at its end: what it holds already says
// which Radiants it hears and the map each has, and is no news.
func OpenConsole(path string) *ConsoleLog {
	l := &ConsoleLog{path: path, threadOf: func(int) int { return 0 }, threads: map[int]int{}, heard: map[int]*heard{}}
	l.Read()
	l.threadOf = processOfThread
	return l
}

// Read is what the Radiants' consoles printed since the last call, in the
// log's order. A line not written whole yet waits for the next one.
func (l *ConsoleLog) Read() []ConsoleLine {
	b := l.added()
	end := bytes.LastIndexByte(b, '\n') + 1
	if end == 0 {
		return nil
	}
	b = b[:end]
	l.at += int64(end)
	l.tail = append(l.tail, b...)
	l.tail = bytes.Clone(l.tail[max(0, len(l.tail)-tailSize):])
	var out []ConsoleLine
	for raw := range strings.Lines(string(b)) {
		if c, ok := l.line(strings.TrimRight(raw, "\r\n")); ok {
			out = append(out, c)
		}
	}
	return out
}

// added is what the file holds past what has been read. MTPlugins cuts the
// head of a log grown too long: the bytes read last say where it was then.
// The file isn't kept open, which would stop it.
func (l *ConsoleLog) added() []byte {
	f, err := os.Open(l.path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	n := int64(len(l.tail))
	if b, err := readFrom(f, l.at-n); err == nil && bytes.HasPrefix(b, l.tail) {
		return b[n:]
	}
	b, err := readFrom(f, 0)
	if err != nil {
		return nil
	}
	l.at = 0
	if i := bytes.LastIndex(b, l.tail); i >= 0 {
		l.at = int64(i) + n
	}
	return b[l.at:]
}

func readFrom(f *os.File, at int64) ([]byte, error) {
	if _, err := f.Seek(at, io.SeekStart); err != nil {
		return nil, err
	}
	return io.ReadAll(f)
}

// The log's lines: "[12:21:51.050 t192372] radiant: ERROR: …", the id of the
// thread that printed it after the time. The console's own begin "radiant: ",
// the others are MTPlugins' and its plugins'.
var (
	logLine    = regexp.MustCompile(`^\[[\d:.]+ t(\d+)\] (.*)$`)
	attached   = regexp.MustCompile(`^==== RadiantPlugins host attached to .*, pid (\d+) ====`)
	mainThread = regexp.MustCompile(`^mt: (?:GetMsgProc alive on|main window .*\()tid (\d+)`)
	repeated   = regexp.MustCompile(`^\(the last line (\d+) more times\)$`)
)

// line reads one line of the log: a console's, or one that says what a
// Radiant's threads are.
func (l *ConsoleLog) line(s string) (ConsoleLine, bool) {
	m := logLine.FindStringSubmatch(s)
	if m == nil {
		return ConsoleLine{}, false
	}
	tid, _ := strconv.Atoi(m[1])
	text, ok := strings.CutPrefix(m[2], "radiant: ")
	if !ok {
		l.place(tid, m[2])
		return ConsoleLine{}, false
	}
	pid := l.radiantOf(tid)
	h := l.heard[pid]
	if h == nil {
		h = &heard{}
		l.heard[pid] = h
	}
	h.console = true
	text = strings.TrimSpace(text)
	if r := repeated.FindStringSubmatch(text); r != nil {
		n, _ := strconv.Atoi(r[1])
		return ConsoleLine{pid, h.last, n}, h.last != ""
	}
	h.last = text
	if p, ok := strings.CutPrefix(text, "Map_LoadFile: "); ok {
		h.mapPath = p
	} else if text == "Map_New" {
		h.mapPath = ""
	}
	return ConsoleLine{pid, text, 1}, true
}

// place learns from a line of MTPlugins which Radiant a thread is of.
func (l *ConsoleLog) place(tid int, text string) {
	if m := attached.FindStringSubmatch(text); m != nil {
		pid, _ := strconv.Atoi(m[1])
		l.threads[tid], l.newest, l.heard[pid] = pid, pid, &heard{}
		return
	}
	if m := mainThread.FindStringSubmatch(text); m != nil {
		main, _ := strconv.Atoi(m[1])
		if main != tid { // the thread that attached names the main one
			l.threads[main] = l.radiantOf(tid)
		}
	}
}

// radiantOf is the Radiant a thread is of: as the system says while it runs,
// else as the log said, else the last Radiant that started. An ended thread's
// id can be another program's by now.
func (l *ConsoleLog) radiantOf(tid int) int {
	if pid := l.threadOf(tid); pid != 0 && l.heard[pid] != nil {
		return pid
	}
	if pid := l.threads[tid]; pid != 0 {
		return pid
	}
	return l.newest
}

// Hears reports whether the log holds the console of the Radiant of that pid:
// not with MTPlugins older than 1.2.0, nor without it.
func (l *ConsoleLog) Hears(pid int) bool { return l.heard[pid] != nil && l.heard[pid].console }

// Map is the last map that Radiant loaded, "" for none the log holds.
func (l *ConsoleLog) Map(pid int) string {
	if h := l.heard[pid]; h != nil {
		return h.mapPath
	}
	return ""
}
