package cli

import (
	"fmt"
	"strings"

	"github.com/McReaper/t7_companion/internal/gdt"
)

// gdtAnimation is what an xanim's file says, in gdt_get's answer: APE reads it
// too, and no GDT holds it.
type gdtAnimation struct {
	File      string    `json:"file"`           // relative to the root
	Form      string    `json:"form,omitempty"` // when it isn't what the file's name says
	Frames    int       `json:"frames"`
	First     int       `json:"first_frame"`
	Rate      int       `json:"frame_rate"`
	Notes     []gdtNote `json:"exported_notetracks"`
	MoreNotes string    `json:"more_notetracks,omitempty"`
	Parts     int       `json:"parts"`
	Names     []string  `json:"part_names"`
	MoreParts string    `json:"more_parts,omitempty"`
}

// gdtNoAnimation is in its place when the file can't be read.
type gdtNoAnimation struct {
	File  string `json:"file,omitempty"`
	Error string `json:"error"`
}

type gdtNote struct {
	Frame int    `json:"frame"` // counted as the file does, from first_frame
	Name  string `json:"name"`
}

const (
	animPartsLimit = 25 // a body has over 100
	animNotesLimit = 64 // as many as APE shows
)

// animationOf reads the file of an xanim with those effective fields; all lists
// every part and note.
func animationOf(w *gdt.Workspace, fields []gdt.Field, all bool) any {
	file, a, err := w.AnimFile(fields)
	if err != nil {
		return gdtNoAnimation{file, err.Error()}
	}
	f := gdtAnimation{File: file, Frames: a.Frames, First: a.First, Rate: a.Rate, Notes: []gdtNote{}, Parts: len(a.Parts), Names: a.Parts}
	if a.Text && !strings.HasSuffix(strings.ToLower(file), ".xanim_export") {
		f.Form = "the text of an .xanim_export"
	}
	for _, n := range a.Notes {
		f.Notes = append(f.Notes, gdtNote(n))
	}
	if a.Unsaid > 0 {
		f.MoreNotes = fmt.Sprintf("the file announces %d more, and doesn't hold them", a.Unsaid)
	}
	if n := len(f.Notes) - animNotesLimit; n > 0 && !all {
		f.Notes, f.MoreNotes = f.Notes[:animNotesLimit], fmt.Sprintf("%d more (pass all=true)", n)
	}
	if n := len(f.Names) - animPartsLimit; n > 0 && !all {
		f.Names, f.MoreParts = f.Names[:animPartsLimit], fmt.Sprintf("%d more (pass all=true)", n)
	}
	return f
}
