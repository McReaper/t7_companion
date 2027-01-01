# Radiant integration

Your agent works in the Radiant you have open: it opens a map, finds what's in it, looks at its views, places and edits brushes, patches and entities, and runs Radiant's own menu commands. You watch each change land in your editor, and take any of them back with Ctrl+Z.

## What you need

- **t7kb**, [installed](../README.md#-install) with its MCP server in your agent. It comes with [T7RadiantBridge](https://github.com/McReaper/t7_radiant_bridge), the bridge it talks to.
- **[MTPlugins](https://github.com/Aidan601/MTPlugins)**, Radiant's plugin host: run its installer from [its releases](https://github.com/Aidan601/MTPlugins/releases/latest), or let `/t7kb:setup-or-update` fetch it for you. When your agent opens a map, t7kb puts its bridge in `bin/plugins/T7RadiantBridge/` and has MTPlugins load it, like any other plugin. A Radiant opened before MTPlugins was installed has to be closed once: MTPlugins loads as Radiant starts. With MTPlugins 1.2.0 or later, your agent also hears the errors Radiant prints in its console, the light bake's included.

## What the agent can do

| Action | Tool | What happens |
| --- | --- | --- |
| Open a map | `radiant_open` | In the Radiant that has it open, else the one running (never over unsaved changes unless you say so), else a new Radiant started on it. |
| Find things | `map_find` | Entities by class, key, distance to a point or your selection, with short ids and bounds; their brushes and patches on request. Also in a `.map` file that isn't open, a stock map or prefab. |
| Look | `map_view` | An image of the 3D view or a top, front or side view, with ids written on it, optionally under Radiant's baked lighting. Your camera and views are put back after. |
| Place and edit | `map_edit` | Brushes by their corners, patches by their control points, map text pasted as is, point entities; keys, moves, copies, deletions, materials and per-face textures. |
| Check the map (experimental) | `map_check` | The brush cod2map stops on without naming it, in the map or a prefab, and the planes left before its limit. Reads the saved file, Radiant running or not. |
| Find the ways out (experimental) | `map_bounds` | Every gap a player can walk or jump out of the map by, and every floor no zone holds, with the brushes beside it. Reads the saved file, as `map_check` does. |
| Find where zombies can't go (experimental) | `map_navmesh` | Floor players walk to with no navmesh, rooms no way joins, zombie spawn points off the mesh. Reads what the last compile wrote and the saved file. |
| Use Radiant's tools | `map_command` | Any menu entry (CSG Hollow, the Patch menu, File > Save…) on the things it names. |
| Build and play | `build` | Compile, light, link and launch the game, with cod2map's and the linker's problems in the report: [Maps and mods](cli/build.md). |

Every tool has a command-line twin: [the Radiant commands](cli/radiant.md), and [those that read the map's file](cli/map.md).

## What stays in your hands

- **One undo per batch.** Each `map_edit` batch is one entry in Radiant's Edit menu, named `t7kb: …`; a `map_command` leaves the one entry Radiant's own command makes.
- **Your edits win.** A batch that names something you changed or deleted since the agent last read the map is refused whole; the agent reads again first.
- **Only what you ask.** The agent places what you ask for and leaves the rest of the map alone: materials, props, lights, probes and mood are yours unless you hand them over.
- **Radiant holds the map.** The agent never writes the `.map` file behind Radiant's back, since Radiant's next save would overwrite it; it saves through Radiant before a build.

What each call costs in tokens: [map-tools-tokens.md](map-tools-tokens.md).
