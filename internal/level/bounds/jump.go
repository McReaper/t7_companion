package bounds

import (
	"math"
	"slices"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
)

const (
	headings = 16 // the directions a jump is tried in
	stride   = 4  // the columns between two looks along a jump: 8 units, where a body is 30
	every    = 2  // the columns between two places jumped from
)

// jumps are the sprinting jumps from a place, over each side where the floor
// ends: where they land, or the place itself when they leave the map.
func (f *flood) jumps(p place) []arrival {
	if p.x%every != 0 || p.y%every != 0 {
		return nil
	}
	var out []arrival
	at := reader{grid: &f.grid}
	x, y := p.middle()
	for i := range headings {
		dy, dx := math.Sincos(2 * math.Pi * float64(i) / headings)
		if t, i := at.at(columnAt(mapfile.Vec3{x + dx*(radius+cell), y + dy*(radius+cell)})); t.goesOn(i, p.z) {
			continue
		}
		a := f.jump(p, dx, dy)
		switch {
		case a.what == stands && !f.known(&at, a.column, a.z):
			out = append(out, a)
		case a.what == falls || a.what == unzoned:
			out = append(out, arrival{p, a.what, &a.column})
		}
	}
	return out
}

// jump follows a sprinting jump along a direction to where it ends: on a floor,
// or straight down from what stops it.
func (f *flood) jump(p place, dx, dy float64) arrival {
	x, y := p.middle()
	c, z := p.column, p.z
	for d := stride * cell; d <= 2*across; d += stride * cell {
		on := columnAt(mapfile.Vec3{x + dx*d, y + dy*d})
		half := (d - across/2) / (across / 2)
		feet := p.z + leap*(1-half*half)
		floor, over := f.around(on, z)
		if over < max(z, feet)+crouch {
			break
		}
		c = on
		if floor.hi >= feet {
			break
		}
		z = feet
		if mx, my := on.middle(); f.guard(mx, my, z, z+stand) {
			return arrival{place: place{c, z}, what: guarded}
		}
	}
	what, h := f.to(c, z, 0)
	return arrival{place: place{c, h}, what: what}
}

// plain tells whether a leak that takes a jump goes by one that takes none, on
// the same storey: they are one opening.
func (f *flood) plain(l leak) bool {
	return l.over != nil && slices.ContainsFunc(f.leaks, func(o leak) bool {
		if o.over != nil || math.Abs(o.z-l.z) > 2*leap {
			return false
		}
		// how far along the jump it is, from 0 to 1, and how far aside
		x, y, dx, dy := float64(o.x-l.x), float64(o.y-l.y), float64(l.over.x-l.x), float64(l.over.y-l.y)
		t := min(max((x*dx+y*dy)/max(dx*dx+dy*dy, 1), 0), 1)
		return math.Hypot(x-t*dx, y-t*dy)*cell <= 2*radius
	})
}

// goesOn tells whether a column has a floor a player walks on to from z.
func (t *tile) goesOn(i int, z float64) bool {
	for _, s := range t.spans[i] {
		if math.Abs(s.hi-z) <= step {
			return true
		}
	}
	return false
}
