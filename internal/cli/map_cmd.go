package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

func newRadiantCmd() *cobra.Command {
	var toolsPath string
	root := &cobra.Command{
		Use:   "radiant",
		Short: "Drive Radiant through the T7RadiantBridge plugin",
	}
	root.PersistentFlags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	var pid int
	var reload, discard bool
	open := &cobra.Command{Use: "open <map name | .map path>",
		Short: "Open a map in the running Radiant, or start Radiant on it",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			return printIndented(c.OutOrStdout())(radiantOpen(c.Context(), toolsPath, a[0], pid, reload, discard))
		}}
	open.Flags().IntVar(&pid, "pid", 0, "the Radiant to use when several run")
	open.Flags().BoolVar(&reload, "reload", false, "load the map again when it is already open, to show what changed on disk")
	open.Flags().BoolVar(&discard, "discard", false, "drop the Radiant's unsaved changes to load the map")
	root.AddCommand(withToolHelp(open, "radiant_open"))
	return root
}

// mapCraft points an agent on the command line, who gets no MCP server
// instructions, to the skill that holds the mapping craft.
const mapCraft = "Building or changing the map: the craft is in the t7kb:mapping skill, load it first. It has where\n" +
	"Treyarch's sizes are, which faces take caulk, which render shows a shape and which a material, and the\n" +
	"stock example to measure before building."

// withToolHelp puts the description of the MCP tool a map command is in its
// help, its arguments' too, where the map tools' rules are written once: a
// CLI user never sees the tool's.
func withToolHelp(c *cobra.Command, tool string) *cobra.Command {
	for _, t := range mapToolset().tools {
		if t.Tool.Name == tool {
			c.Long = c.Short + ".\n\n" + mapCraft + "\n\nIt is the MCP tool " + tool + ": its flags are the tool's arguments, - for _, but for the\n" +
				"one it takes in place (radiant open's map, map command's menu path; ids go in place or as --ids), and the\n" +
				"tools the description names are t7kb's commands (map_find is t7kb map find).\n" +
				tool + "'s description:\n\n" + t.Tool.Description + argumentsHelp(t.Tool.InputSchema.Properties)
		}
	}
	return c
}

// argumentsHelp lists a tool's arguments with their descriptions, by name.
func argumentsHelp(props map[string]any) string {
	names := make([]string, 0, len(props))
	for n := range props {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("\n\nIts arguments:")
	for _, n := range names {
		desc, _ := props[n].(map[string]any)["description"].(string)
		fmt.Fprintf(&b, "\n  %s: %s", n, desc)
	}
	return b.String()
}

func newMapCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "map",
		Short: "Find, see and edit the map open in Radiant",
		Long:  "Find, see and edit the map open in Radiant.\n\n" + mapCraft,
	}
	var a mapFindArgs
	var findIDs string
	find := &cobra.Command{Use: "find [id…]",
		Short: "List the entities that match, with their ids and bounds",
		RunE: func(c *cobra.Command, ids []string) error {
			a.IDs = append(ids, splitIDs(findIDs)...)
			return printIndented(c.OutOrStdout())(mapFind(c.Context(), a))
		}}
	fl := find.Flags()
	fl.StringVar(&findIDs, "ids", "", "ids, comma- or space-separated, as after the command")
	fl.StringVar(&a.Class, "class", "", "classname, * matching any run of characters")
	fl.StringVar(&a.Key, "key", "", "a key the entity has, or key=value")
	fl.StringVar(&a.Near, "near", "", "a point x,y,z: what comes within --radius of it by bounds, nearest first; an entity that owns brushes, the worldspawn too, goes by its brushes' and lists those near (its bounds and count stay the whole entity's)")
	fl.Float64Var(&a.Radius, "radius", 0, "with --near: the distance in units (default 256)")
	fl.BoolVar(&a.Selected, "selected", false, "only entities with a brush selected in Radiant")
	fl.BoolVar(&a.Brushes, "brushes", false, "list each entity's brushes and patches")
	fl.StringVar(&a.Keys, "keys", "", "which keys to show: all, or a comma list (default the naming keys)")
	fl.IntVar(&a.Limit, "limit", 0, "how many entities at most (default 50)")
	fl.IntVar(&a.PID, "pid", 0, "the Radiant to read when several run")
	fl.StringVar(&a.Map, "map", "", "read this .map file instead of the map open in Radiant: a map's name, or a path relative to map_source/")
	fl.StringVar(&a.ToolsPath, "tools-path", "", "with --map: BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	root.AddCommand(withToolHelp(find, "map_find"), withToolHelp(newMapViewCmd(), "map_view"),
		withToolHelp(newMapEditCmd(), "map_edit"), withToolHelp(newMapCommandCmd(), "map_command"),
		withToolHelp(newMapCheckCmd(), "map_check"), withToolHelp(newMapBoundsCmd(), "map_bounds"),
		withToolHelp(newMapNavmeshCmd(), "map_navmesh"))
	return root
}

