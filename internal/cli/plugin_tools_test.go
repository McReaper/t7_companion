package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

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
