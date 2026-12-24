package bounds

import (
	"math"
	"testing"
)

// corridor is a floor past the room's hole, from x to X at z, its sides
// closed and its end open.
func corridor(x, X, z float64) []string {
	return []string{box("PAST", "caulk", vec{x, -32, z - 16}, vec{X, 32, z}),
		box("PN", "clip", vec{144, 32, -400}, vec{X, 48, 400}), box("PS", "clip", vec{144, -48, -400}, vec{X, -32, 400})}
}

// pit closes the gap between the room and the corridor from below.
func pit(X float64) string {
	return box("PIT", "caulk", vec{128, -48, -416}, vec{X, 48, -400}) + box("PITW", "clip", vec{128, -48, -400}, vec{144, 48, -16})
}

func TestASprintingJumpCrossesAGap(t *testing.T) {
	past := func(gap, z float64, more ...string) string {
		x := 144 + gap
		end := box("PITE", "clip", vec{x, -32, -400}, vec{x + 16, 32, z - 16})
		return with(append(append(corridor(x, x+160, z), pit(x+16), end), more...)...)
	}
	for name, c := range map[string]struct{ body, want string }{
		"a pit":                        {past(40, 0), "jumping falls at [359 -1 0], 76 wide"},
		"as far as they jump":          {past(230, 0), "jumping falls at [549 -1 0], 76 wide"}, // 220, and the edges under a body's half
		"too far":                      {past(262, 0), ""},
		"farther, to a floor below":    {past(262, -100), "jumping falls at [581 -1 -100], 76 wide"},
		"up to a floor above":          {past(80, 44), "jumping falls at [399 1 44], 76 wide"},
		"to one too high":              {past(80, 56), ""},
		"a wall in the way":            {past(100, 0, box("W", "clip", vec{190, -32, -400}, vec{192, 32, 400})), ""},
		"a hole in it to dive through": {past(100, 0, box("W", "clip", vec{190, -32, -400}, vec{192, 32, 30}), box("W2", "clip", vec{190, -32, 110}, vec{192, 32, 400})), "jumping falls at [419 -1 0], 76 wide"},
		"a ceiling too low to jump":    {past(100, 0, box("C", "clip", vec{100, -32, 60}, vec{244, 32, 400})), ""},
		"then under a table":           {past(40, 0, box("TABLE", "clip", vec{250, -32, 40}, vec{270, 32, 48}), box("OVER", "clip", vec{250, -32, 60}, vec{270, 32, 400})), "jumping falls at [359 1 0], 76 wide"},
		"a trigger that kills midway":  {past(100, 0) + entity("classname=trigger_hurt\ndmg=1000", box("H", "trigger", vec{190, -32, -400}, vec{200, 32, 400})), ""},
		"one their head meets":         {past(100, 0) + entity("classname=trigger_hurt\ndmg=1000", box("H", "trigger", vec{190, -32, 60}, vec{200, 32, 400})), ""},
		"one they jump over":           {past(100, 0) + entity("classname=trigger_hurt\ndmg=1000", box("H", "trigger", vec{190, -32, -400}, vec{200, 32, 20})), "jumping falls at [419 1 0], 76 wide"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := says(check(t, c.body)); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

// Stepping off the edge ends in a trigger: only a jump gets past it, and the
// opening is where they jump.
func TestAJumpOverWhatKillsThemIsAnOpening(t *testing.T) {
	hurt := func(x float64) string {
		return entity("classname=trigger_hurt\ndmg=1000", box("H", "trigger", vec{100, -900, -300}, vec{x, 900, -200}))
	}
	if got, want := says(check(t, with()+hurt(260))), "jumping falls at [141 -3 0], 82 wide"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if got := says(check(t, with()+hurt(900))); got != "" {
		t.Errorf("a trigger wider than any jump: %q", got)
	}
	next := box("NEXT", "caulk", vec{200, -300, -16}, vec{500, 300, 0})
	zone := zones(box("Z1", "volume", vec{-128, -128, 0}, vec{180, 128, 128}))
	if got, want := says(check(t, with(next)+hurt(900)+zone)), "jumping unzoned at [141 -3 0], 82 wide"; got != want {
		t.Errorf("onto a floor with no zone: got  %q\nwant %q", got, want)
	}
}

func TestAJumpThatGoesByAnOpeningIsThatOpening(t *testing.T) {
	at := func(x, y int, z float64) leak { return leak{place: place{column{x, y}, z}, what: falls} }
	over := func(x, y int, z float64, end column) leak {
		l := at(x, y, z)
		l.over = &end
		return l
	}
	for name, c := range map[string]struct {
		jump leak
		want int
	}{
		"off its edge":          {over(-10, 0, 0, column{100, 0}), 1},
		"above it, 100 up":      {over(-50, 0, 2*leap, column{100, 0}), 1},
		"a storey up":           {over(-50, 0, 2*leap+1, column{100, 0}), 2},
		"30 beside it":          {over(-50, 15, 0, column{100, 15}), 1},
		"farther beside it":     {over(-50, 16, 0, column{100, 16}), 2},
		"it stops before":       {over(-50, 0, 0, column{-16, 0}), 2},
		"it goes the other way": {over(16, 0, 0, column{100, 0}), 2},
		"it goes nowhere":       {over(0, 0, 0, column{0, 0}), 1},
	} {
		f := &flood{scene: &scene{}, leaks: []leak{at(0, 0, 0), c.jump}}
		if got := len(f.openings()); got != c.want {
			t.Errorf("%s: %d openings, want %d", name, got, c.want)
		}
	}
	f := &flood{scene: &scene{}, leaks: []leak{over(0, 0, 0, column{9, 9}), over(1, 0, 0, column{9, 9})}}
	if got := f.openings(); len(got) != 1 || math.Abs(got[0].Width-32) > 0.01 {
		t.Errorf("two jumps from one edge: %+v", got)
	}
}
