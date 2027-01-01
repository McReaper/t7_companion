package cli

import (
	"context"
	"encoding/base64"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// gameToolset reads what the game said while it ran, and looks at the open one,
// reloads its map and types in its console.
func gameToolset() toolset {
	return toolset{name: "game", tools: []server.ServerTool{gameLogTool(), gameViewTool(), gameRestartTool(), gameCommandTool()}}
}

func gameLogTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("game_log",
		mcp.WithDescription("Investigate what the game printed while it ran, from its console_mp.log: use it when the user "+
			"reports something going wrong in game, or after a build's run. Finds the current log (the newest of the game root's "+
			"and each mod's; t7kb:build's run makes the game write one), sorts its last launch into script errors (message "+
			"and call stack), the map's own problems (assets its zone lists that the game didn't find, Error lines of other "+
			"kinds) and a count of the stock lookups every load fails, each with its line number; and gives the raw lines "+
			"asked for (grep, tail), and the dialogs the running game shows. `stale` instead of all that: the game running "+
			"started after the log's last write, so it is an earlier launch's. The answer names the file and the other logs "+
			"beside it (crashes.log, older ones): read around a line yourself when the sorting misses something. In Claude "+
			"Code the t7kb plugin's watch (t7kb watch) tells you each problem as it happens, and each map load once done, clean or not: after a run, wait "+
			"for that line; elsewhere, after reads only what is new."),
		mcp.WithString("name", mcp.Description("The map or mod the run was of: picks its log and the zone to sort against. Omit for the newest log.")),
		mcp.WithString("path", mcp.Description("A log file to read instead of finding the current one.")),
		mcp.WithString("grep", mcp.Description("A regular expression (RE2, case-insensitive): the last launch's lines that match, with context.")),
		mcp.WithNumber("context", mcp.Description("Lines before and after each grep match (default 2, at most 10).")),
		mcp.WithNumber("max", mcp.Description("Grep matches given at most (default 50, at most 200); the rest are counted.")),
		mcp.WithNumber("tail", mcp.Description("The last launch's last lines (at most 500).")),
		mcp.WithNumber("after", mcp.Description("Read only the lines after this line of the file: what is new since an earlier answer's lines.")),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)."))),
		Handler: jsonHandler(func(_ context.Context, r mcp.CallToolRequest) (any, error) {
			return gameLog(gameLogArgs{ToolsPath: r.GetString("tools_path", ""), Name: r.GetString("name", ""), Path: r.GetString("path", ""),
				Grep: r.GetString("grep", ""), Context: r.GetInt("context", 0), Max: r.GetInt("max", 0), Tail: r.GetInt("tail", 0),
				After: r.GetInt("after", 0)})
		})}
}

const inFrontHelp = "Do it even while the game's window is the one in front. Refused otherwise, as the user may be playing: ask them first (default false)."

func gameViewTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("game_view",
		mcp.WithDescription("See the open game: pictures of its window alone, behind other windows too, on one sheet, each with its number and "+
			"its time. One picture at once, or `count` of them `every` so many seconds, from now or from the moment a line of console_mp.log "+
			"holds `after` (a script's own IPrintLn, for a moment of an animation). It changes nothing in the game and takes no focus. What the "+
			"camera sees is the map's: to film one thing from a chosen place, the map's script sets a camera first (the t7kb:debugging skill "+
			"has one). Pictures taken halfway through a frame are replaced or left out, and the answer says which. Right after a load the "+
			"screen is black for some seconds. An error says when no game is open, or when it is stopped on a dialog, with the dialog's text."),
		mcp.WithNumber("count", mcp.Description("How many pictures (default 1, at most 30). They share the sheet: fewer are larger.")),
		mcp.WithNumber("every", mcp.Description("Seconds between two pictures (default 1); 0 for as fast as they come, about 0.02.")),
		mcp.WithString("after", mcp.Description("Start when a new line of console_mp.log holds this text, whatever its case; an error after 2 minutes without one.")),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)."))),
		Handler: func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			out, jpg, err := gameView(ctx, gameViewArgs{ToolsPath: r.GetString("tools_path", ""), Count: r.GetInt("count", 1),
				Every: r.GetFloat("every", gameEvery), After: r.GetString("after", "")})
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			res := jsonResult(out)
			res.Content = append(res.Content, mcp.NewImageContent(base64.StdEncoding.EncodeToString(jpg), "image/jpeg"))
			return res, nil
		}}
}

func gameRestartTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("game_restart",
		mcp.WithDescription("Restart the map in the open game, without closing it, to play its last link: the step after t7kb:build when a game "+
			"is open. Answers once the map has loaded, with the script errors and the map's problems of that load, or with what stopped it. "+
			"A usermap's new link is taken whole: a light bake, scripts, models, materials and their images, effects, sounds and new aliases. "+
			"A mod's is not: the game reads a mod once, as it starts, so after linking one close the game and start it again (`mod_not_taken` "+
			"says when that is the case). Refused when no game is open, when it is in its menu (a load typed there stops it on a fatal error), "+
			"and when it is stopped on a dialog, whose text it gives."),
		mcp.WithString("map", mcp.Description("The map to load (default the one the game is on). The open game reaches the map or mod it was started for, and the stock maps.")),
		mcp.WithBoolean("in_front", mcp.Description(inFrontHelp)),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)."))),
		Handler: jsonHandler(func(ctx context.Context, r mcp.CallToolRequest) (any, error) {
			return gameRestart(ctx, gameRestartArgs{ToolsPath: r.GetString("tools_path", ""), Map: r.GetString("map", ""), InFront: r.GetBool("in_front", false)})
		})}
}

func gameCommandTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("game_command",
		mcp.WithDescription("Type one line in the open game's console and read what console_mp.log says after it: a dvar's value (`timescale`), a "+
			"dvar set (`timescale 0.2` for slow motion), a command (`viewpos`), or a dvar of the map's own that its script watches (`modvar`). "+
			"Typed to the game's window alone, which stays where it is. To load the last link use game_restart. Refused when no game is open or "+
			"a map is loading, and when the game is stopped on a dialog, whose text it gives."),
		mcp.WithString("line", mcp.Required(), mcp.Description("The line, with or without its leading slash.")),
		mcp.WithBoolean("in_front", mcp.Description(inFrontHelp)),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)."))),
		Handler: jsonHandler(func(ctx context.Context, r mcp.CallToolRequest) (any, error) {
			return gameCommand(ctx, gameCommandArgs{ToolsPath: r.GetString("tools_path", ""), Line: r.GetString("line", ""), InFront: r.GetBool("in_front", false)})
		})}
}
