package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/McReaper/t7_companion/internal/build"
)

// buildToolset drives the mod-tools build pipeline (the one tool that runs the
// Windows binaries).
func buildToolset() toolset {
	return toolset{name: "build", tools: []server.ServerTool{{Tool: buildToolDef(), Handler: buildToolHandler()}}}
}

func buildToolDef() mcp.Tool {
	return mcp.NewTool("build",
		mcp.WithDescription("Headlessly compile/light/link a Black Ops 3 map or mod by driving the "+
			"mod-tools pipeline (gdtdb, cod2map64, radiant light, linker). The build runs on its own, minutes "+
			"(link) up to 20-30 min (full compile+light), and this answers at once with its stages: in Claude Code "+
			"the t7kb plugin's watch tells you each link and compile verdict and when the build ends; status "+
			"reads how far it got, and its report once done. One build of a target runs at a time, and one that compiles or bakes is refused while Radiant holds unsaved changes to the map. The report "+
			"is per stage: a failing stage's errors and, for the link, every error and warning the "+
			"linker logged (it exits non-zero on warnings too) and `missing`: what it looked up and found in "+
			"no GDT (it links on without it). A tool that stops on a message box (a failed assertion) is ended, "+
			"and its stage fails with the box's text. Look each message up with search. Requires a "+
			"Windows BO3 mod-tools install (path from $TA_TOOLS_PATH or the tools_path arg). "+
			"For a script-only change, pass stages=\"link\"."),
		mcp.WithString("name", mcp.Required(),
			mcp.Description("Map or mod name, e.g. \"zm_mymap\".")),
		mcp.WithBoolean("status",
			mcp.Description("Read the state of the target's last build instead of starting one: the stages planned, each with its settings (`args`) and what it took last time with them (`last_seconds`), the one running, since when and whether its process is `alive`, done, lost (its process ended before the build did), and the report of the stages ended (default false).")),
		mcp.WithBoolean("cancel",
			mcp.Description("End the target's build that runs, and the tool it is running, instead of starting one; answers the state it ended in (default false).")),
		mcp.WithBoolean("wait",
			mcp.Description("Run the build within this call and answer its report; set a long client timeout (default false).")),
		mcp.WithString("stages",
			mcp.Description("Comma list of stages to run: compile,light,link,run (default \"compile,light,link\"). Use \"link\" alone for a script-only change. run starts the game with logfile 2 and watches its start (8 s): a dialog it opens there, or the game quitting at once (Steam not attached), fails the stage. What the game does next, its load included, the t7kb plugin's watch tells you as it happens, and game_log investigates.")),
		mcp.WithBoolean("mod",
			mcp.Description("Target is a mod (mods/<name>) instead of a usermap; skips compile+light (default false).")),
		mcp.WithString("light",
			mcp.Description("Light bake quality: low|medium|high (default \"medium\").")),
		mcp.WithBoolean("onlyents",
			mcp.Description("Fast entity-only compile (-onlyents); invalid after brush edits (default false).")),
		mcp.WithString("language",
			mcp.Description("Linker language (default: the game's own, read from its install: localization.txt's first line, else Steam's manifest, else \"english\"). The game loads a map's <language>_<map>.ff in its own language and stops on \"Could not find zone\" without it.")),
		mcp.WithBoolean("skip_gdt",
			mcp.Description("Skip the gdtdb /update pass before building (default false).")),
		mcp.WithBoolean("gdt_rebuild",
			mcp.Description("Run gdtdb /rebuild (~1.5 min) instead of /update. /update does pick up GDTs edited outside APE (it reports processed (N GDTs)); use this only if it reports 0 GDTs and the linker then can't find an edited asset (default false).")),
		mcp.WithBoolean("fresh_xpak",
			mcp.Description("link stage: write the .xpak from scratch. The linker only appends to it, so the data every earlier link replaced stays in it and uploads with the zone/ folder the Launcher publishes; zone_contents says how much. Use it for the link you publish (default false).")),
		mcp.WithObject("dvars",
			mcp.Description("run stage: the engine's dvars to start the game with, as {\"developer\": \"2\"}; logfile is 2 unless set here. Overrides launcher_dvars. A dvar your own script reads goes in modvars.")),
		mcp.WithObject("modvars",
			mcp.Description("run stage: dvars your map's own script reads with GetDvarString, as {\"my_test\": \"1\"}: switches a script without a link.")),
		mcp.WithBoolean("launcher_dvars",
			mcp.Description("run stage: start the game with the dvars saved in the mod tools Launcher's Dvars dialog, as the Launcher does (default false).")),
		mcp.WithString("tools_path",
			mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH).")),
		mcp.WithString("game_path",
			mcp.Description("BO3 game root (default $TA_GAME_PATH, then tools_path).")),
	)
}

func buildToolHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name, err := req.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		o := &build.Options{
			ToolsPath:  req.GetString("tools_path", ""),
			GamePath:   req.GetString("game_path", ""),
			Mod:        req.GetBool("mod", false),
			Stages:     req.GetString("stages", build.DefaultStages),
			OnlyEnts:   req.GetBool("onlyents", false),
			Light:      req.GetString("light", build.DefaultLight),
			Language:   req.GetString("language", ""),
			SkipGDT:    req.GetBool("skip_gdt", false),
			GDTRebuild: req.GetBool("gdt_rebuild", false),
			FreshXpak:  req.GetBool("fresh_xpak", false),

			LauncherDvars: req.GetBool("launcher_dvars", false),
		}
		if o.Dvars, err = dvarPairs("dvars", req.GetArguments()["dvars"]); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if o.Modvars, err = dvarPairs("modvars", req.GetArguments()["modvars"]); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		ask := buildAsk{wait: req.GetBool("wait", false), status: req.GetBool("status", false), cancel: req.GetBool("cancel", false)}
		v, err := buildOp(o, name, ask, io.Discard)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		out, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("marshal build report", err), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}

// dvarPairs turns the MCP dvars or modvars object into sorted "name=value"
// pairs; numbers and booleans are accepted as values (true -> 1, false -> 0).
func dvarPairs(arg string, v any) ([]string, error) {
	if v == nil {
		return nil, nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an object of name: value", arg)
	}
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	var out []string
	for _, k := range names {
		var s string
		switch x := m[k].(type) {
		case string:
			s = x
		case bool:
			s = map[bool]string{true: "1", false: "0"}[x]
		case float64:
			s = strconv.FormatFloat(x, 'f', -1, 64)
		default:
			return nil, fmt.Errorf("%s: the value of %q must be a string, number or boolean", arg, k)
		}
		out = append(out, k+"="+s)
	}
	return out, nil
}
