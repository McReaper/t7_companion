package level

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/radiant"
	"github.com/McReaper/t7_companion/internal/radiant/radianttest"
)

// A bake's warnings come back, those that differ only by numbers folded
// into one; its progress lines do not.
func TestViewReportsWhatTheBakeWarnedOf(t *testing.T) {
	f, c, snap := viewing(t, 401)
	f.Update(func(f *radianttest.Fake) {
		f.BakeConsole = []string{
			"ERROR: Too many shadowing spot lights. Shadow for light at 1.00 2.00 3.00 is being dropped",
			"Probe 2 of 9",
			"ERROR: Too many shadowing spot lights. Shadow for light at -4.50 5.00 6.00 is being dropped",
			"ERROR: probe 7 is buried",
		}
	})
	shot, err := View(context.Background(), c, snap, ViewOptions{Bake: true, Size: 160})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ERROR: Too many shadowing spot lights. Shadow for light at 1.00 2.00 3.00 is being dropped (and 1 more like it: -4.50 5.00 6.00)", "ERROR: probe 7 is buried"}
	if !slices.Equal(shot.Warned, want) {
		t.Errorf("warned %q, want %q", shot.Warned, want)
	}
	lines := make([]string, 12)
	for i := range lines {
		lines[i] = fmt.Sprintf("warning %c", 'a'+i)
	}
	if got := bakeWarnings(lines); len(got) != maxBakeWarnings+1 || got[maxBakeWarnings] != "4 other kinds" {
		t.Errorf("12 kinds: %q", got)
	}
	if got := bakeWarnings(lines[:maxBakeWarnings]); len(got) != maxBakeWarnings || strings.Contains(got[len(got)-1], "other kinds") {
		t.Errorf("%d kinds, as many as are listed: %q", maxBakeWarnings, got)
	}
}

// A bake switches the 3D view to real lighting, runs Radiant's bake, waits
// for the console line that ends it (not the ones before), shoots, and puts
// the user's render back.
func TestViewBakesThenShootsUnderRealLighting(t *testing.T) {
	for _, render := range []string{"", "real", "Real Lighting"} {
		f, c, snap := viewing(t, 401)
		f.Update(func(f *radianttest.Fake) { f.Render = "Fullbright" })
		shot, err := View(context.Background(), c, snap, ViewOptions{Bake: true, Render: render, Size: 160})
		if err != nil {
			t.Fatalf("render %q: %v", render, err)
		}
		if shot.Baked != "All Probes Done (0.02 s)" || f.Baked != 1 || shot.View != "3d" {
			t.Errorf("render %q: baked %q, %d bakes, view %s", render, shot.Baked, f.Baked, shot.View)
		}
		reqs := f.Requests()
		at := func(prefix string) int {
			return slices.IndexFunc(reqs, func(r string) bool { return strings.HasPrefix(r, prefix) })
		}
		real, sub, bake, capture := at("command View/Render Method/Real Lighting"), at("subscribe console"), at("bake"), at("capture")
		if real < 0 || real >= sub || sub >= bake || bake >= capture {
			t.Errorf("render %q: real lighting, subscribe, bake, then capture: %q", render, reqs)
		}
		if f.Render != "Fullbright" {
			t.Errorf("render %q: the user's render is left %q", render, f.Render)
		}
	}
}

func TestViewBakeRefusals(t *testing.T) {
	old := bakeTimeout
	t.Cleanup(func() { bakeTimeout = old })
	bakeTimeout = 200 * time.Millisecond
	for name, c := range map[string]struct {
		o     ViewOptions
		setup func(*radianttest.Fake)
		want  string
	}{
		"a 2D view":             {ViewOptions{View: "top", Bake: true}, nil, "a bake shows in the 3d view"},
		"another render":        {ViewOptions{Bake: true, Render: "fake"}, nil, `render "fake": a bake shows under real lighting`},
		"no end":                {ViewOptions{Bake: true}, func(f *radianttest.Fake) { f.BakeSilent = true }, `bake: Radiant said no "All Probes Done" in 200ms`},
		"the plugin refuses":    {ViewOptions{Bake: true}, func(f *radianttest.Fake) { f.BakeRefused = "Radiant faulted starting the bake" }, "Radiant bake: refused: Radiant faulted starting the bake"},
		"a dialog is open":      {ViewOptions{Bake: true}, func(f *radianttest.Fake) { f.Dialog = "Entity Info" }, "Radiant subscribe: busy: Entity Info"},
		"a render it can't set": {ViewOptions{Bake: true}, func(f *radianttest.Fake) { f.Render = "Fullbright"; f.Dialog = "Entity Info" }, "Entity Info"},
	} {
		f, cl, snap := viewing(t, 402)
		if c.setup != nil {
			f.Update(c.setup)
		}
		before := f.Render
		_, err := View(context.Background(), cl, snap, c.o)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
		if f.Update(func(f *radianttest.Fake) { f.Dialog = "" }); f.Render != before {
			t.Errorf("%s: render left %q, was %q", name, f.Render, before)
		}
	}
}

// The bridge closing while Radiant bakes ends the wait at once.
func TestViewBakeEndsWhenTheBridgeCloses(t *testing.T) {
	f, c, snap := viewing(t, 403)
	f.Update(func(f *radianttest.Fake) { f.BakeSilent = true })
	time.AfterFunc(100*time.Millisecond, c.Close)
	start := time.Now()
	_, err := View(context.Background(), c, snap, ViewOptions{Bake: true})
	if err == nil || !strings.Contains(err.Error(), "bake: the bridge closed before the bake ended") || time.Since(start) > 5*time.Second {
		t.Errorf("%v after %s", err, time.Since(start))
	}
}

// With MTPlugins 1.2.0 the bridge hears no console: the bake's end and its
// errors are in the log MTPlugins writes.
func TestViewHearsABakeInMTPluginsLog(t *testing.T) {
	f, c, snap := viewing(t, 404)
	f.Update(func(f *radianttest.Fake) { f.BakeSilent = true })
	l := newLogWatch(t, attach(404)+console(404, "ERROR: from before", radiant.BakeEnd+" (9.00 s)"))
	now = time.Now
	time.AfterFunc(100*time.Millisecond, func() {
		l.add(attach(405) + console(405, "ERROR: another Radiant's", radiant.BakeEnd+" (5.00 s)") + console(404, "Lightstate 1", "ERROR: no shadow at 1 2 3", "ERROR: no shadow at 4 5 6", radiant.BakeEnd+" (0.80 s)"))
		f.Event("console", "ERROR: the same from the bridge")
	})
	shot, err := View(context.Background(), c, snap, ViewOptions{Bake: true, Size: 160, Console: l.path})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"ERROR: no shadow at 1 2 3 (and 1 more like it: 4 5 6)"}; shot.Baked != "All Probes Done (0.80 s)" || !slices.Equal(shot.Warned, want) {
		t.Errorf("baked %q, warned %q", shot.Baked, shot.Warned)
	}
}
