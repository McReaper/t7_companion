package gdt

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var donorCache sync.Map // root + "|" + semantic -> donor

// slotSemantic is the image semantic the texture slot a material field fills
// expects, from the techset its material type resolves to.
func (w *Workspace) slotSemantic(materialType, field string) (string, error) {
	if materialType == "" || field == "" {
		return "", fmt.Errorf("image: give semantic, or material_type + field to derive it from the techset")
	}
	ts, err := w.Techsets.Resolve(materialType)
	if err != nil {
		return "", err
	}
	var fields []string
	for _, s := range ts.Textures {
		if s.Field == field && s.Semantic != "" {
			return s.Semantic, nil
		}
		if s.Field != "" { // a fixed image reads no field
			fields = append(fields, s.Field)
		}
	}
	return "", fmt.Errorf("image: material type %q has no texture slot %q (it reads: %s)", materialType, field, strings.Join(fields, ", "))
}

// imageFields builds an image asset's fields from a texture: the semantic comes
// from the spec (or the techset slot it fills), everything else from the stock
// images of the same semantic — the settings Treyarch actually ships for it. A
// compression set by the request (method) is left alone.
func (w *Workspace) imageFields(spec *ImageSpec, method string) ([]Field, []Issue, string, error) {
	var issues []Issue
	sem := spec.Semantic
	if sem == "" {
		var err error
		if sem, err = w.slotSemantic(spec.MaterialType, spec.Field); err != nil {
			return nil, nil, "", err
		}
	}
	if spec.Texture == "" {
		return nil, nil, "", fmt.Errorf("image: texture path is required")
	}
	d, err := w.imageDonor(sem)
	if err != nil {
		return nil, nil, "", err
	}
	a := &Asset{Fields: append([]Field(nil), d.fields...)}
	a.Set("baseImage", Quote(strings.ReplaceAll(spec.Texture, "/", `\`)))
	a.Set("semantic", Quote(sem))

	p := filepath.Join(w.Root, filepath.FromSlash(strings.ReplaceAll(spec.Texture, `\`, "/")))
	switch wd, ht, err := imageSize(p); {
	case os.IsNotExist(err):
		issues = append(issues, Issue{"error", "baseImage", fmt.Sprintf("texture %s does not exist (path is relative to the mod-tools root)", spec.Texture), ""})
	case err != nil:
		// unknown format: nothing to check
	case !pow2(wd) || !pow2(ht):
		issues = append(issues, Issue{"error", "baseImage", fmt.Sprintf("texture is %dx%d — BO3 needs power-of-two dimensions", wd, ht), ""})
	}
	cm, _ := a.Get("compressionMethod")
	note := fmt.Sprintf("settings = each field's most common value across %d stock %s images (compressionMethod %q, override with set)", d.n, sem, Unquote(cm))
	if method != "" || cm != noAlpha || d.keepsAlpha == "" {
		return a.Fields, issues, note, nil
	}
	switch varies, err := alphaVaries(p); {
	case varies:
		a.Set("compressionMethod", d.keepsAlpha)
		note = fmt.Sprintf("settings = each field's most common value across %d stock %s images, but the texture's alpha varies: "+
			"compressionMethod %q, which keeps it (override with set)", d.n, sem, Unquote(d.keepsAlpha))
	case err != nil && !os.IsNotExist(err) && readsAlpha(spec.MaterialType):
		issues = append(issues, Issue{"warning", "compressionMethod", fmt.Sprintf("%s reads the texture's alpha, and %q drops it: "+
			"if this texture's alpha matters, set compressionMethod (stock images that keep it mostly use %q)", spec.MaterialType, noAlpha, Unquote(d.keepsAlpha)), ""})
	}
	return a.Fields, issues, note, nil
}

// noAlpha is the compressionMethod that drops a texture's alpha.
const noAlpha = "compressed no alpha"

// readsAlpha reports whether a material type shapes the surface by its color
// map's alpha: decals, cutouts and blends.
func readsAlpha(materialType string) bool {
	for _, p := range []string{"lit_decal", "lit_alphatest", "lit_transparent"} {
		if strings.HasPrefix(strings.ToLower(materialType), p) {
			return true
		}
	}
	return false
}

// imageDonor returns, for each field stock images of that semantic carry, the
// value most of them use — Treyarch's settings for that kind of texture (e.g.
// 10,612 of 10,636 normalMaps are "compressed"), with no path left over from a
// single donor.
func (w *Workspace) imageDonor(sem string) (donor, error) {
	key := w.Root + "|" + sem
	if v, ok := donorCache.Load(key); ok {
		return v.(donor), nil
	}
	stock, err := w.indexedFiles(func(rel string, _ *fileEntry) bool { return w.isStockRel(rel) })
	if err != nil {
		return donor{}, err
	}
	needle := []byte(`"semantic" "` + sem + `"`)
	var mu sync.Mutex
	counts := map[string]map[string]int{} // key -> value -> images
	n := 0
	w.readEach(stock, func(_ string, b []byte, err error) {
		if err != nil || !bytes.Contains(b, needle) {
			return
		}
		f, err := Parse(b)
		if err != nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		n += countImageFields(f, sem, counts)
	})
	if n == 0 {
		if len(stock) == 0 {
			return donor{}, fmt.Errorf("no stock GDTs known (stock.gdtdef missing or empty) to take %s image settings from", sem)
		}
		return donor{}, fmt.Errorf("no stock image with semantic %q to take settings from", sem)
	}
	d := donor{fields: majorityFields(counts, n), n: n}
	delete(counts["compressionMethod"], noAlpha)
	d.keepsAlpha, _ = mostCommon(counts["compressionMethod"])
	donorCache.Store(key, d)
	return d, nil
}

// countImageFields adds the fields of f's images of semantic sem to counts
// (key -> value -> images) and returns how many images that was.
func countImageFields(f *File, sem string, counts map[string]map[string]int) int {
	n := 0
	for _, a := range f.Assets {
		if v, _ := a.Get("semantic"); a.Type != "image" || v != sem {
			continue
		}
		n++
		for _, fl := range a.Fields {
			if counts[fl.Key] == nil {
				counts[fl.Key] = map[string]int{}
			}
			counts[fl.Key][fl.Value]++
		}
	}
	return n
}

// majorityFields keeps, for each key most of the n images carry, its most common
// value (ties: the smallest), sorted by key.
func majorityFields(counts map[string]map[string]int, n int) []Field {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys) // goroutines saw files in any order
	fields := make([]Field, 0, len(keys))
	for _, k := range keys {
		best, total := mostCommon(counts[k])
		if total*2 <= n {
			continue // a key only a minority of images carry is one of their quirks, not a setting
		}
		fields = append(fields, Field{Key: k, Value: best})
	}
	return fields
}

// mostCommon is the value most images have (ties: the smallest), and how many
// images have one.
func mostCommon(values map[string]int) (best string, total int) {
	bestN := 0
	for v, c := range values {
		total += c
		if c > bestN || (c == bestN && v < best) {
			best, bestN = v, c
		}
	}
	return best, total
}

// donor is the settings of a semantic's stock images.
type donor struct {
	fields     []Field // each field's most common value
	n          int     // images it was built from
	keepsAlpha string  // the most common compressionMethod among those that keep the alpha
}

func pow2(n int) bool { return n > 0 && n&(n-1) == 0 }
