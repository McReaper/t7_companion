package level

import (
	"reflect"
	"testing"
)

// TestWatcherSaysTheMapsALineIsAbout: the map the Radiant has open, and as it
// opens another, that one first, then the one it had.
func TestWatcherSaysTheMapsALineIsAbout(t *testing.T) {
	rw := newRadiantWatch(t, 0)
	var about [][]string
	rw.w.Out = func(a []string, s string) {
		about = append(about, a)
		rw.lines = append(rw.lines, s)
	}
	n := 0
	event := func(name, args string) {
		n++
		rw.f.Event(name, args)
		rw.said(t, n)
	}
	event("console", "ERROR: Can't find xmodel 'x' in gdtDB")
	event("map", `loaded C:\bo3\map_source\zm\ZM_B.map`)
	event("map", `scope 1 C:\bo3\map_source\_prefabs\door.map`)
	event("map", `scope 0 C:\bo3\map_source\zm\ZM_B.map`)
	event("console", "All Probes Done (1.00 s)")
	rw.m.Exit(7)
	rw.said(t, n+1)
	want := [][]string{{"zm_a"}, {"zm_b", "zm_a"}, {"zm_b"}, {"zm_b"}, {"zm_b"}, {"zm_b"}}
	if !reflect.DeepEqual(about, want) {
		t.Errorf("each line's maps:\n got %q\nwant %q\n for %q", about, want, rw.lines)
	}
	if got := aboutMaps("", "zm_new"); !reflect.DeepEqual(got, []string{"zm_new"}) {
		t.Errorf("a Radiant with no map open is about none: %q", got)
	}
}