func newMapCheckCmd() *cobra.Command {
	var toolsPath string
	check := &cobra.Command{Use: "check <map name | .map path>",
		Short: "Name the brushes cod2map stops on, and count the map's planes (experimental)",
		Long:  "Name the brushes cod2map stops on, and count the map's planes.\n\n" + mapCheckLimits,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			out, err := mapCheck(toolsPath, a[0])
			if err := printIndented(c.OutOrStdout())(out, err); err != nil {
				return err
			}
			if out.Errors > 0 {
				return fmt.Errorf("%d error(s) (see \"problems\")", out.Errors)
			}
			return nil
		}}
	check.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	return check
}

func newMapBoundsCmd() *cobra.Command {
	var toolsPath, from string
	cmd := &cobra.Command{Use: "bounds <map name | .map path>",
		Short: "Find where a player can walk or jump out of the map (experimental)",
		Long:  "Find where a player can walk or jump out of the map.\n\n" + mapBoundsLimits,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			out, err := mapBounds(toolsPath, a[0], from)
			if err := printIndented(c.OutOrStdout())(out, err); err != nil {
				return err
			}
			if len(out.Openings) > 0 {
				return fmt.Errorf("a player can leave the map (see \"openings\")")
			}
			return nil
		}}
	cmd.Flags().StringVar(&from, "from", "", "a point x,y,z on a floor to start from (default: the map's spawns)")
	cmd.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	return cmd
}

func newMapNavmeshCmd() *cobra.Command {
	var toolsPath string
	cmd := &cobra.Command{Use: "navmesh <map name | .map path>",
		Short: "Find the floor, rooms and spawn points the compiled navmesh leaves out (experimental)",
		Long:  "Find the floor, rooms and spawn points the compiled navmesh leaves out.\n\n" + mapNavmeshLimits,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, a []string) error {
			return printIndented(c.OutOrStdout())(mapNavmesh(toolsPath, a[0]))
		}}
	cmd.Flags().StringVar(&toolsPath, "tools-path", "", "BO3 mod-tools root (default: $TA_TOOLS_PATH)")
	return cmd
}

func newMapCommandCmd() *cobra.Command {
	var menu, ids string
	var pid int
	command := &cobra.Command{Use: "command <menu path> [id…]",
		Short: "Run a Radiant menu entry on the entities and brushes named, or list a menu (--menu)",
		RunE: func(c *cobra.Command, a []string) error {
			if c.Flags().Changed("menu") {
				if len(a) > 0 || ids != "" {
					return fmt.Errorf("--menu takes the menu as its value and nothing after it (got %q): a submenu is --menu=\"Selection/CSG\"", strings.TrimSpace(strings.Join(a, " ")+" "+ids))
				}
				return printIndented(c.OutOrStdout())(mapCommand(c.Context(), "", nil, &menu, pid))
			}
			if len(a) == 0 {
				return fmt.Errorf("give a menu path (Selection/CSG/CSG Hollow), or --menu to list a menu's entries (--menu= the menu bar)")
			}
			return printIndented(c.OutOrStdout())(mapCommand(c.Context(), a[0], append(a[1:], splitIDs(ids)...), nil, pid))
		}}
	command.Flags().StringVar(&ids, "ids", "", "what to select for it, comma- or space-separated, as after the menu path")
	command.Flags().StringVar(&menu, "menu", "", "list a menu's entries instead, the menu named by its labels from the menu bar down joined by / (Selection/CSG); --menu= (empty) lists the menu bar")
	command.Flags().IntVar(&pid, "pid", 0, "the Radiant to use when several run")
	return command
}

