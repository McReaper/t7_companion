Detail for **t7kb:zombies-ai** (`plugin/skills/zombies-ai/SKILL.md`) — what the navmesh covers, how wide a group's way must be, and how to ask the game what an AI can reach. Read the parent skill first.

Contents:

- [Three files decide what the mesh covers](#three-files-decide-what-the-mesh-covers)
- [A region that holds no seed gets no mesh, however big it is](#a-region-that-holds-no-seed-gets-no-mesh-however-big-it-is)
- [A clip lets the mesh through by its name, not its flags](#a-clip-lets-the-mesh-through-by-its-name-not-its-flags)
- [A group needs 64 units or more, and the mesh never says so](#a-group-needs-64-units-or-more-and-the-mesh-never-says-so)
- [Perk machines and the Pack-a-Punch cut the mesh when the game starts](#perk-machines-and-the-pack-a-punch-cut-the-mesh-when-the-game-starts)
- [Ask `FindPath` on a live zombie whether a place can be reached](#ask-findpath-on-a-live-zombie-whether-a-place-can-be-reached)
- [Place a test zombie without its rise](#place-a-test-zombie-without-its-rise)
- [Survey a whole map with one zombie](#survey-a-whole-map-with-one-zombie)

## Three files decide what the mesh covers

- **`bin/default_navmesh_settings.json` sizes the AI it is built for**: `characterHeight` 72, `minCharacterWidth` 31, `maxStepHeight` 18, `simplification.minCorridorWidth` 30. A passage narrower than about 31 units gets no mesh at all, which reads as "the AI won't go there" rather than "too tight".
- **`radiant/configs/navmesh.json` says what the mesh ignores, what carves it, and where it starts**: its `exclusions` (triggers, volumes, `script_brushmodel`, models, some clips), its `carvers` (`clip_carver`, `clip_navmesh_carver`) and its `seeds` (`node_*`, `info_player_start`, `actor_*`, the MP and CP spawns).
- **`share/raw/maps/<mode>/<map>_navmesh.hkt` is the compiled mesh**, its vertices float4 in metres (divide by 0.0254 for units), at the foot of the walls: the mesh isn't shrunk by the AI's radius. `t7kb:map_navmesh` reads it in the map's units: its `pieces`, which nothing in the mesh joins, or the faces, traversals and seeds `near` a point. After a compile, ask it with `spawns`: it lays the players' starts, the risers and the other spawns on the pieces, prefabs' included. One with no face has no mesh under it, and one on another `piece` than the players' starts is on an island (the far side of a boarded window often is, and the barrier takes zombies across in game). Ask `near` for a room or a spawn your own script makes. The linker packs it as the `navmesh` line of `zone_source/all/assetinfo/<map>.csv`, about twice its size: a mesh that stays small when the map grows is one missing its regions.

(Verified in the install and on compiled maps.)

A **`nav_volume`** brush entity is a different thing: it defines a 3D space "covered by a Nav Volume" (`t7.def.json`), which community reports tie to **flying** AI. So `NavVolume generation is skipped... no nav_volume brush in the level` is harmless on a ground-only map and matters once you add flying units: add a `nav_volume` covering their airspace then (community).

## A region that holds no seed gets no mesh, however big it is

Zombies spawn, then stand; the log has `PATHFIND_FAILURE_INVALID_START` and, every game, `SetGoal() unsupported goal type` from `_zm_behavior.gsc`, easily taken for a stock bug. The build is clean; `t7kb:map_navmesh` has no face `near` a point of the region. Cause: the compiler keeps a walkable region only when a seed stands within 14 units of it (`pruning.minDistanceToSeedPoints`), and a region cut off from the others by a wall, a gap or a step over 18 needs its own (a buy door is a `script_brushmodel`, which cuts nothing here). A seed under the floor, like an actor at z 0 on a floor at z 2, counts for nothing.

Fix: put one `node_pathnode` in each region that has no spawn or actor of its own, 1 to 8 units above the floor and clear of every brush within 16 units and 72 high, or it is in solid: exactly at the floor's height already is, and so is a 4-unit slab 11 units away. The linker only counts them (`Found 2 bad nodes … dumped to`); their places are in `zone_source/all/assetinfo/<map>.badnodes` (verified at link). zm_giant places 59, 53 of them in its prefab `zm_giant_nodes.map`. On a ported map of 26,600 clip brushes, cut into many regions, seeds took the mesh from 2.4% of the floor to 89.9% (verified in game). A map whose rooms join needs none: its player start seeds it all. A seeded room can still be an island, its own `piece`, joined to nothing: a door left closed, its leaf a 4-unit clip, cut a start room off from the rest this way (verified in game).

## A clip lets the mesh through by its name, not its flags

`clip_player` is in `navmesh.json`'s exclusions; Treyarch's player clips with a surface (`concrete_`, `metal_`, `wood_`, `rock_`, `brick_`, `foliage_clip_player`) are not, though `aiClip` is 0 on them too. So they shut the AI's way, and nothing says it: the passage just has no mesh. They are the natural pick wherever a player walks, since `clip_player` has no footstep sound.

Fix: before using one where AI must pass, add its line to `exclusions`, then compile:

```json
{ "type": "concrete_clip_player" },
```

A `*` counts only where it is written, so `clip_player` doesn't cover the others. The file serves every map of the install: commit it on its own (verified on real builds).

A player clip with one face of another material stops the mesh too (**t7kb:mapping**, collision).

## A group needs 64 units or more, and the mesh never says so

Six zombies sprinting through each of 38 passages, in game:

| Width | What happens |
|---|---|
| under 31 | no mesh |
| 36–44 | jams: all six got through 1 passage of 8 |
| 60 | passes, slower: 11 of 13 |
| 90 and over | flows: 14 of 15 |

Treyarch's `Scale_Standards.pdf` asks 56 for a single door, 64 for a pinch point 32 to 64 deep, 128 for a hallway, 160 with combat in it (96 is the least clearance, over 128 at most). For a group's only way, 72 has held on all 88 passages of one map, with the parent skill's `cant_move_cb` hook and a script that moved the zombies standing where no path starts, 26 in that run (verified in game). Below 72 high, nothing passes; doors are 96.

`IsPointOnNavMesh( point, radius )` doesn't measure width: a radius of 56 passes in the middle of a 36-wide passage. Sample `IsPointOnNavMesh( p, 0 )` every 2 units across instead: it gives the width within 4 units.

Zombies that touch can lock at any width: only the hook cures that.

## Perk machines and the Pack-a-Punch cut the mesh when the game starts

Zombies won't go past a machine, or stick beside it, and neither Radiant nor the compile shows a thing. The machine's collision is spawned by the script, which calls `DisconnectPaths()` on it (`_zm_perks.gsc:1555`, `_zm_pack_a_punch.gsc:118`): a perk machine takes a box of about 88 × 76 units out of the mesh (measured in game). Keep 72 units or more between that box and any wall or doorway. In the map a machine is a struct in a `misc_prefab`, so a check that reads only brushes calls the passage free.

**A machine that a script moves or spawns cuts nothing by itself.** `FindPath` runs straight through it and the zombie stops against it, 28 units from its middle. After `Solid()`, call `DisconnectPaths()` on the `script_model` itself, and `ConnectPaths()` before it moves again (verified in game).

The doors, the debris and the boarded windows disconnect too, until they open (a door zombies still won't pass once open: **t7kb:mapping**, its page on doors). The box and the power switch don't (stock zombies scripts).

To keep zombies off a spot, use `DisconnectPaths` rather than deleting the mesh there: deleting can leave a fragment no zombie can route around.

## Ask `FindPath` on a live zombie whether a place can be reached

| Call | Answer |
|---|---|
| `zombie FindPath( a, b, false, false )` | right, for a place cut off and for one joined |
| `PathDistance( a, b )` | an estimate: undefined between points zombies do cross |
| `PathDistance( a, b, true, zombie )` | gives a distance even to a room nothing joins |

(Verified in game over about 22,800 points.) Three conditions:

- **The zombie may move.** In `PathMode( "dont move" )`, no path is ever found.
- **It is alive.** `round_spawn_failsafe` (`zombie_utility.gsc`) kills a zombie that hasn't moved 24 units in 30 seconds, and every later answer is wrong: set `ignore_round_spawn_failsafe = true` on one you park.
- **The third argument is `false`.** `allowPartial`, which Treyarch often passes `true`, accepts a path that stops short.

`FindPath` starts from the nearest good point, not from where the zombie stands. So use it to choose a goal, and `HasPath()` to know whether a zombie is stuck: `HasPath()` false while `IsPointOnNavMesh( zombie.origin, zombie )` is true, with `Cause: 'PATHFIND_FAILURE_UNREACHABLE'` in the console, is a zombie in a pocket, a small face of the mesh at a wall's foot or beside a crate with no way out wide enough.

## Place a test zombie without its rise

`zombie_utility::spawn_zombie` sends the zombie to a riser, and a `ForceTeleport` before it has `risen` is undone. To put one where you want:

1. Set `level.zombie_custom_think_logic` to a function that returns `true`: `zombie_think` then waits (`_zm_spawner.gsc:558`). Set it back to `undefined` once the test zombies are out.
2. Spawn the zombie, then `ForceTeleport` it.
3. `zombie notify( "zombie_custom_think_done", "find_flesh" );`
4. `zombie zm_spawner::zombie_complete_emerging_into_playable_area();` Without it, the zombie never chases.

Returning `false` instead leaves it standing for good (verified in game).

## Survey a whole map with one zombie

To draw which floor is joined to which, park one test zombie in the middle of the map (as above, `ignore_round_spawn_failsafe` set, `PathMode( "move allowed" )`), and go over a grid of points, one row a line of the log:

```gsc
q = GetClosestPointOnNavMesh( p, 90 );
if ( !isdefined( q ) || Distance2D( q, p ) > near )
	c = "0";	// no mesh here
else if ( zombie FindPath( q, middle, false, false ) )
	c = "1";	// joined to the middle
else
	c = "2";	// an island
```

`near` is about half the grid's step. Wait a server frame every 12 `FindPath` calls, stop if the zombie dies, and keep a line to about 110 digits. A map of 3,900 by 2,600 units takes under two minutes at a 12-unit step (verified in game). A `2` over a real room is a region to join or seed; a few digits at a wall's foot are a pocket.
