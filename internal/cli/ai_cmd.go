package cli

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
)

// aiToolset reads the files an AI runs on: its behavior tree and anim tables.
func aiToolset() toolset {
	return toolset{name: "ai", tools: []server.ServerTool{aiGetTool(), aiCheckTool()}}
}

func aiGetTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("ai_get",
		mcp.WithDescription("Read the files a zombie or another AI runs on as one: behavior tree (.ai_bt), anim state machine (.ai_asm), "+
			"selector table (.ai_ast), mapping tables (.ai_am). It gives what they say and judges none of it: the linker and the game do. "+
			"files: each one read, or missing, and its lines that end in LF alone (lf_lines). states: every substate, whether the "+
			"tree names it and the machine has it, its flags, its selector tables with their row count (none: no .ai_ast read has it). functions: what "+
			"the tree calls, the scripts that register each (none: no script on disk does), and with map whether the map's scripts load one. "+
			"With state, those states followed to their anims instead: tables (each row's cells), aliases (the file and line of each, and its "+
			"xanims with their GDT's type, looping and loopsync; no file: no mapping table has it; neither type nor stock: no GDT has the xanim, and no stock list, or with map none its zone reads), column_values (what ast_definitions.json lists for a column). For reading how an AI animates, before editing one of "+
			"these files and after."),
		mcp.WithString("ai", mcp.Required(), mcp.Description("An aitype's or AI vehicle's name, which a GDT defines and which names each file, or the name the files share (zm_zombie; "+
			"with an extension, never an asset): tables under another name are then left out.")),
		mcp.WithString("map", mcp.Description("The map or mod it is for: its own copies of the files come before share/raw's, and its scripts are followed.")),
		mcp.WithString("state", mcp.Description("The states to follow to their anims, as substate@state, * matching any run of characters (melee*).")),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH)."))),
		Handler: jsonHandler(func(_ context.Context, r mcp.CallToolRequest) (any, error) {
			return aiGet(r.GetString("tools_path", ""), r.GetString("ai", ""), r.GetString("map", ""), r.GetString("state", ""))
		})}
}

func aiCheckTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("ai_check",
		mcp.WithDescription("Find what the linker refuses in an AI's four files, and what they ask of one another and don't hold, by name, file and line. Run it after writing or editing one, before linking. "+
			"level error: the linker refuses it (each such rule was seen on a link made to break it): a missing file, state, selector table or alias; an "+
			"alias twice, with no xanim, or that only a second mapping table has; an xanim in no GDT (one only a stock list has is refused where a state plays it); a type, looping or loopsync its "+
			"state can't play; a node or a substate without what it needs; text the linker misreads (LF in the .ai_ast, a byte order mark, an empty line "+
			"in the .ai_am, a space by a name). warning: it says so and links. note: it links without a word, and what it's worth in game is yours to judge: a value, "+
			"column or node type Treyarch's files don't know and, with map, the functions the tree calls that no script the map loads registers, which can "+
			"leave zombies standing still. not_checked: what it couldn't see. No finding isn't a link that passes. ai_get shows the states and rows behind a finding."),
		mcp.WithString("ai", mcp.Required(), mcp.Description("An aitype's or AI vehicle's name, which a GDT defines and which names each file, or the name the files share (zm_zombie; "+
			"with an extension, never an asset).")),
		mcp.WithString("map", mcp.Description("The map or mod it is for: its own copies of the files come before share/raw's, its scripts are followed, and its zone says which stock lists count.")),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH)."))),
		Handler: jsonHandler(func(_ context.Context, r mcp.CallToolRequest) (any, error) {
			return aiCheck(r.GetString("tools_path", ""), r.GetString("ai", ""), r.GetString("map", ""))
		})}
}

func newAICmd() *cobra.Command {
	root := &cobra.Command{Use: "ai", Short: "Read and check a zombie's behavior tree and anim tables"}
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
	check := &cobra.Command{Use: "check <aitype | file name>",
		Short: "Find what an AI's four files ask of one another and don't hold",
		Long:  aiCheckTool().Tool.Description,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			out, err := aiCheck(toolsPath, a[0], mapName)
			if err := printIndented(c.OutOrStdout())(out, err); err != nil {
				return err
			}
			if out.Errors > 0 {
				return fmt.Errorf("%d error(s) (see \"findings\")", out.Errors)
			}
			return nil
		}}
	check.Flags().StringVar(&mapName, "map", "", "the map or mod it is for: its own files first, its scripts followed, its zone's stock lists")
	check.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	root.AddCommand(get, check)
	return root
}
