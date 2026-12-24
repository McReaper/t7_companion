package gdt

import (
	"os"
	"path/filepath"
	"strings"
)

// zoneLists are the install's own files of zone lines: the stock assetlists,
// and the zones and packages a map's zone includes.
var zoneLists = []string{"zone_source/all/assetlist/*.csv", "share/raw/zone_source/*.zone", "share/raw/zone_source/*.zpkg"}

// zonedTypes are the linker types the install's zone lists name: the types a
// zone line is known to work for (the linker answers `bad type 'fog'` to
// another). Empty when the install has none of these files.
func (w *Workspace) zonedTypes() map[string]bool {
	w.zonedOnce.Do(func() {
		w.zoned = map[string]bool{}
		for _, pattern := range zoneLists {
			files, _ := filepath.Glob(filepath.Join(w.Root, filepath.FromSlash(pattern)))
			for _, f := range files {
				b, _ := os.ReadFile(f)
				for line := range strings.Lines(string(b)) {
					typ, _, ok := strings.Cut(strings.TrimSpace(line), ",")
					if ok && !strings.HasPrefix(typ, "//") {
						w.zoned[strings.ToLower(strings.TrimSpace(typ))] = true
					}
				}
			}
		}
	})
	return w.zoned
}

// StockNames are the assets of a linker type the stock assetlists have, in
// lower case: the game ships them, whether a GDT defines them or not. An entry
// commented out isn't one.
func (w *Workspace) StockNames(typ string) map[string]bool {
	out := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(w.Root, filepath.FromSlash(zoneLists[0])))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for line := range strings.Lines(string(b)) {
			if t, name, ok := strings.Cut(strings.TrimSpace(line), ","); ok && strings.EqualFold(strings.TrimSpace(t), typ) {
				name, _, _ = strings.Cut(name, ",")
				out[strings.ToLower(strings.TrimSpace(name))] = true
			}
		}
	}
	return out
}
