package cli

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// What a tool's arguments and its command's flags don't share, on purpose. The
// rest has one name on both surfaces, tools_path being --tools-path.
var (
	// positional are the arguments a command takes without a flag.
	positional = map[string][]string{
		"search": {"query"}, "get": {"doc_id"}, "build": {"name"}, "create": {"name"}, "game_log": {"name"}, "game_restart": {"map"}, "game_command": {"line"}, "ai_get": {"ai"}, "ai_check": {"ai"},
		"gdt_find": {"name"}, "gdt_get": {"name"}, "gdt_schema": {"type"}, "gdt_check": {"file"}, "gdt_refs": {"name"},
		"zone_explain": {"name", "asset"}, "zone_contents": {"name", "line"}, "zone_check": {"name"}, "shader_decompile": {"name"},
		"radiant_open": {"map"}, "map_command": {"command"}, "map_navmesh": {"map"},
	}
	// renamed are the flags of another name than their argument's: a repeated
	// one is singular, and an object is spread over several.
	renamed = map[string]map[string][]string{
		"search":   {"limit": {"num"}},
		"build":    {"dvars": {"dvar"}, "modvars": {"modvar"}},
		"gdt_edit": {"assets": {"batch"}, "image": {"image-texture", "image-semantic", "image-material-type", "image-field"}},
	}
	// agentOnly are the arguments a terminal has no use for: it prints the HLSL whole.
	agentOnly = map[string][]string{"shader_decompile": {"offset", "max_chars"}}
	// cliOnly are a command's own flags; those of "" are any command's.
	cliOnly = map[string][]string{
		"": {"db", "json"}, "search": {"bm25", "vector", "scores"}, "get": {"all"}, "build": {"verbose"}, "map_view": {"out"}, "game_view": {"out"},
	}
)

// Whoever reads one surface's documentation must find the same thing on the
// other: an argument has its flag, a flag its argument, of the same kind, and
// both say the same default.
func TestAToolsArgumentsAreItsCommandsFlags(t *testing.T) {
	root := newRootCmd()
	for _, ts := range toolsets(nil, nil) {
		for _, tool := range ts.tools {
			name := tool.Tool.Name
			cmd, _, err := root.Find(strings.SplitN(name, "_", 2))
			if err != nil {
				t.Fatal(err)
			}
			flags := flagsOf(cmd)
			for arg, schema := range tool.Tool.InputSchema.Properties {
				if slices.Contains(positional[name], arg) || slices.Contains(agentOnly[name], arg) {
					continue
				}
				said, _ := schema.(map[string]any)
				for _, fl := range flagNames(name, arg) {
					f := flags[fl]
					delete(flags, fl)
					if f == nil {
						t.Errorf("%s: its argument %s has no flag --%s", name, arg, fl)
						continue
					}
					sameArgument(t, name+" "+arg, said, f)
				}
			}
			for fl := range flags {
				if !slices.Contains(cliOnly[""], fl) && !slices.Contains(cliOnly[name], fl) {
					t.Errorf("%s: --%s has no argument: add it, or list it in cliOnly", name, fl)
				}
			}
		}
	}
}

const stdin = "-"

func flagNames(tool, arg string) []string {
	if names := renamed[tool][arg]; names != nil {
		return names
	}
	return []string{strings.ReplaceAll(arg, "_", "-")}
}

// flagsOf are a command's flags, the hidden ones left out.
func flagsOf(cmd *cobra.Command) map[string]*pflag.Flag {
	flags := map[string]*pflag.Flag{}
	add := func(f *pflag.Flag) {
		if !f.Hidden {
			flags[f.Name] = f
		}
	}
	cmd.LocalFlags().VisitAll(add)
	cmd.InheritedFlags().VisitAll(add)
	return flags
}

// flagTypes are the flags' types that take what a JSON type does.
var flagTypes = map[string][]string{
	"boolean": {"bool"}, "number": {"int", "float64"}, "string": {"string", "stringSlice"},
	"array": {"string", "stringArray"}, "object": {"string", "stringArray"},
}

func sameArgument(t *testing.T, what string, arg map[string]any, f *pflag.Flag) {
	t.Helper()
	typ, _ := arg["type"].(string)
	if !slices.Contains(flagTypes[typ], f.Value.Type()) {
		t.Errorf("%s is a %s, and --%s a %s", what, typ, f.Name, f.Value.Type())
	}
	desc, _ := arg["description"].(string)
	inArg, inFlag := saidDefault(desc), saidDefault(f.Usage)
	if inFlag == "" && !slices.Contains([]string{"", "0", "false", "[]", stdin}, f.DefValue) {
		inFlag = f.DefValue // cobra's help prints it
	}
	if inArg != inFlag {
		t.Errorf("%s: its default is %q for an agent, and %q for --%s", what, inArg, inFlag, f.Name)
	}
}

// saidDefault is the value a description gives as the default: a number, or
// what it quotes. A default told in words ("$TA_TOOLS_PATH", "the game's own")
// isn't one, nor is one of several ("ZM Mod Level" for zm_), and false or 0 goes
// without saying.
func saidDefault(desc string) string {
	m := regexp.MustCompile(`default:? (?:(\d[\d ]*)|"([^"]+)"( for)?)`).FindStringSubmatch(desc)
	if m == nil || m[3] != "" {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(m[1]+m[2]), "0")
}

func TestSaidDefault(t *testing.T) {
	for desc, want := range map[string]string{
		"Longest side in pixels (default 768, at most 1568).": "768", `Comma list (default "compile,link").`: "compile,link",
		"Where to start (default 0).": "", "BO3 mod-tools root (default $TA_TOOLS_PATH).": "", `A folder (default: "ZM" for zm_, "MP" for mp_).`: "", "Only this asset.": "",
	} {
		if got := saidDefault(desc); got != want {
			t.Errorf("%s: %q, want %q", desc, got, want)
		}
	}
}
