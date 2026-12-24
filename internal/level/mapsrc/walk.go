package mapsrc

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/mapfile"
	"github.com/McReaper/t7_companion/internal/level/geom"
)

// maxDepth is how deep prefabs may hold prefabs: past it, one holds itself.
const maxDepth = 16

// Placed is an entity, or one of its brushes or patches, where it stands in the
// map.
type Placed struct {
	Brush  *mapfile.Brush // nil for the entity itself
	Entity *mapfile.Entity
	File   string // the .map that holds it, relative to map_source, with slashes
	in     *placing
}

// placing is a map as it is read: the one asked for, or a prefab placed in it.
type placing struct {
	prefab *mapfile.Entity // its misc_prefab, nil for the map asked for
	in     *placing        // what places it
	number int             // 1 for the first prefab met, and so on
	file   string          // relative to map_source, with slashes
	layers string          // before a layer's name in the map asked for: the prefabs' models, "/" after each
	at     transform
}

// autoName is a name Radiant gave, to link two entities.
var autoName = regexp.MustCompile(`^auto\d+$`)

// Key is an entity's value for a key as cod2map writes it: its own, else the
// one of the prefab it is in, and so on up; and a name Radiant gave is that
// prefab's alone, auto1 being pf12_auto1. Not for origin, angles, model and
// classname, which a prefab keeps to itself.
func (p Placed) Key(key string) (string, bool) {
	for e, in := p.Entity, p.in; ; e, in = in.prefab, in.in {
		if v, ok := e.Key(key); ok {
			if in.number > 0 && autoName.MatchString(v) {
				v = fmt.Sprintf("pf%d_%s", in.number, v)
			}
			return v, true
		}
		if in.prefab == nil {
			return "", false
		}
	}
}

// Missing is a prefab the map places that isn't there.
type Missing struct {
	Model string // the misc_prefab's model
	File  string // the .map that places it
	ID    string // the misc_prefab's GUID
	At    mapfile.Vec3
}

// transform is where a prefab's space stands in the map: p goes to
// origin + turn·p.
type transform struct {
	turn   [3]mapfile.Vec3 // rows
	origin mapfile.Vec3
}

var still = transform{turn: [3]mapfile.Vec3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}}

func (t transform) point(p mapfile.Vec3) mapfile.Vec3 {
	var out mapfile.Vec3
	for i, row := range t.turn {
		out[i] = t.origin[i] + geom.Dot(row, p)
	}
	return out
}

// then is the transform of what stands at u inside t.
func (t transform) then(u transform) transform {
	out := transform{origin: t.point(u.origin)}
	for i := range 3 {
		for j := range 3 {
			out.turn[i][j] = geom.Dot(t.turn[i], mapfile.Vec3{u.turn[0][j], u.turn[1][j], u.turn[2][j]})
		}
	}
	return out
}

// placement is where a misc_prefab puts its map: its origin and its angles
// (pitch, yaw and roll, a positive pitch looking down). Its modelscale scales
// nothing: zm_giant's prefabs that have one are compiled at their own size.
func placement(e *mapfile.Entity) transform {
	t := still
	t.origin, _ = geom.Origin(e)
	if v, ok := e.Key("angles"); ok {
		if a, ok := geom.ParseVec3(v); ok {
			t.turn = turnOf(a)
		}
	}
	return t
}

// turnOf is the rotation of angles, in degrees: roll about x, then pitch about
// y, then yaw about z.
func turnOf(a mapfile.Vec3) [3]mapfile.Vec3 {
	sp, cp := math.Sincos(a[0] * math.Pi / 180)
	sy, cy := math.Sincos(a[1] * math.Pi / 180)
	sr, cr := math.Sincos(a[2] * math.Pi / 180)
	return [3]mapfile.Vec3{
		{cp * cy, sr*sp*cy - cr*sy, cr*sp*cy + sr*sy},
		{cp * sy, sr*sp*sy + cr*cy, cr*sp*sy - sr*cy},
		{-sp, sr * cp, cr * cp},
	}
}

// Planes are the brush's, in the map's space, each pointing into it.
func (p Placed) Planes() ([]geom.Plane, error) {
	faces, err := p.Brush.Faces()
	if err != nil {
		return nil, err
	}
	out := make([]geom.Plane, len(faces))
	for i, f := range faces {
		var pts [3]mapfile.Vec3
		for k, v := range f.Points {
			pts[k] = p.in.at.point(v)
		}
		out[i] = geom.PlaneOf(pts)
	}
	return out, nil
}

