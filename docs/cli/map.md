# A map's file: what a compile doesn't tell you

These commands read a map's `.map` file as last saved, with the prefabs it places, whether Radiant runs or not, and change nothing. A layer the compile ignores is left out. Each brush they name comes with its id and the prefab that holds it: `t7kb map find --map <prefab> <id>` shows it. [All commands](../cli.md).

All three are **experimental**: they work out from the files what the compiler and the game do, and few maps have borne them out. Each one's `--help` says what its answer is worth. Check a place in Radiant or in game before changing your map for it.

## `t7kb map check <map name | .map path>`

Names the brush cod2map stops on when it says only `Winding point limit (64) exceeded on brush face`, and counts the map's distinct planes before `MAX_MAP_PLANES`.

```
t7kb map check zm_castle
t7kb map check _prefabs/zm/zm_castle/rubble.map
```

Each problem comes with the brush's id, the prefab that holds it, where it stands in the map, and how many times the map holds it. It exits 1 on an error: a brush open on a side, a prefab that isn't there. A brush that encloses nothing, a sliver, a brush of more than 32 faces and a map near the plane limit are warnings.

| Option | What it does |
| --- | --- |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |

## `t7kb map bounds <map name | .map path>`

Finds where a player can walk or jump out of the map: a gap in the clip over a fall for ever, or a floor no zone holds, where the zombies' script kills them. A sealed map can have both, its sky box being whole: the leak check doesn't look at them.

```
t7kb map bounds zm_castle
t7kb map bounds _prefabs/zm/zm_castle/tunnel.map --from 0,0,8
```

It walks a player's body from the map's spawns, everywhere they get to walking, then jumping (50 up, 220 far), the doors and debris they buy taken as open, and takes some ten seconds. Each opening comes with where the player's feet are as they leave, about how wide it is, whether they get there walking or only jumping, and the two nearest brushes. It exits 1 when it finds one. Past a `trigger_hurt` whose `dmg` is 20 or more, a `kill_brush` or a `trigger_out_of_bounds`, there is none: the map takes care of the player there.

Only clip and solid brushes and patches stop the player: the sky doesn't, and a door that is only a model, with no clip behind it, is an opening. It doesn't follow teleporters, lifts or mantles; `zones_not_reached` names the zones it never got to, which `--from` a point in them checks.

| Option | What it does |
| --- | --- |
| `--from` | a point `x,y,z` on a floor to start from, instead of the map's spawns |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |

## `t7kb map navmesh <map name | .map path>`

Finds what the map's compiled navmesh leaves out. No compile, link or log says it: zombies there stand still, or never come.

```
t7kb map navmesh zm_castle
```

It reads the mesh the last compile wrote, `share/raw/maps/<mode>/<map>_navmesh.hkt`, and compares it with the floor players walk to from the map's spawns, in ten to forty seconds. It says when the map or one of its prefabs was saved since that compile.

- `covered_percent` is the share of that floor on the mesh.
- `no_mesh` lists the stretches of it, 64 units wide or more, with none. Most often it is a room cut off from the others that holds no seed: put one `node_pathnode` at the point given, then compile again. `seeded` marks one that has a seed already: it is too low, or a clip cuts it.
- `cut_off` lists the rooms on the mesh that no way joins to the one players walk most, with the narrowest gap between them and where it is: often a closed door. A window's boards, a teleporter or a script may join the room in game.
- `lost_spawns` lists the zombies' spawn points off the mesh, or on a piece of it no player walks.

Each is a place to look at, not an error: a floor may be left out on purpose, so it exits 0. It doesn't say how many zombies fit abreast in a passage.

| Option | What it does |
| --- | --- |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |
