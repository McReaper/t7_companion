package build

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/McReaper/t7_companion/internal/radiant"
)

// runHeardLight runs the light bake and puts in its result what its Radiant
// printed as wrong, whether it wrote its .led or not. That Radiant has no
// bridge and no console: MTPlugins writes what it prints to a log, where its
// lines are told by its process.
func runHeardLight(ctx context.Context, bin, mapSrc, led, quality string) StageResult {
	log := radiant.OpenConsole(radiant.ConsolePath(filepath.Dir(bin)))
	var pids []int
	sr := runLight(context.WithValue(ctx, pidKey{}, func(pid int) {
		pids = append(pids, pid)
		runsIn(ctx, pid)
	}), bin, mapSrc, led, quality)

	var problems radiant.Problems
	for _, l := range log.Read() {
		if slices.Contains(pids, l.PID) && radiant.IsProblem(l.Text) {
			problems.Add(l.Text, l.Times)
		}
	}
	sr.Warnings = problems.Kinds()
	switch {
	case len(pids) == 0: // it never ran
	case !slices.ContainsFunc(pids, log.Hears):
		addNote(&sr, "what Radiant printed could not be read, so the bake may have warned of something: MTPlugins 1.2.0 or later writes it to "+radiant.ConsoleName)
	case len(sr.Warnings) > 0:
		addNote(&sr, "what Radiant printed is in "+radiant.ConsoleName)
	}
	return sr
}

// Bakes are the processes of the light bakes under way among these builds:
// what their Radiants print is in the builds' reports.
func Bakes(states []State) []int {
	var pids []int
	for _, s := range states {
		if sp := s.stage(); sp != nil && sp.Name == "light" && !s.Done && !s.Lost && sp.PID != 0 {
			pids = append(pids, sp.PID)
		}
	}
	return pids
}
