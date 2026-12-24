package gdt

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// lostImages are the images of f that nothing in it reads: the ones only
// texture slots their material's type ignores name. APE leaves such slots
// behind when a material's type changes, but they name an image other
// materials use, or one of another GDT; an image that comes with the material
// and that no slot reads was meant for it, as an extractor's GDT writes one.
// Treyarch's own GDTs keep some 2,000 of those too, which nobody can fix: none
// is lost in a stock GDT.
func (w *Workspace) lostImages(f *File) map[string]bool {
	if w.IsStock(f.Path) {
		return nil
	}
	lost := map[string]bool{}
	for _, a := range f.Assets {
		if a.Type == "image" {
			lost[a.Name] = false
		}
	}
	if len(lost) == 0 {
		return nil
	}
	read := map[string]bool{}
	for _, a := range f.Assets {
		typ, fields, err := w.Resolved(f, a)
		if err != nil {
			continue
		}
		slots := w.slotsRead(typ, fields)
		read[a.Parent] = true
		for _, fl := range fields {
			img := Unquote(fl.Value)
			if _, ours := lost[img]; !ours {
				continue
			}
			if slots != nil && isImageField(fl.Key) && !slots[fl.Key] {
				lost[img] = true
				continue
			}
			read[img] = true
		}
	}
	for img := range lost {
		if read[img] {
			delete(lost, img)
		}
	}
	return lost
}

// slotsRead are the texture fields a material's type reads, nil for another
// asset or a type no techsetdef gives.
func (w *Workspace) slotsRead(typ string, fields []Field) map[string]bool {
	if typ != "material" {
		return nil
	}
	i := slices.IndexFunc(fields, func(f Field) bool { return f.Key == "materialType" })
	if i < 0 {
		return nil
	}
	ts, err := w.Techsets.Resolve(Unquote(fields[i].Value))
	if err != nil {
		return nil
	}
	return ts.ExposedFields()
}

// lostIssue is the warning for a slot that names a lost image: the image, and
// the types that would read it.
func (w *Workspace) lostIssue(fields []Field, slot string) Issue {
	val := map[string]string{}
	for _, f := range fields {
		val[f.Key] = Unquote(f.Value)
	}
	mt := val["materialType"]
	msg := fmt.Sprintf("materialType %q doesn't read %s: the material loses image %q, which nothing else in this GDT uses", mt, slot, val[slot])
	if types := w.typesReading(mt, slot, val); len(types) > 0 {
		msg += " — " + strings.Join(types, " or ") + " would read it"
	}
	return Issue{"warning", slot, msg, codeStaleSlot}
}

// typesReading are the material types nearest mt that read the slot and every
// one the material fills and mt reads: two at most, of mt's category or one it
// grows into ("Geometry", "Geometry Plus"), whose name holds mt's words, the
// ones with the fewest more words first.
func (w *Workspace) typesReading(mt, slot string, val map[string]string) []string {
	now, err := w.Techsets.Resolve(mt)
	if err != nil {
		return nil
	}
	need := []string{slot}
	for f := range now.ExposedFields() {
		if val[f] != "" {
			need = append(need, f)
		}
	}
	type candidate struct {
		name         string
		words, slots int
	}
	var found []candidate
	words := strings.Split(mt, "_")
	for _, name := range w.Techsets.Names() {
		have := strings.Split(name, "_")
		if slices.ContainsFunc(words, func(s string) bool { return !slices.Contains(have, s) }) {
			continue
		}
		ts, err := w.Techsets.Resolve(name)
		if err != nil || !strings.HasPrefix(ts.Category, now.Category) {
			continue
		}
		exposed := ts.ExposedFields()
		if !slices.ContainsFunc(need, func(s string) bool { return !exposed[s] }) {
			found = append(found, candidate{name, len(have), len(exposed)})
		}
	}
	slices.SortFunc(found, func(a, b candidate) int {
		return cmp.Or(a.words-b.words, a.slots-b.slots, strings.Compare(a.name, b.name))
	})
	var out []string
	for _, c := range found[:min(2, len(found))] {
		out = append(out, c.name)
	}
	return out
}
