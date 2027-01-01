package cli

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
)

// aiToolset reads the files an AI runs on: its behavior tree and anim tables.
func aiToolset() toolset {
	return toolset{name: "ai", tools: []server.ServerTool{aiGetTool()}}
}

func aiGetTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("ai_get",
		mcp.WithDescription("Read the files a zombie or another AI runs on as one: behavior tree (.ai_bt), anim state machine (.ai_asm), "+
			"selector table (.ai_ast), mapping tables (.ai_am). It gives what they say and judges none of it: the linker and the game do. "+
			"files: each one read, or missing, and its lines that end in LF alone (lf_lines). states: every substate, whether the "+
			"tree names it and the machine has it, its flags, its selector tables with their row count (none: no .ai_ast read has it). functions: what "+
			"the tree calls, the scripts that register each (none: no script on disk does), and with map whether the map's scripts load one. "+
			"With state, those states followed to their anims instead: tables (each row's cells), aliases (the file and line of each, and its "+
			"xanims with their GDT's type and looping; no file: no mapping table has it; neither type nor stock: no GDT and no stock list has "+
			"the xanim), column_values (what ast_definitions.json lists for a column). For reading how an AI animates, before editing one of "+
			"these files and after."),
		mcp.WithString("ai", mcp.Required(), mcp.Description("An aitype's name, which a GDT defines and which names each file, or the name the files share (zm_zombie; "+
			"with an extension, never an aitype): tables under another name are then left out.")),
		mcp.WithString("map", mcp.Description("The map or mod it is for: its own copies of the files come before share/raw's, and its scripts are followed.")),
		mcp.WithString("state", mcp.Description("The states to follow to their anims, as substate@state, * matching any run of characters (melee*).")),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH)."))),
		Handler: jsonHandler(func(_ context.Context, r mcp.CallToolRequest) (any, error) {
			return aiGet(r.GetString("tools_path", ""), r.GetString("ai", ""), r.GetString("map", ""), r.GetString("state", ""))
		})}
}

func newAICmd() *cobra.Command {
	root := &cobra.Command{Use: "ai", Short: "Read a zombie's behavior tree and anim tables"}
	var toolsPath, mapName, state string
	get := &cobra.Command{Use: "get <aitype | file name>",
		Short: "Read an AI's four files as one: its states, their anims, the functions its tree calls",
		Long:  aiGetTool().Tool.Description,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			return printIndented(c.OutOrStdout())(aiGet(toolsPath, a[0], mapName, state))
		}}
	get.Flags().StringVar(&mapName, "map", "", "the map or mod it is for: its own files first, and its scripts followed")
	get.Flags().StringVar(&state, "state", "", "the states to follow to their anims, * matching any run of characters")
	get.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	root.AddCommand(get)
	return root
}
