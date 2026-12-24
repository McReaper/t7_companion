package cli

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
)

// aiToolset checks the files an AI runs on: its behavior tree and anim tables.
func aiToolset() toolset {
	return toolset{name: "ai", tools: []server.ServerTool{aiCheckTool()}}
}

func aiCheckTool() server.ServerTool {
	return server.ServerTool{Tool: mcp.NewTool("ai_check",
		mcp.WithDescription("Check the files a zombie or another AI runs on against one another: behavior tree (.ai_bt), anim state machine "+
			"(.ai_asm), selector table (.ai_ast), mapping tables (.ai_am). Errors, what the linker stops on: a line ending in LF, a file that "+
			"isn't there, a state, selector or alias the next file doesn't have, an alias twice or with no anim, an anim whose type or looping "+
			"the substate can't use. Warnings, what fails without a word in game: a row whose value never matches, xanims nothing defines, and, "+
			"with map, the functions of the tree that no script the map loads registers, the usual cause of zombies that stand and dance, with "+
			"the script to be #using. Run it after writing or editing one of these files, before linking. "+aiCheckLimits),
		mcp.WithString("ai", mcp.Required(), mcp.Description("An aitype's name (archetype_zm_zombie), or the name the files share (zm_zombie; "+
			"with an extension, never an aitype).")),
		mcp.WithString("map", mcp.Description("The map or mod it is for: its own copies of the files come before share/raw's, and its scripts are followed.")),
		mcp.WithString("tools_path", mcp.Description("BO3 mod-tools root (default $TA_TOOLS_PATH)."))),
		Handler: jsonHandler(func(_ context.Context, r mcp.CallToolRequest) (any, error) {
			return aiCheck(r.GetString("tools_path", ""), r.GetString("ai", ""), r.GetString("map", ""))
		})}
}

func newAICmd() *cobra.Command {
	root := &cobra.Command{Use: "ai", Short: "Check a zombie's behavior tree and anim tables"}
	var toolsPath, mapName string
	check := &cobra.Command{Use: "check <aitype | file name>",
		Short: "Find where an AI's four files don't fit together (experimental)",
		Long:  "Find where an AI's four files don't fit together.\n\n" + aiCheckLimits,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			out, err := aiCheck(toolsPath, a[0], mapName)
			if err := printIndented(c.OutOrStdout())(out, err); err != nil {
				return err
			}
			if out.Errors > 0 {
				return fmt.Errorf("%d error(s) (see \"problems\")", out.Errors)
			}
			return nil
		}}
	check.Flags().StringVar(&mapName, "map", "", "the map or mod it is for: its own files first, and its scripts followed")
	check.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	root.AddCommand(withToolHelp(check, "ai_check"))
	return root
}
