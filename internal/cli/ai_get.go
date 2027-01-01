package cli

import (
	"fmt"

	"github.com/McReaper/t7_companion/internal/ai"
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
	s, err := openAI(toolsPath, name, mapName)
	if err != nil {
		return nil, err
	}
	a := s.ai
	out := &aiGetOut{AI: name, Files: a.Files, States: a.States}
	for i, f := range out.Files {
		if !f.Missing {
			out.Files[i].Path = s.w.Rel(f.Path)
		}
	}
	if state == "" {
		out.Functions, err = s.in.Registered(a.Functions, mapScripts(s.in, mapName))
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
