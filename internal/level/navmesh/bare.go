package navmesh

import (
	"cmp"
	"math"
	"slices"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

// Bare is a stretch of floor with no mesh.
type Bare struct {
	Box   geom.Box
	At    mapfile.Vec3 // a point of it, the farthest in
	Area  float64
	Width float64 // twice how far At is from its edge

	// Seeded tells that the compiler had a seed on it, and still kept no mesh.
	Seeded bool
}

// ground is the points of a floor, by where they are.
type ground struct {
	points []mapfile.Vec3
	at     map[[2]int][]int
}

func spot(p mapfile.Vec3) [2]int {
	return [2]int{int(math.Round(p[0] / Every)), int(math.Round(p[1] / Every))}
}

// beside are the points next to one, at its height or a step from it, in each
// of the four directions.
func (g *ground) beside(i int) (out [4][]int) {
	k := spot(g.points[i])
	for n, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		for _, j := range g.at[[2]int{k[0] + d[0], k[1] + d[1]}] {
			if math.Abs(g.points[j][2]-g.points[i][2]) <= tall {
				out[n] = append(out[n], j)
			}
		}
	}
	return out
}

// uncovered are the stretches of a floor, a point every Every units, that the
// mesh doesn't hold, the widest first.
func (m *Mesh) uncovered(floor, seeds []mapfile.Vec3) []Bare {
	g := &ground{at: map[[2]int][]int{}}
	for _, p := range floor {
		if m.under(p) < 0 {
			g.at[spot(p)] = append(g.at[spot(p)], len(g.points))
			g.points = append(g.points, p)
		}
	}
	depth, seeded := g.depths(), g.near(seeds)
	done := make([]bool, len(g.points))
	var out []Bare
	for i := range g.points {
		if !done[i] {
			out = append(out, g.stretch(i, done, depth, seeded))
		}
	}
	slices.SortStableFunc(out, func(a, b Bare) int {
		return cmp.Or(cmp.Compare(b.Width, a.Width), cmp.Compare(b.Area, a.Area))
	})
	return out
}

// near are the points a seed stands on.
func (g *ground) near(seeds []mapfile.Vec3) map[int]bool {
	out := map[int]bool{}
	for _, s := range seeds {
		for _, i := range g.at[spot(s)] {
			if math.Abs(g.points[i][2]-s[2]) <= tall {
				out[i] = true
			}
		}
	}
	return out
}

// depths is how many points each is from the edge of its stretch, itself
// included.
func (g *ground) depths() []int {
	depth := make([]int, len(g.points))
	var edge []int
	for i := range g.points {
		b := g.beside(i)
		if slices.ContainsFunc(b[:], func(way []int) bool { return len(way) == 0 }) {
			depth[i] = 1
			edge = append(edge, i)
		}
	}
	for n := 0; n < len(edge); n++ {
		for _, way := range g.beside(edge[n]) {
			for _, j := range way {
				if depth[j] == 0 {
					depth[j] = depth[edge[n]] + 1
					edge = append(edge, j)
				}
			}
		}
	}
	return depth
}

// stretch is the one that holds a point, its points marked done.
func (g *ground) stretch(i int, done []bool, depth []int, seeded map[int]bool) Bare {
	done[i] = true
	group, best := []int{i}, i
	var b Bare
	for n := 0; n < len(group); n++ {
		b.Box.Add(g.points[group[n]])
		b.Seeded = b.Seeded || seeded[group[n]]
		if depth[group[n]] > depth[best] {
			best = group[n]
		}
		for _, way := range g.beside(group[n]) {
			for _, j := range way {
				if !done[j] {
					done[j] = true
					group = append(group, j)
				}
			}
		}
	}
	b.At, b.Area = g.points[best], float64(len(group))*Every*Every
	b.Width = float64(2*depth[best]-1) * Every
	return b
}
