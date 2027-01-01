package game

import (
	"context"
	"image"
	"math"
	"slices"
	"time"

	"github.com/McReaper/t7_companion/internal/level/picture"
)

// Shot is a picture of a series.
type Shot struct {
	N     int           // from 1, as asked for
	At    time.Duration // since the series began
	Image *image.RGBA
	tiles []rgb // the whole picture's, before it was scaled down
}

// Series is what a series gave.
type Series struct {
	Shots    []Shot
	Replaced []int // the pictures taken halfway through a frame, whose witness is in their place
	Dropped  []int // those that had none, and are left out
}

// near is how close in time two pictures are to be compared: further apart,
// the game itself may have changed.
const near = time.Second

// Take takes count pictures of the window, one every every, or as fast as they
// come when that is slower, each kept with its longer side at most side: a
// long series of a large window would hold a gigabyte. One that has time to spare before the next is
// followed by a second, its witness, taken at once: two pictures that close
// show the same thing unless one was copied halfway through a frame.
func Take(ctx context.Context, w Window, count int, every time.Duration, side int) (Series, error) {
	var shots, all []Shot
	start := time.Now()
	shoot := func(n int) error {
		at := time.Since(start)
		img, err := w.Picture()
		if err != nil {
			return err
		}
		pw, ph := picture.Fit(img.Rect.Dx(), img.Rect.Dy(), side)
		all = append(all, Shot{n, at, picture.Shrink(img, pw, ph), tiles(img)})
		return nil
	}
	for n := 1; n <= count; n++ {
		if err := wait(ctx, time.Until(start.Add(time.Duration(n-1)*every))); err != nil {
			return Series{}, err
		}
		before := time.Now()
		if err := shoot(n); err != nil {
			return Series{}, err
		}
		shots = append(shots, all[len(all)-1])
		took := time.Since(before)
		if n == count || every > 3*took {
			if err := shoot(0); err != nil {
				return Series{}, err
			}
		}
	}
	return sift(shots, all), nil
}

// wait waits d, or until ctx ends.
func wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// sift takes the spoiled pictures out of shots, each compared with the
// pictures taken around it, witnesses (N 0) included.
func sift(shots, all []Shot) Series {
	var out Series
	for _, s := range shots {
		i := slices.IndexFunc(all, func(a Shot) bool { return a.N == s.N })
		if !spoiled(s.tiles, around(all, i)) {
			out.Shots = append(out.Shots, s)
			continue
		}
		if i+1 < len(all) && all[i+1].N == 0 {
			out.Shots = append(out.Shots, Shot{s.N, all[i+1].At, all[i+1].Image, all[i+1].tiles})
			out.Replaced = append(out.Replaced, s.N)
			continue
		}
		out.Dropped = append(out.Dropped, s.N)
	}
	return out
}

// around are the tiles of the pictures taken near the i-th: its witness alone
// when it has one, else up to three on each side.
func around(all []Shot, i int) [][]rgb {
	if i+1 < len(all) && all[i+1].N == 0 {
		return [][]rgb{all[i+1].tiles}
	}
	var out [][]rgb
	for j := max(0, i-3); j < min(len(all), i+4); j++ {
		if d := all[j].At - all[i].At; j != i && d.Abs() <= near {
			out = append(out, all[j].tiles)
		}
	}
	return out
}

// tile is the side of the squares the graphics card finishes one by one.
const tile = 16

type rgb [3]float64

// tiles is the mean color of each tile of a picture, its last partial row and
// column left out.
func tiles(img *image.RGBA) []rgb {
	cols, rows := img.Rect.Dx()/tile, img.Rect.Dy()/tile
	out := make([]rgb, cols*rows)
	for y := range rows * tile {
		row := img.Pix[y*img.Stride:]
		for x := range cols * tile {
			m := &out[y/tile*cols+x/tile]
			for c := range m {
				m[c] += float64(row[x*4+c]) / (tile * tile)
			}
		}
	}
	return out
}

// A picture copied halfway through a frame has all its tiles, or those the
// graphics card had done, lifted by about 16 levels, as much in red, green and
// blue: no light of the game's does that (measured on real captures).
const (
	liftMin, liftMax = 9, 21
	liftSpread       = 6    // the most the three colors may differ by
	liftShare        = 0.12 // of the picture's tiles
)

// spoiled reports whether a picture was copied halfway through a frame, next
// to the pictures taken around it.
func spoiled(pic []rgb, others [][]rgb) bool {
	lifted := 0
	for i, p := range pic {
		var d rgb
		for c := range d {
			v := make([]float64, 0, len(others))
			for _, o := range others {
				if len(o) == len(pic) { // the window was resized meanwhile
					v = append(v, o[i][c])
				}
			}
			if len(v) == 0 {
				return false
			}
			d[c] = p[c] - median(v)
		}
		mean := (d[0] + d[1] + d[2]) / 3
		if mean > liftMin && mean < liftMax && max(d[0], d[1], d[2])-min(d[0], d[1], d[2]) < liftSpread {
			lifted++
		}
	}
	return float64(lifted) > liftShare*float64(len(pic))
}

func median(v []float64) float64 {
	slices.Sort(v)
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

// Side is the longest side a picture of count needs on a sheet whose longer
// side is sheet.
func Side(count, sheet int) int {
	return max(1, sheet/int(math.Ceil(math.Sqrt(float64(max(count, 1))))))
}

// Black reports whether a picture is black all over.
func Black(img *image.RGBA) bool {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		if img.Pix[i] > 2 || img.Pix[i+1] > 2 || img.Pix[i+2] > 2 {
			return false
		}
	}
	return true
}
