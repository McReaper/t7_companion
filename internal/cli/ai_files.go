package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/McReaper/t7_companion/internal/ai"
	"github.com/McReaper/t7_companion/internal/gdt"
	"github.com/McReaper/t7_companion/internal/install"
	"github.com/McReaper/t7_companion/internal/zone"
)

// aiSource is an AI as ai_get and ai_check read it.
type aiSource struct {
	w  *gdt.Workspace
	in ai.Install
	ai *ai.AI
}

// openAI reads the files of an aitype, or those called name. mapName is the map
// or mod whose copies come first, "" for the stock files alone.
func openAI(toolsPath, name, mapName string) (*aiSource, error) {
	w, err := workspace(toolsPath)
	if err != nil {
		return nil, err
	}
	raw := filepath.Join(w.Root, "share", "raw")
	in := ai.Install{Dirs: []string{raw}}
	if mapName != "" {
		own, err := ownFolder(w.Root, mapName)
		if err != nil {
			return nil, err
		}
		in.Dirs = []string{own, raw}
	}
	if in.XAnim, err = xanims(w, mapName); err != nil {
		return nil, err
	}
	set, err := aiFiles(w, in, name)
	if err != nil {
		return nil, err
	}
	a, err := ai.Read(in, set)
	if err != nil {
		return nil, err
	}
	return &aiSource{w, in, a}, nil
}

// mapScripts are the scripts the game loads for a map, before those they are
// #using: its own, and its mode's gametypes. None without a map.
func mapScripts(in ai.Install, mapName string) []string {
	if mapName == "" {
		return nil
	}
	mode, _, _ := strings.Cut(mapName, "_")
	scripts := []string{"scripts/" + mode + "/" + mapName}
	raw := in.Dirs[len(in.Dirs)-1]
	gametypes, _ := filepath.Glob(filepath.Join(raw, "scripts", mode, "gametypes", "*.gsc"))
	for _, g := range gametypes {
		scripts = append(scripts, "scripts/"+mode+"/gametypes/"+strings.TrimSuffix(filepath.Base(g), ".gsc"))
	}
	return scripts
}

// ownFolder is a map's folder, or a mod's.
func ownFolder(root, name string) (string, error) {
	if filepath.Base(name) != name {
		return "", fmt.Errorf("map %q: give its name alone", name)
	}
	if t, ok := install.Find(root, name); ok {
		return t.Dir(), nil
	}
	return "", fmt.Errorf("no map and no mod is named %q (usermaps/, mods/)", name)
}

// aiFiles is what an aitype names, or the files called name.
func aiFiles(w *gdt.Workspace, in ai.Install, name string) (ai.Set, error) {
	if ext := filepath.Ext(name); strings.HasPrefix(strings.ToLower(ext), ".ai_") {
		return aiFilesNamed(in, strings.TrimSuffix(name, ext))
	}
	v, err := w.ValuesOf(name, "aitype")
	if v == nil && err == nil {
		v, err = w.ValuesOf(name, "vehicle") // it has all but the tree
	}
	if err != nil {
		return ai.Set{}, err
	}
	if v == nil {
		return aiFilesNamed(in, name)
	}
	s := ai.Set{Tree: v["behaviorTreeName"], Machine: v["animStateMachineName"], Selector: v["animSelectorTableName"]}
	for _, k := range []string{"animMappingTableName", "animMappingTableName2", "animMappingTableName3"} {
		if v[k] != "" {
			s.Mappings = append(s.Mappings, v[k])
		}
	}
	if s.Tree+s.Machine+s.Selector == "" && s.Mappings == nil {
		return ai.Set{}, fmt.Errorf("%q names no AI file", name)
	}
	return s, nil
}

// aiFilesNamed are the files of that name, whichever of the four there are.
func aiFilesNamed(in ai.Install, base string) (ai.Set, error) {
	var there [4]string
	for i, f := range [4][2]string{{"behavior", ".ai_bt"}, {"animstatemachines", ".ai_asm"}, {"animtables", ".ai_ast"}, {"animtables", ".ai_am"}} {
		path, err := in.Find(f[0], base+f[1])
		if err != nil {
			return ai.Set{}, err
		}
		if path != "" {
			there[i] = base + f[1]
		}
	}
	if there == [4]string{} {
		return ai.Set{}, fmt.Errorf("no aitype, no vehicle and no .ai_bt, .ai_asm, .ai_ast or .ai_am is named %q (a map's own files need the map)", base)
	}
	s := ai.Set{Tree: there[0], Machine: there[1], Selector: there[2]}
	if there[3] != "" {
		s.Mappings = []string{there[3]}
	}
	return s, nil
}

// xanims reads what the GDTs and the stock lists say of an xanim, once each: for
// a map, the lists its zone takes as there; else any of them.
func xanims(w *gdt.Workspace, mapName string) (func(string) ai.XAnim, error) {
	known, stock := map[string]ai.XAnim{}, func() map[string]bool { return w.StockNames("xanim") }
	if mapName != "" {
		lists, err := shippedLists(w.Root, mapName)
		if err != nil {
			return nil, err
		}
		if lists != nil {
			stock = func() map[string]bool {
				out := map[string]bool{}
				for id, entries := range lists {
					if id.Type == "xanim" && slices.ContainsFunc(entries, func(e zone.ListEntry) bool { return e.Active }) {
						out[id.Name] = true
					}
				}
				return out
			}
		}
	}
	stock = sync.OnceValue(stock)
	return func(name string) ai.XAnim {
		key := strings.ToLower(name)
		x, ok := known[key]
		if ok {
			return x
		}
		x.Name = name
		if v, err := w.ValuesOf(name, "xanim"); err == nil && v != nil {
			x.Type, x.Looping, x.LoopSync = v["type"], v["looping"] == "1", v["loopsync"] == "1"
		}
		x.Stock = stock()[key]
		known[key] = x
		return x
	}, nil
}

// shippedLists are the stock lists whose assets the zones of a map or a mod
// take as there, nil when it has no zone.
func shippedLists(root, mapName string) (zone.Assetlists, error) {
	var out zone.Assetlists
	for _, z := range zone.Zones(root, mapName) {
		file, err := zone.ZoneFile(root, mapName, z)
		if err != nil {
			continue // it has none yet
		}
		inherited, err := zone.Inherit(root, file)
		if err != nil {
			return nil, err
		}
		for _, name := range slices.Concat(inherited.Ignore, inherited.IgnoreMissingShipped) {
			list, err := zone.LoadAssetlists(root, []string{name})
			if errors.Is(err, fs.ErrNotExist) {
				continue
			} else if err != nil {
				return nil, err
			}
			if out == nil {
				out = zone.Assetlists{}
			}
			for id, entries := range list {
				out[id] = append(out[id], entries...)
			}
		}
	}
	return out, nil
}