// Rows are the control points of a curve or mesh, in the map's space.
func (p Placed) Rows() ([][]mapfile.Vec3, error) {
	patch, err := p.Brush.Patch()
	if err != nil {
		return nil, err
	}
	out := make([][]mapfile.Vec3, len(patch.Rows))
	for i, row := range patch.Rows {
		for _, v := range row {
			out[i] = append(out[i], p.in.at.point(v.Pos))
		}
	}
	return out, nil
}

// Origin is where the entity stands, in the map's space: Radiant writes no
// origin for one at 0 0 0.
func (p Placed) Origin() mapfile.Vec3 {
	o, _ := geom.Origin(p.Entity)
	return p.in.at.point(o)
}

// Centre is the middle of the points the brush's faces are written with: near
// it, even when it encloses nothing.
func (p Placed) Centre() mapfile.Vec3 {
	faces, _ := p.Brush.Faces()
	var box geom.Box
	for _, f := range faces {
		for _, v := range f.Points {
			box.Add(v)
		}
	}
	return p.in.at.point(box.Centre())
}

// walker reads the maps of one Walk, each file once.
type walker struct {
	root    string // map_source
	files   map[string]*mapfile.Map
	ignored []string // the layers cod2map leaves out, in lower case
	fn      func(Placed)
	missing []Missing
	placed  int // the prefabs so far
}

// Walk calls fn with every entity of the .map at path and of the prefabs it
// places, each followed by its brushes and patches, and returns the prefabs
// that aren't there. mapSource is the install's map_source, which a prefab's
// model is relative to.
func Walk(mapSource, path string, fn func(Placed)) ([]Missing, error) {
	w := &walker{root: mapSource, files: map[string]*mapfile.Map{}, fn: fn}
	rel, err := filepath.Rel(mapSource, path)
	if err != nil {
		rel = path
	}
	m, err := w.read(path)
	if err != nil {
		return nil, err
	}
	for _, l := range m.Layers() {
		if slices.Contains(l.Flags, "ignore") {
			w.ignored = append(w.ignored, strings.ToLower(l.Name))
		}
	}
	if err := w.walk(path, &placing{file: filepath.ToSlash(rel), at: still}, 0); err != nil {
		return nil, err
	}
	return w.missing, nil
}

func (w *walker) read(path string) (*mapfile.Map, error) {
	key := strings.ToLower(filepath.Clean(path))
	if m, ok := w.files[key]; ok {
		return m, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m, err := mapfile.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	w.files[key] = m
	return m, nil
}

// leaves tells whether a layer, or one it is in, is left out: the map asked for
// alone says so, a prefab's layers there under the prefab's path. What the
// prefab's own file flags counts for nothing (zm_giant_light.map's
// treasure_chest_temp is in the compiled zm_giant).
func (w *walker) leaves(in *placing, layer string) bool {
	layer = strings.ToLower(in.layers + layer)
	return slices.ContainsFunc(w.ignored, func(l string) bool { return layer == l || strings.HasPrefix(layer, l+"/") })
}

func (w *walker) walk(path string, in *placing, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("%s: prefabs %d deep: one places itself", in.file, depth)
	}
	m, err := w.read(path)
	if err != nil {
		return err
	}
	for _, e := range m.Entities {
		if w.leaves(in, e.Layer()) {
			continue
		}
		if strings.EqualFold(e.Class(), "misc_prefab") {
			if err := w.prefab(e, in, depth); err != nil {
				return err
			}
			continue
		}
		w.fn(Placed{Entity: e, File: in.file, in: in})
		for _, b := range e.Brushes() {
			if b.Kind() != mapfile.KindEmpty && !w.leaves(in, b.Layer()) {
				w.fn(Placed{Brush: b, Entity: e, File: in.file, in: in})
			}
		}
	}
	return nil
}

func (w *walker) prefab(e *mapfile.Entity, in *placing, depth int) error {
	model, _ := e.Key("model")
	model = strings.ReplaceAll(model, `\`, "/")
	w.placed++
	here := &placing{prefab: e, in: in, number: w.placed, file: model, layers: in.layers + model + "/", at: in.at.then(placement(e))}
	err := fs.ErrNotExist
	if model != "" {
		err = w.walk(filepath.Join(w.root, filepath.FromSlash(model)), here, depth+1)
	}
	if errors.Is(err, fs.ErrNotExist) {
		w.missing = append(w.missing, Missing{Model: model, File: in.file, ID: e.Guid(), At: here.at.origin})
		return nil
	}
	return err
}
