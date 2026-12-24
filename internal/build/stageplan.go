package build

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// StagePlan is a stage a build runs: its settings and how long it took last
// time, then, once it runs, since when and in which process.
type StagePlan struct {
	Name        string            `json:"name"`
	Args        map[string]string `json:"args,omitempty"`
	LastSeconds float64           `json:"last_seconds,omitempty"` // the last time it ended well on the target with these args
	Started     time.Time         `json:"started,omitzero"`
	PID         int               `json:"pid,omitempty"`
	Alive       bool              `json:"alive,omitempty"` // read only, of the stage running: its process runs
}

// stagePlans are the stages the build runs, with what they took last.
func (p *buildPlan) stagePlans(last map[string]float64) []StagePlan {
	var out []StagePlan
	for _, name := range p.planned() {
		sp := StagePlan{Name: name, Args: p.stageArgs(name)}
		sp.LastSeconds = last[sp.key()]
		out = append(out, sp)
	}
	return out
}

// stageArgs are the settings the stage runs with, of those the build was asked.
func (p *buildPlan) stageArgs(stage string) map[string]string {
	args := map[string]string{}
	switch stage {
	case "gdt":
		if p.o.GDTRebuild {
			args["rebuild"] = "true"
		}
	case "compile":
		if p.o.OnlyEnts {
			args["onlyents"] = "true"
		}
	case "light":
		args["quality"] = p.quality
	case "link":
		args["language"] = p.language
		if p.o.FreshXpak {
			args["fresh_xpak"] = "true"
		}
	}
	return args
}

// settings are the stage's args in words: a switch by its name, any other by
// its value ("medium", "english, fresh_xpak").
func (s StagePlan) settings() string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(s.Args)) {
		if v := s.Args[k]; v != "true" {
			out = append(out, v)
			continue
		}
		out = append(out, k)
	}
	return strings.Join(out, ", ")
}

// key names the stage with its settings: a high bake's time says nothing of a
// medium one's.
func (s StagePlan) key() string { return strings.TrimSpace(s.Name + " " + s.settings()) }

// startedLine says the stage started: "zm_x: light started (medium; 74 s last
// time)".
func (s StagePlan) startedLine(target string) string {
	var more []string
	if t := s.settings(); t != "" {
		more = append(more, t)
	}
	if s.LastSeconds > 0 {
		more = append(more, fmt.Sprintf("%.0f s last time", s.LastSeconds))
	}
	line := target + ": " + s.Name + " started"
	if len(more) > 0 {
		line += " (" + strings.Join(more, "; ") + ")"
	}
	return line
}

// tookLast is what each stage took the last time it ended well on the target,
// by its key: what the state's build adds to what it knew.
func (s State) tookLast() map[string]float64 {
	last := maps.Clone(s.Last)
	if last == nil {
		last = map[string]float64{}
	}
	for _, sp := range s.Plan {
		for _, r := range s.Report.Stages {
			if r.Name == sp.Name && r.OK {
				last[sp.key()] = r.Seconds
			}
		}
	}
	return last
}

// stage is the plan of the stage running now, nil between two.
func (s *State) stage() *StagePlan {
	i := slices.IndexFunc(s.Plan, func(sp StagePlan) bool { return sp.Name == s.Running })
	if i < 0 {
		return nil
	}
	return &s.Plan[i]
}

// pidKey is where a build's context holds who hears a stage's process.
type pidKey struct{}

// runsIn tells the build of ctx which process its stage runs in.
func runsIn(ctx context.Context, pid int) {
	if hear, ok := ctx.Value(pidKey{}).(func(int)); ok {
		hear(pid)
	}
}
