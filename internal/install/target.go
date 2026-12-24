package install

import (
	"path/filepath"
	"strings"
)

const (
	usermaps = "usermaps"
	mods     = "mods"
)

// Target is a map or a mod of the install at Root.
type Target struct {
	Root, Name string
	Mod        bool
}

// Map is the map of that name.
func Map(root, name string) Target { return Target{Root: root, Name: name} }

// Mod is the mod of that name.
func Mod(root, name string) Target { return Target{root, name, true} }

// Either is what a name can be, a map before a mod.
func Either(root, name string) []Target { return []Target{Map(root, name), Mod(root, name)} }

// Find is the map of that name, else the mod: the first that has a folder. ok is
// false when neither does.
func Find(root, name string) (t Target, ok bool) {
	for _, t := range Either(root, name) {
		if name != "" && isDir(t.Dir()) {
			return t, true
		}
	}
	return Target{}, false
}

// At is the target whose folder dir is.
func At(dir string) Target {
	parent := filepath.Dir(dir)
	return Target{Root: filepath.Dir(parent), Name: filepath.Base(dir), Mod: filepath.Base(parent) == mods}
}

// Glob is the files of every map and mod at a path in its folder, whose parts
// can hold wildcards.
func Glob(root string, path ...string) []string {
	var out []string
	for _, t := range Either(root, "*") {
		out = append(out, t.Glob(path...)...)
	}
	return out
}

// Glob is the target's files at a path in its folder; a name of "*" is every
// map, or every mod.
func (t Target) Glob(path ...string) []string {
	files, _ := filepath.Glob(filepath.Join(append([]string{t.Dir()}, path...)...))
	return files
}

// Kind is what the target is, in a word: usermap or mod.
func (t Target) Kind() string { return strings.TrimSuffix(t.folder(), "s") }

func (t Target) folder() string {
	if t.Mod {
		return mods
	}
	return usermaps
}

// Dir is the target's folder.
func (t Target) Dir() string { return filepath.Join(t.Root, t.folder(), t.Name) }

// ZoneSource is the folder of its zone files, and of what the linker writes.
func (t Target) ZoneSource() string { return filepath.Join(t.Dir(), "zone_source") }

// AssetInfo is where the linker writes its reports for every language.
func (t Target) AssetInfo() string { return filepath.Join(t.ZoneSource(), "all", "assetinfo") }

// Zone is the folder of its fastfiles, which the Launcher publishes.
func (t Target) Zone() string { return filepath.Join(t.Dir(), "zone") }

// MapSource is the folder of the install's .map files.
func MapSource(root string) string { return filepath.Join(root, "map_source") }

// Source is a map's .map, where the Launcher keeps it: in the folder its first
// two letters name.
func (t Target) Source() string {
	return filepath.Join(MapSource(t.Root), t.mode(), t.Name+".map")
}

// Compiled is one of the files a compile or a bake writes for a map, by its
// extension: .d3dbsp, .led.
func (t Target) Compiled(ext string) string {
	return filepath.Join(t.Root, "share", "raw", "maps", t.mode(), t.Name+ext)
}

// mode is the first two letters of the name: zm, mp or cp.
func (t Target) mode() string { return strings.ToLower(t.Name[:min(2, len(t.Name))]) }
