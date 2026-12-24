package build

import (
	"context"
	"io"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestAStagesPlanHoldsItsSettingsAndWhatItTookLast(t *testing.T) {
	root, _ := stateFixture(t, nil)
	took := 74.0
	stage := func(ctx context.Context, label string) StageResult {
		runsIn(ctx, os.Getpid())
		return StageResult{Name: label, OK: true, Seconds: took}
	}
	prev := stageRunner
	stageRunner = func(ctx context.Context, label, dir, exe string, timeout time.Duration, v bool, out io.Writer, args ...string) StageResult {
		sr := prev(ctx, label, dir, exe, timeout, v, out, args...)
		sr.Seconds = stage(ctx, label).Seconds
		return sr
	}
	build := func(o Options) State {
		t.Helper()
		o.ToolsPath, o.Language = root, "english"
		var during State // as status reads it while the light bakes
		lightRunner = func(ctx context.Context, _, _, _, _ string) StageResult {
			sr := stage(ctx, "light")
			during, _ = Status(&o, "zm_test")
			return sr
		}
		if rep, err := RunTracked(&o, "zm_test", io.Discard); err != nil || !rep.OK {
			t.Fatalf("%+v %v", rep, err)
		}
		return during
	}

	s := build(Options{Stages: "compile,light,link", Light: "medium", OnlyEnts: true, GDTRebuild: true, FreshXpak: true})
	names, args := []string{}, []string{}
	for _, sp := range s.Plan {
		names, args = append(names, sp.Name), append(args, sp.settings())
		if sp.LastSeconds != 0 {
			t.Errorf("a first build has no last time: %+v", sp)
		}
	}
	if !slices.Equal(names, s.Planned) || !slices.Equal(args, []string{"rebuild", "onlyents", "medium", "fresh_xpak, english"}) {
		t.Errorf("stages %q, settings %q", names, args)
	}
	light := s.stage()
	if light == nil || light.Name != "light" || light.PID != os.Getpid() || !light.Alive || time.Since(light.Started) > time.Minute {
		t.Errorf("the stage running, its start and its process: %+v", light)
	}
	if link := s.Plan[3]; !link.Started.IsZero() || link.PID != 0 || link.Alive {
		t.Errorf("a stage to come: %+v", link)
	}

	took = 500
	if s := build(Options{Stages: "light", Light: "high", SkipGDT: true}); s.stage().LastSeconds != 0 {
		t.Errorf("a medium bake's time says nothing of a high one's: %+v", s.stage())
	}
	// the build between them ran neither the compile nor a medium bake
	s = build(Options{Stages: "compile,light", Light: "medium", OnlyEnts: true, SkipGDT: true})
	if got := []float64{s.Plan[0].LastSeconds, s.Plan[1].LastSeconds}; !reflect.DeepEqual(got, []float64{74, 74}) {
		t.Errorf("last times %v", got)
	}
	if done, _ := Status(&Options{ToolsPath: root}, "zm_test"); done.stage() != nil {
		t.Errorf("no stage runs once the build ended: %+v", done.stage())
	}
}

// A stage that failed says nothing of how long one takes.
func TestAFailedStageKeepsTheLastTime(t *testing.T) {
	s := State{Last: map[string]float64{"light high": 300, "link english": 40},
		Plan:   []StagePlan{{Name: "light", Args: map[string]string{"quality": "high"}}, {Name: "link", Args: map[string]string{"language": "english"}}},
		Report: Report{Stages: []StageResult{{Name: "light", OK: true, Seconds: 310}, {Name: "link", Seconds: 2}}}}
	if got := s.tookLast(); !reflect.DeepEqual(got, map[string]float64{"light high": 310, "link english": 40}) {
		t.Errorf("%v", got)
	}
	if s.Last["light high"] != 300 {
		t.Error("the state it read is left as it was")
	}
}

func TestStartedLine(t *testing.T) {
	for want, sp := range map[string]StagePlan{
		"zm_x: compile started":                                   {Name: "compile"},
		"zm_x: compile started (12 s last time)":                  {Name: "compile", LastSeconds: 12.4},
		"zm_x: light started (medium)":                            {Name: "light", Args: map[string]string{"quality": "medium"}},
		"zm_x: light started (medium; 74 s last time)":            {Name: "light", Args: map[string]string{"quality": "medium"}, LastSeconds: 74.2},
		"zm_x: link started (fresh_xpak, english; 5 s last time)": {Name: "link", Args: map[string]string{"language": "english", "fresh_xpak": "true"}, LastSeconds: 5},
	} {
		if got := sp.startedLine("zm_x"); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}
