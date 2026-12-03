package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Every MCP tool must be reachable from the CLI too (identical behaviour is the
// rule: both go through the same <feature>_ops.go function), with a unique name
// and a description the agent can route on.
func TestToolsetsHaveUniqueDescribedToolsWithCLICommands(t *testing.T) {
	root := newRootCmd()
	seen := map[string]string{}
	for _, ts := range toolsets(nil, nil) {
		if len(ts.tools) == 0 {
			t.Errorf("toolset %q has no tools", ts.name)
		}
		for _, tool := range ts.tools {
			name := tool.Tool.Name
			if prev, dup := seen[name]; dup {
				t.Errorf("tool %q is registered by both %q and %q", name, prev, ts.name)
			}
			seen[name] = ts.name
			if strings.TrimSpace(tool.Tool.Description) == "" {
				t.Errorf("tool %q has no description", name)
			}
			if tool.Handler == nil {
				t.Errorf("tool %q has no handler", name)
			}
			// gdt_edit -> `t7kb gdt edit`; search -> `t7kb search`
			args := strings.SplitN(name, "_", 2)
			cmd, rest, err := root.Find(args)
			if err != nil || cmd == root || len(rest) != 0 {
				t.Errorf("tool %q has no matching CLI command `t7kb %s`", name, strings.Join(args, " "))
			}
		}
	}
}

// Skills name MCP tools as t7kb:<tool>, and check_skills.py accepts only the
// names in its TOOL_NAMES: it must list every registered tool, or a skill that
// names a new tool fails validation, and nothing else but the setup-or-update
// skill, or a skill can name a tool that's gone.
func TestSkillValidatorKnowsEveryTool(t *testing.T) {
	src, err := os.ReadFile("../../plugin/skills/contribute/scripts/check_skills.py")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^TOOL_NAMES = \{([^}]*)\}`).FindSubmatch(src)
	if m == nil {
		t.Fatal("TOOL_NAMES not found in check_skills.py")
	}
	known := map[string]bool{}
	for _, q := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(m[1], -1) {
		known[string(q[1])] = true
	}
	registered := map[string]bool{"setup-or-update": true}
	for _, ts := range toolsets(nil, nil) {
		for _, tool := range ts.tools {
			registered[tool.Tool.Name] = true
			if !known[tool.Tool.Name] {
				t.Errorf("check_skills.py's TOOL_NAMES lacks %q", tool.Tool.Name)
			}
		}
	}
	for name := range known {
		if !registered[name] {
			t.Errorf("check_skills.py's TOOL_NAMES lists %q, which is no MCP tool: remove it", name)
		}
	}
}

// The plugin's band above the prompt lists every t7kb call of a turn, one line
// each, and sums them up in the transcript. TOOL_LINES in
// plugin/hooks/activity.ts says how it sums up each MCP tool: a tool added to
// the server must be added there too, or its calls read as a bare name.
func TestPluginBandListsEveryMCPTool(t *testing.T) {
	const file = "plugin/hooks/activity.ts"
	src, err := os.ReadFile("../../" + file)
	if err != nil {
		t.Fatal(err)
	}
	listed := toolLines(t, string(src))

	served := map[string]bool{}
	for _, ts := range toolsets(nil, nil) {
		for _, tool := range ts.tools {
			served[tool.Tool.Name] = true
		}
	}

	for _, name := range sortedKeys(served) {
		if _, ok := listed[name]; !ok {
			t.Errorf("MCP tool %q is new to the plugin: add it to TOOL_LINES in %s, as 'summary' with a `case '%s':` "+
				"of its own in doneLine (what a call found, one line), or as 'generic' (its name and what it was about)",
				name, file, name)
		}
	}
	for _, name := range sortedKeys(listed) {
		if !served[name] {
			t.Errorf("TOOL_LINES in %s lists %q, which no toolset registers: remove it (and its case in doneLine)", file, name)
		}
	}
	for _, name := range sortedKeys(listed) {
		if listed[name] == "summary" && !strings.Contains(string(src), "case '"+name+"':") {
			t.Errorf("TOOL_LINES in %s says %q has a summary, but doneLine has no `case '%s':`: add one, or mark it 'generic'",
				file, name, name)
		}
	}
}

// toolLines reads TOOL_LINES' entries, `name: 'summary' | 'generic'`.
func toolLines(t *testing.T, src string) map[string]string {
	t.Helper()
	block := regexp.MustCompile(`(?s)export const TOOL_LINES = \{(.*?)\} as const`).FindStringSubmatch(src)
	if block == nil {
		t.Fatal("plugin/hooks/activity.ts has no `export const TOOL_LINES = { … } as const`")
	}
	lines := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*([a-z_]+): '(summary|generic)',?\s*$`).FindAllStringSubmatch(block[1], -1) {
		lines[m[1]] = m[2]
	}
	if len(lines) == 0 {
		t.Fatal("TOOL_LINES in plugin/hooks/activity.ts lists no tool as `name: 'summary'` or `name: 'generic'`")
	}
	return lines
}
