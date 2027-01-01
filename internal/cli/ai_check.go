package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/McReaper/t7_companion/internal/ai"
)

const maxAIFindings = 40

// aiCheckOut is an ai_check answer.
type aiCheckOut struct {
	AI       string       `json:"ai"`
	LookedIn []string     `json:"looked_in"` // the folders, the first one winning
	Files    []string     `json:"files"`     // those read
	Errors   int          `json:"errors"`
	Warnings int          `json:"warnings"`
	Notes    int          `json:"notes"`
	Findings []ai.Finding `json:"findings"`
	More     string       `json:"more,omitempty"`
	Unseen   []string     `json:"not_checked,omitempty"`
}

// aiCheck says where an AI's files don't hold what the others ask of them. name
// is an aitype's, or the one its files share; mapName the map or mod whose
// copies come first and whose scripts are followed, "" for the stock files alone.
func aiCheck(toolsPath, name, mapName string) (*aiCheckOut, error) {
	s, err := openAI(toolsPath, name, mapName)
	if err != nil {
		return nil, err
	}
	out := &aiCheckOut{AI: name, Files: []string{}, Findings: []ai.Finding{}}
	for _, d := range s.in.Dirs {
		out.LookedIn = append(out.LookedIn, filepath.ToSlash(s.w.Rel(d)))
	}
	for _, f := range s.ai.Files {
		if !f.Missing {
			out.Files = append(out.Files, s.w.Rel(f.Path))
		}
	}
	checked := s.ai.Check()
	functions, err := unregistered(s, mapName)
	if err != nil {
		return nil, err
	}
	for _, f := range append(checked.Findings, functions...) {
		switch f.Level {
		case ai.Error:
			out.Errors++
		case ai.Warning:
			out.Warnings++
		case ai.Note:
			out.Notes++
		}
		if filepath.IsAbs(f.File) {
			f.File = s.w.Rel(f.File)
		}
		out.Findings = append(out.Findings, f)
	}
	if n := len(out.Findings) - maxAIFindings; n > 0 {
		out.Findings, out.More = out.Findings[:maxAIFindings], fmt.Sprintf("%d more", n)
	}
	out.Unseen = unseen(checked, mapName)
	return out, nil
}

// unregistered are the functions the tree calls that no script the map loads
// registers, each where it is called first.
func unregistered(s *aiSource, mapName string) ([]ai.Finding, error) {
	scripts := mapScripts(s.in, mapName)
	if scripts == nil {
		return nil, nil
	}
	functions, err := s.in.Registered(s.ai.Functions, scripts)
	if err != nil {
		return nil, err
	}
	var out []ai.Finding
	for _, f := range functions {
		if *f.Loaded {
			continue
		}
		file, line := s.ai.Calls(f.Name)
		found := fmt.Sprintf("the tree calls %q, which no script registers", f.Name)
		if f.Scripts != nil {
			found = fmt.Sprintf("the tree calls %q, which %s registers, and no script of %s is #using it", f.Name, strings.Join(f.Scripts, ", "), mapName)
		}
		out = append(out, ai.Finding{Level: ai.Note, File: file, Line: line, Found: found})
	}
	return out, nil
}

// unseen says what a check left out.
func unseen(c ai.Checked, mapName string) []string {
	var out []string
	if c.Motion != nil {
		out = append(out, "whether the xanims move tag_origin, which the linker asks of those of "+strings.Join(c.Motion, ", "))
	}
	if mapName == "" {
		out = append(out, "with no map: the functions the tree calls, and which stock lists its zone takes as there (any counts here)")
	}
	return out
}
