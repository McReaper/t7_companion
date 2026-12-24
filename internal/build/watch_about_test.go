package build

import (
	"reflect"
	"testing"
	"time"
)

// TestRecordWatcherSaysWhatEachLineIsAbout: a build t7kb ran is its starter's,
// what the Launcher ran is about its target alone.
func TestRecordWatcherSaysWhatEachLineIsAbout(t *testing.T) {
	w, _ := recordWatch(t, nil)
	var about [][]string
	w.Out = func(a []string, _ string) { about = append(about, a) }
	leak := func(name string) { writeRecord(t, w, "map_source/zm/"+name+".lin", "1 2 3\n") }

	writeRecord(t, w, "usermaps/zm_hand/zone_source/all/assetinfo/zm_hand.deps", "version,1,1\n")
	writeRecord(t, w, "mods/hand_mod/zone_source/all/assetinfo/zm_mod.deps", "version,1,1\n")
	leak("zm_hand") // no .d3dbsp: it stopped
	w.Tick()
	if want := [][]string{{"hand_mod"}, {"zm_hand"}, {"zm_hand"}}; !reflect.DeepEqual(about, want) {
		t.Errorf("what the Launcher ran:\n got %q\nwant %q", about, want)
	}

	about = nil
	s := State{Target: "zm_x", Kind: "usermap", PID: 7, Started: w.start, Running: "link",
		Plan: []StagePlan{{Name: "link", Started: w.start.Add(time.Second)}}}
	w.Builds = func() []State { return []State{s} }
	writeRecord(t, w, "usermaps/zm_x/zone_source/all/assetinfo/zm_x.deps", "version,1,1\n")
	writeRecord(t, w, "share/raw/maps/zm/zm_x.led", "")
	writeRecordAt(t, w, "share/raw/maps/zm/zm_x.d3dbsp", "", time.Minute) // lit before its compile
	leak("zm_x")
	w.Tick() // the stale lighting, the leak, the stage's start
	s.Done, s.Ended, s.Report = true, w.start.Add(time.Minute), Report{OK: true}
	w.Tick()
	mine := []string{"build:zm_x", "zm_x"}
	if want := [][]string{mine, mine, mine, mine}; !reflect.DeepEqual(about, want) {
		t.Errorf("a build t7kb ran:\n got %q\nwant %q", about, want)
	}

	about = nil
	s.Target, s.Started, s.Done, s.Lost, s.Report = "zm_lost", w.start.Add(time.Hour), false, false, Report{}
	w.Tick()
	s.Lost = true
	w.Tick()
	mine = []string{"build:zm_lost", "zm_lost"}
	if want := [][]string{mine, mine}; !reflect.DeepEqual(about, want) {
		t.Errorf("a build's stage, then the end of its process:\n got %q\nwant %q", about, want)
	}
}
