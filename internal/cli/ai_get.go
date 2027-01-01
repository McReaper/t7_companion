package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/McReaper/t7_companion/internal/ai"
	"github.com/McReaper/t7_companion/internal/gdt"
	"github.com/McReaper/t7_companion/internal/install"
)

const maxAIRows = 100

// aiGetOut is an ai_get answer.
type aiGetOut struct {
	AI        string              `json:"ai"`
	Files     []ai.File           `json:"files"`
	States    []ai.State          `json:"states"`
	Functions []ai.Function       `json:"functions,omitempty"` // those the tree calls
	Tables    []ai.Table          `json:"tables,omitempty"`    // the states' asked for
	Aliases   []ai.Alias          `json:"aliases,omitempty"`
	Values    map[string][]string `json:"column_values,omitempty"` // what ast_definitions.json lists
	More      string              `json:"more,omitempty"`
}

// aiGet reads an AI's files together. name is an aitype's, or the one its files
// share; mapName the map or mod whose copies come first and whose scripts are
// followed, "" for the stock files alone; state the substates to follow to their
// anims, "" for the list of them all.
func aiGet(toolsPath, name, mapName, state string) (*aiGetOut, error) {
	w, err := workspace(toolsPath)
	if err != nil {
		return nil, err
	}
	raw := filepath.Join(w.Root, "share", "raw")
	in := ai.Install{Dirs: []string{raw}, XAnim: xanims(w)}
	if mapName != "" {
		own, err := ownFolder(w.Root, mapName)
		if err != nil {
			return nil, err
		}
		in.Dirs = []string{own, raw}
	}
	set, err := aiFiles(w, in, name)
	if err != nil {
		return nil, err
	}
	a, err := ai.Read(in, set)
	if err != nil {
		return nil, err
	}
	out := &aiGetOut{AI: name, Files: a.Files, States: a.States}
	for i, f := range out.Files {
		if !f.Missing {
			out.Files[i].Path = w.Rel(f.Path)
		}
	}
	if state == "" {
		out.Functions, err = in.Registered(a.Functions, mapScripts(in, mapName))
		return out, err
	}
	if out.States = a.Like(state); len(out.States) == 0 {
		return nil, fmt.Errorf("no state of %s is named %q: leave state out to list them", name, state)
	}
	out.Tables, out.Aliases, out.Values = a.Follow(out.States)
	out.More = cutRows(out)
	return out, nil
}

// cutRows keeps the first rows and aliases of an answer too long to read, and
// says how many it leaves out.
func cutRows(out *aiGetOut) string {
	left, cut := maxAIRows, 0
	for i, t := range out.Tables {
		n := min(left, len(t.Rows))
		cut += len(t.Rows) - n
		out.Tables[i].Rows, left = t.Rows[:n], left-n
	}
	n := min(maxAIRows, len(out.Aliases))
	cut += len(out.Aliases) - n
	out.Aliases = out.Aliases[:n]
	if cut == 0 {
		return ""
	}
	return fmt.Sprintf("%d more rows and aliases: name fewer states", cut)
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
		return ai.Set{}, fmt.Errorf("the aitype %q names no AI file", name)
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
		return ai.Set{}, fmt.Errorf("no aitype and no .ai_bt, .ai_asm, .ai_ast or .ai_am is named %q (a map's own files need the map)", base)
	}
	s := ai.Set{Tree: there[0], Machine: there[1], Selector: there[2]}
	if there[3] != "" {
		s.Mappings = []string{there[3]}
	}
	return s, nil
}

// xanims reads what the GDTs and the stock lists say of an xanim, once each.
func xanims(w *gdt.Workspace) func(string) ai.XAnim {
	known, stock := map[string]ai.XAnim{}, map[string]bool(nil)
	return func(name string) ai.XAnim {
		key := strings.ToLower(name)
		x, ok := known[key]
		if ok {
			return x
		}
		x.Name = name
		if v, err := w.ValuesOf(name, "xanim"); err == nil && v != nil {
			x.Type, x.Looping = v["type"], v["looping"] == "1"
		}
		if stock == nil {
			stock = w.StockNames("xanim")
		}
		x.Stock = stock[key]
		known[key] = x
		return x
	}
}
