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

// Function is a function a tree calls, and the scripts that register it.
type Function struct {
	Name    string   `json:"function"`
	Scripts []string `json:"registered_in,omitempty"` // none: no script of the folders does
	Loaded  *bool    `json:"loaded,omitempty"`        // whether the scripts asked about, or one they load, do; nil when none was
}

// Registered finds the scripts that register each function, and whether the
// scripts given (scripts/zm/zm_a) hold one once loaded, each with those it is
// #using.
func (in Install) Registered(functions, scripts []string) ([]Function, error) {
	by, err := in.registrars(functions)
	if err != nil {
		return nil, err
	}
	var loaded map[string]bool
	if len(scripts) > 0 {
		if loaded, err = in.loaded(scripts); err != nil {
			return nil, err
		}
	}
	out := make([]Function, len(functions))
	for i, n := range functions {
		key := strings.ToLower(n)
		out[i] = Function{Name: n, Scripts: by[key]}
		if loaded != nil {
			is := loaded[key]
			out[i].Loaded = &is
		}
	}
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

// registrars finds the scripts that register each name, by name in lower case.
// A script two folders hold is the first one's.
func (in Install) registrars(names []string) (map[string][]string, error) {
	out, seen := map[string][]string{}, map[string]bool{}
	for _, n := range names {
		out[strings.ToLower(n)] = nil
	}
	if len(names) == 0 {
		return out, nil
	}
	for _, dir := range in.Dirs {
		err := filepath.WalkDir(filepath.Join(dir, "scripts"), func(path string, d fs.DirEntry, _ error) error {
			if d == nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".gsc") {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			rel = filepath.ToSlash(rel)
			if seen[strings.ToLower(rel)] {
				return nil
			}
			seen[strings.ToLower(rel)] = true
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range registered.FindAllSubmatch(comments.ReplaceAll(b, nil), -1) {
				key := strings.ToLower(string(m[1]))
				if by, asked := out[key]; asked && !slices.Contains(by, rel) {
					out[key] = append(by, rel)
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

// Calls is where the tree calls a function first.
func (a *AI) Calls(function string) (path string, line int) {
	for _, t := range a.trees {
		objects(t.object, func(o *object) {
			for _, key := range calls {
				if path == "" && strings.EqualFold(o.text(key), function) {
					path, line = t.path, o.at(key)
				}
			}
		})
	}
	return path, line
}
