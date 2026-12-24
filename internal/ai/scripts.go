package ai

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	comments   = regexp.MustCompile(`(?s)//[^\n]*|/\*.*?\*/|/#.*?#/`)
	usings     = regexp.MustCompile(`(?mi)^\s*#using\s+([\w\\/]+)\s*;`)
	registered = regexp.MustCompile(`"([^"]+)"\s*,\s*&`)
)

// the keys of a tree's nodes that name a script function
var calls = []string{"scriptFunction", "StartFunction", "UpdateFunction", "TerminateFunction"}

// Unregistered is a function a tree calls that no script loaded registers.
type Unregistered struct {
	Name string
	By   string // a script of the install that registers it, "" for none
}

// Unregistered finds the functions of a behavior tree that nothing registers
// when the scripts given (scripts/zm/zm_a) load, each with those it is #using.
func (in Install) Unregistered(tree string, scripts []string) ([]Unregistered, error) {
	path, err := in.Find(behavior, tree)
	if path == "" {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f := &file{path, b}
	o, _, err := f.object()
	if err != nil {
		return nil, nil // Check says it
	}
	loaded, err := in.loaded(scripts)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	objects(o, func(o map[string]any) {
		for _, key := range calls {
			if n := text(o, key); n != "" && !loaded[strings.ToLower(n)] {
				names[strings.ToLower(n)] = n
			}
		}
	})
	if len(names) == 0 {
		return nil, nil
	}
	by, err := in.registrars(names)
	if err != nil {
		return nil, err
	}
	var out []Unregistered
	for key, n := range names {
		out = append(out, Unregistered{n, by[key]})
	}
	slices.SortFunc(out, func(a, b Unregistered) int { return strings.Compare(a.By+"\x00"+a.Name, b.By+"\x00"+b.Name) })
	return out, nil
}

// loaded are the names the scripts given register, and those they load.
func (in Install) loaded(scripts []string) (map[string]bool, error) {
	names, seen := map[string]bool{}, map[string]bool{}
	for todo := slices.Clone(scripts); len(todo) > 0; {
		s := strings.ToLower(strings.ReplaceAll(todo[len(todo)-1], `\`, "/"))
		todo = todo[:len(todo)-1]
		if seen[s] {
			continue
		}
		seen[s] = true
		path, err := in.Find("", s+".gsc")
		if err != nil {
			return nil, err
		}
		if path == "" {
			continue // the linker says it
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		code := comments.ReplaceAll(b, nil)
		for _, m := range usings.FindAllSubmatch(code, -1) {
			todo = append(todo, string(m[1]))
		}
		for _, m := range registered.FindAllSubmatch(code, -1) {
			names[strings.ToLower(string(m[1]))] = true
		}
	}
	return names, nil
}

// registrars finds which script of the install registers each name.
func (in Install) registrars(names map[string]string) (map[string]string, error) {
	out := map[string]string{}
	for _, dir := range in.Dirs {
		err := filepath.WalkDir(filepath.Join(dir, "scripts"), func(path string, d fs.DirEntry, _ error) error {
			if d == nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".gsc") {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range registered.FindAllSubmatch(comments.ReplaceAll(b, nil), -1) {
				key := strings.ToLower(string(m[1]))
				if names[key] != "" && out[key] == "" {
					rel, _ := filepath.Rel(dir, path)
					out[key] = filepath.ToSlash(rel)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
