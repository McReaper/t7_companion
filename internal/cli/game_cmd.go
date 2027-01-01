package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newGameCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "game",
		Short: "What the game printed and showed while it ran",
	}
	var a gameLogArgs
	log := &cobra.Command{Use: "log [map-or-mod]", Short: "Sort the game's console_mp.log, grep or tail it",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) == 1 {
				a.Name = args[0]
			}
			return printIndented(c.OutOrStdout())(gameLog(a))
		}}
	f := log.Flags()
	f.StringVar(&a.ToolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)")
	f.StringVar(&a.Path, "path", "", "a log file to read instead of finding the current one")
	f.StringVar(&a.Grep, "grep", "", "the last launch's lines matching this regular expression (case-insensitive), with context")
	f.IntVar(&a.Context, "context", 0, "lines before and after each grep match (default 2, at most 10)")
	f.IntVar(&a.Max, "max", 0, "grep matches given at most (default 50, at most 200)")
	f.IntVar(&a.Tail, "tail", 0, "the last launch's last lines (at most 500)")
	f.IntVar(&a.After, "after", 0, "read only the lines after this line of the file: what is new since an earlier read")
	root.AddCommand(log, newGameViewCmd(), newGameRestartCmd(), newGameCommandCmd())
	return root
}

const toolsPathHelp = "BO3 mod-tools root (default: $TA_TOOLS_PATH; $TA_GAME_PATH wins for the game root)"

func newGameViewCmd() *cobra.Command {
	var a gameViewArgs
	var out string
	view := &cobra.Command{Use: "view", Short: "Save pictures of the open game's window, on one sheet", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			res, jpg, err := gameView(c.Context(), a)
			if err != nil {
				return err
			}
			if err := os.WriteFile(out, jpg, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "t7kb: wrote %s\n", out)
			return printIndented(c.OutOrStdout())(res, nil)
		}}
	f := view.Flags()
	f.IntVar(&a.Count, "count", 1, "how many pictures, at most 30")
	f.Float64Var(&a.Every, "every", gameEvery, "seconds between two; 0 for as fast as they come")
	f.StringVar(&a.After, "after", "", "start when a new line of console_mp.log holds this text (default: at once)")
	f.StringVar(&out, "out", "game_view.jpg", "where to write the sheet")
	f.StringVar(&a.ToolsPath, "tools-path", "", toolsPathHelp)
	return view
}

func newGameRestartCmd() *cobra.Command {
	var a gameRestartArgs
	restart := &cobra.Command{Use: "restart [map]", Short: "Load the map's last link in the open game, without closing it", Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) == 1 {
				a.Map = args[0]
			}
			return printIndented(c.OutOrStdout())(gameRestart(c.Context(), a))
		}}
	restart.Flags().BoolVar(&a.InFront, "in-front", false, "restart even while the game's window is the one in front")
	restart.Flags().StringVar(&a.ToolsPath, "tools-path", "", toolsPathHelp)
	return restart
}

func newGameCommandCmd() *cobra.Command {
	var a gameCommandArgs
	command := &cobra.Command{Use: "command <line>", Short: "Type a line in the open game's console, and print what the log says after it", Args: cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			a.Line = strings.Join(args, " ")
			return printIndented(c.OutOrStdout())(gameCommand(c.Context(), a))
		}}
	command.Flags().BoolVar(&a.InFront, "in-front", false, "type even while the game's window is the one in front")
	command.Flags().StringVar(&a.ToolsPath, "tools-path", "", toolsPathHelp)
	return command
}
