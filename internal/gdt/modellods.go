package gdt

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/xmodelbin"
)

// autogenIssue says that a new xmodel with its own mesh takes the donor's
// automatic LODs along, nil when it doesn't. A stock prop has up to 7 of them,
// down to 1% of its faces, made for its own shape.
func autogenIssue(a *Asset, req EditRequest) []Issue {
	if a.Type != "xmodel" || req.Set["filename"] == "" {
		return nil
	}
	var on []string
	for _, k := range lodAutogen[1:] {
		v, _ := a.Get(k)
		if _, said := req.Set[k]; !said && !slices.Contains(req.Unset, k) && Unquote(v) == "1" {
			on = append(on, k)
		}
	}
	if len(on) == 0 {
		return nil
	}
	return []Issue{{"warning", on[0], fmt.Sprintf("the donor's automatic LODs come along (%s): the linker thins your mesh out to them, "+
		"which can close an arch or a frame, in game only — set them to 0, check the model with its LOD0 alone, then add your own LODs", strings.Join(on, ", ")), ""}}
}

// lodNames are the names APE gives the first LOD slots.
var lodNames = []string{"high", "medium", "low", "lowest"}

// lodSlot is the LOD a ShadowLOD or BulletCollisionLOD names ("Low", "LOD5"),
// -1 for None, Auto or Custom.
func lodSlot(v string) int {
	v = strings.ToLower(v)
	if n, ok := strings.CutPrefix(v, "lod"); ok {
		if i, err := strconv.Atoi(n); err == nil && i >= 0 && i < len(lodModels) {
			return i
		}
	}
	return slices.Index(lodNames, v)
}

// namedLODIssues: a BulletCollisionLOD or a ShadowLOD that names a LOD the
// model doesn't have, as when a copied model's automatic LODs are turned off,
// checked when only holds one of the LOD fields. A warning: 17 of the 4,162
// models of an install that name one break it.
func namedLODIssues(val map[string]string, only map[string]bool) []Issue {
	var out []Issue
	for _, k := range []string{"BulletCollisionLOD", "ShadowLOD"} {
		i := lodSlot(val[k])
		if i < 1 || val[lodModels[i]] != "" || val[lodAutogen[i]] == "1" || !only[k] && !only["filename"] && !only[lodModels[i]] && !only[lodAutogen[i]] {
			continue
		}
		out = append(out, Issue{"warning", k, fmt.Sprintf("%s is a LOD this model doesn't have (no %s, %s off), and the linker says so: `Lod '%s' does not exist in model` — "+
			"name one it has, High for its LOD0", val[k], lodModels[i], lodAutogen[i], val[k]), ""})
	}
	return out
}

// bulletLODIssues: a mesh made only to be shot at doesn't go in a LOD slot,
// where the game can draw it: a player's Mesh Quality setting skips a model's
// first LODs whatever the distance. It shows by having under a tenth of the
// faces of the LOD before it.
func (w *Workspace) bulletLODIssues(typ string, fields []Field) []Issue {
	if typ != "xmodel" {
		return nil
	}
	val := map[string]string{}
	for _, f := range fields {
		val[f.Key] = Unquote(f.Value)
	}
	i := lodSlot(val["BulletCollisionLOD"])
	if i < 1 || val[lodAutogen[i]] == "1" {
		return nil
	}
	before, bullet := w.faces(val[lodModels[i-1]]), w.faces(val[lodModels[i]])
	if bullet == 0 || bullet*10 >= before {
		return nil
	}
	return []Issue{{"warning", "BulletCollisionLOD", fmt.Sprintf("%s has %d faces, after %d in %s: the game draws it up close at a lower Mesh Quality — "+
		"if it is there for collision alone, name it in BulletCollisionFile, with BulletCollisionLOD Custom", lodModels[i], bullet, before, lodModels[i-1]), ""}}
}

// faces counts a model file's, 0 when there is none to read.
func (w *Workspace) faces(file string) int {
	if file == "" {
		return 0
	}
	b, err := os.ReadFile(filepath.Join(w.Root, "model_export", filepath.FromSlash(strings.ReplaceAll(file, `\`, "/"))))
	if err != nil {
		return 0
	}
	n, err := xmodelbin.Faces(b)
	if err != nil {
		return 0
	}
	return n
}
