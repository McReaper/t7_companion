package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/McReaper/t7_companion/internal/ai"
	"github.com/McReaper/t7_companion/internal/gdt"
)

const maxAIProblems = 40

// aiCheckOut is an ai_check answer.
type aiCheckOut struct {
	AI       string      `json:"ai"`
	Files    []string    `json:"files"` // those read, relative to the mod-tools root
	Errors   int         `json:"errors"`
	Warnings int         `json:"warnings"`
	Problems []aiProblem `json:"problems"`
	More     string      `json:"more,omitempty"`
	Notes    []string    `json:"notes,omitempty"` // what the answer leaves out
}

type aiProblem struct {
	Level   string `json:"level"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Problem string `json:"problem"`
}

// aiCheck finds where an AI's files don't fit together. name is an aitype's, or
// the one its files share; mapName the map or mod whose copies come first and
// whose scripts are followed, "" for the stock files alone.
func aiCheck(toolsPath, name, mapName string) (*aiCheckOut, error) {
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
	r, err := ai.Check(in, set)
	if err != nil {
		return nil, err
	}
	var notes []string
	if mapName == "" && slices.ContainsFunc(r.Problems, func(p ai.Problem) bool { return p.File == "" }) {
		notes = append(notes, "a file that isn't there can be a map's own: give the map")
	}
	if set.Tree != "" {
		calls, note, err := aiFunctions(in, set.Tree, mapName)
		if err != nil {
			return nil, err
		}
		r.Problems = append(r.Problems, calls...)
		if note != "" {
			notes = append(notes, note)
		}
	}
	return aiCheckAnswer(w, r, name, notes), nil
}

// ownFolder is a map's folder, or a mod's.
func ownFolder(root, name string) (string, error) {
	if filepath.Base(name) != name {
		return "", fmt.Errorf("map %q: give its name alone", name)
	}
	for _, kind := range []string{"usermaps", "mods"} {
		if dir := filepath.Join(root, kind, name); dirExists(dir) {
			return dir, nil
		}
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
		if v, err := w.ValuesOf(name, "xanim"); err == nil && v != nil {
			x = ai.XAnim{Type: v["type"], Looping: v["looping"] == "1"}
		}
		if stock == nil {
			stock = w.StockNames("xanim")
		}
		x.Stock = stock[key]
		known[key] = x
		return x
	}
}

// aiFunctions are the problems of a tree's script functions, or the note that
// says why they weren't looked at.
func aiFunctions(in ai.Install, tree, mapName string) ([]ai.Problem, string, error) {
	if mapName == "" {
		return nil, "give the map to check that its scripts register the functions the tree calls", nil
	}
	mode, _, _ := strings.Cut(mapName, "_")
	script := "scripts/" + mode + "/" + mapName
	if path, err := in.Find("", script+".gsc"); err != nil || path == "" {
		return nil, script + ".gsc isn't there: which functions the tree calls and no script registers wasn't looked at", err
	}
	scripts := []string{script}
	raw := in.Dirs[len(in.Dirs)-1]
	gametypes, _ := filepath.Glob(filepath.Join(raw, "scripts", mode, "gametypes", "*.gsc"))
	for _, g := range gametypes { // the game loads them, whatever the map
		scripts = append(scripts, "scripts/"+mode+"/gametypes/"+strings.TrimSuffix(filepath.Base(g), ".gsc"))
	}
	calls, err := in.Unregistered(tree, scripts)
	if err != nil {
		return nil, "", err
	}
	path, err := in.Find("behavior", tree)
	var out []ai.Problem
	for len(calls) > 0 {
		by := calls[0].By
		n := slices.IndexFunc(calls, func(u ai.Unregistered) bool { return u.By != by })
		if n < 0 {
			n = len(calls)
		}
		var names []string
		for _, u := range calls[:n] {
			names = append(names, u.Name)
		}
		calls = calls[n:]
		p := ai.Problem{File: path, Text: "no script registers what the tree calls, and an AI can stand still for it: " + ai.Few(names)}
		if by != "" {
			p.Text = fmt.Sprintf("%s registers what the tree calls, and no script of %s is #using it, for which an AI can stand still: %s", by, mapName, ai.Few(names))
		}
		out = append(out, p)
	}
	return out, "", err
}

// aiCheckAnswer is the answer of a report on the AI named.
func aiCheckAnswer(w *gdt.Workspace, r *ai.Report, name string, notes []string) *aiCheckOut {
	out := &aiCheckOut{AI: name, Files: []string{}, Problems: []aiProblem{}, Notes: notes}
	for _, f := range r.Files {
		out.Files = append(out.Files, w.Rel(f))
	}
	for _, p := range r.Problems {
		a := aiProblem{Level: "warning", Line: p.Line, Problem: p.Text}
		if p.Error {
			a.Level = "error"
			out.Errors++
		} else {
			out.Warnings++
		}
		if p.File != "" {
			a.File = w.Rel(p.File)
		}
		if len(out.Problems) < maxAIProblems {
			out.Problems = append(out.Problems, a)
		}
	}
	if n := len(r.Problems) - len(out.Problems); n > 0 {
		out.More = fmt.Sprintf("%d more", n)
	}
	return out
}