func newMapEditCmd() *cobra.Command {
	var file, label, revsJSON string
	var pid int
	edit := &cobra.Command{Use: "edit --ops <file|->",
		Short: "Apply a batch of ops (a JSON array, as map_edit takes) as one undo step",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			raw, err := readInput(file, c.InOrStdin())
			if err != nil {
				return err
			}
			ops, err := decodeOps(raw)
			if err != nil {
				return err
			}
			var revs map[string]string
			if revsJSON != "" {
				if err := decodeStrict([]byte(revsJSON), &revs); err != nil {
					return fmt.Errorf("--revs: an object of id to rev: %w", err)
				}
			}
			return printIndented(c.OutOrStdout())(mapEdit(c.Context(), ops, revs, label, pid))
		}}
	edit.Flags().StringVar(&file, "ops", "-", "the ops' JSON file, - for stdin")
	edit.Flags().StringVar(&label, "label", "", `what the batch does: Radiant's undo menu shows "t7kb: <label>" (default: the ops counted)`)
	edit.Flags().StringVar(&revsJSON, "revs", "", `the rev map find gave each entity and brush the ops name, as JSON {"id": "rev"}, a brush's own, not its entity's; required for each`)
	edit.Flags().IntVar(&pid, "pid", 0, "the Radiant to edit when several run")
	return edit
}

func newMapViewCmd() *cobra.Command {
	var a mapViewArgs
	var out, viewIDs string
	view := &cobra.Command{Use: "view [id…]",
		Short: "Save an image of a view of the map, with ids on it, and print its projection",
		RunE: func(c *cobra.Command, ids []string) error {
			a.IDs = append(ids, splitIDs(viewIDs)...)
			res, png, err := mapView(c.Context(), a)
			if err != nil {
				return err
			}
			if err := os.WriteFile(out, png, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "t7kb: wrote %s\n", out)
			return printIndented(c.OutOrStdout())(res, nil)
		}}
	fl := view.Flags()
	fl.StringVar(&viewIDs, "ids", "", "ids to frame, comma- or space-separated, as after the command")
	fl.StringVar(&a.View, "view", "", "3d (default), top, front or side")
	fl.StringVar(&a.At, "at", "", "a point x,y,z to frame")
	fl.Float64Var(&a.Radius, "radius", 0, "with --at: how far around it to show (default 256)")
	fl.StringVar(&a.Camera, "camera", "", "3d: shoot from x,y,z,pitch,yaw,roll")
	fl.StringVar(&a.Render, "render", "", "3d: fake, fullbright, wireframe, real, view or density for this shot")
	fl.StringVar(&a.Hide, "hide", "", "volumes, sky or both comma-separated: hide them for this shot")
	fl.BoolVar(&a.Bake, "bake", false, "3d: bake Radiant's lighting first (its toolbar's bolt, at its L/M/H) and shoot under real lighting")
	fl.IntVar(&a.Size, "size", 0, "the image's longer side in pixels (default 768)")
	fl.BoolVar(&a.NoLabels, "no-labels", false, "leave the ids off the image")
	fl.IntVar(&a.PID, "pid", 0, "the Radiant to see when several run")
	fl.StringVar(&out, "out", "map_view.png", "where to write the image")
	return view
}
