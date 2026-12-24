package zone

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Changed lists the source files the last link read that have changed since:
// modified after the timestamp the linker recorded in <zone>.deps, or gone.
// The .zone and .zpkg files are among them; GDTs are not (the linker records a
// hash per GDT asset instead), so a GDT edit has to be checked separately.
func Changed(dir, zoneName string) ([]string, error) {
	path := filepath.Join(dir, zoneName+".deps")
	files, err := depFiles(path)
	if err != nil {
		return nil, err
	}
	link, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	var (
		mu      sync.Mutex
		changed []string
		wg      sync.WaitGroup
		next    = make(chan dep)
	)
	for range 16 { // stat is I/O-bound: a few workers hide the latency
		wg.Add(1)
		go func() {
			defer wg.Done()
			for d := range next {
				if st, err := os.Stat(d.path); err != nil || stampOf(st.ModTime(), link.ModTime()) > d.stamp {
					mu.Lock()
					changed = append(changed, d.path)
					mu.Unlock()
				}
			}
		}()
	}
	for _, d := range files {
		next <- d
	}
	close(next)
	wg.Wait()
	sort.Strings(changed)
	return changed, nil
}

// stampOf is what a link that ended at link records for a file saved at saved:
// its Unix time, moved by the hour between the two when only one of them is in
// daylight saving time, as the C runtime of the mod tools does. Without it, a
// file saved in summer looks changed after every link of the winter.
func stampOf(saved, link time.Time) int64 {
	_, atSave := saved.Local().Zone()
	_, atLink := link.Local().Zone()
	return saved.Unix() + int64(atLink-atSave)
}

type dep struct {
	path  string
	stamp int64
}

// depFiles reads the `\tfile,<path>,<unix time>[,hash…]` lines, each path once.
func depFiles(path string) ([]dep, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	seen := map[string]bool{}
	var out []dep
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line, ok := strings.CutPrefix(sc.Text(), "\tfile,")
		if !ok {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 2 || seen[parts[0]] {
			continue
		}
		stamp, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			continue
		}
		seen[parts[0]] = true
		out = append(out, dep{parts[0], stamp})
	}
	return out, sc.Err()
}
