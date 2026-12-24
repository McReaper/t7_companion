package cli

import (
	"slices"
	"strings"
	"testing"
)

// An agent weighs an answer by what the surface it reads says of the tool: an
// experimental one must say so, and why, in its description and in its
// command's help, and in the list of commands.
func TestExperimentalToolsSaySoOnBothSurfaces(t *testing.T) {
	limits := map[string]string{
		"map_check": mapCheckLimits, "map_bounds": mapBoundsLimits, "map_navmesh": mapNavmeshLimits, "ai_check": aiCheckLimits,
	}
	root := newRootCmd()
	var said []string
	for _, ts := range toolsets(nil, nil) {
		for _, tool := range ts.tools {
			name, desc := tool.Tool.Name, tool.Tool.Description
			cmd, _, err := root.Find(strings.SplitN(name, "_", 2))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(desc, "Experimental:") && !strings.Contains(cmd.Short, "(experimental)") {
				continue
			}
			said = append(said, name)
			if limits[name] == "" || !strings.Contains(desc, limits[name]) {
				t.Errorf("%s: its description doesn't say its limits", name)
			}
			if !strings.HasSuffix(cmd.Short, "(experimental)") || !strings.Contains(cmd.Long, limits[name]) {
				t.Errorf("%s: `%s` doesn't say it is experimental, or its limits", name, cmd.CommandPath())
			}
		}
	}
	slices.Sort(said)
	if want := []string{"ai_check", "map_bounds", "map_check", "map_navmesh"}; !slices.Equal(said, want) {
		t.Errorf("the experimental tools are %v, want %v", said, want)
	}
}
