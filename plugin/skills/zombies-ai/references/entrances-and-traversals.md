Detail for **t7kb:zombies-ai** (`plugin/skills/zombies-ai/SKILL.md`): bringing zombies in from a place the player can't reach, a hole, a pipe, a ceiling, a ledge. Read the parent skill first. Seen in game on a usermap, solo, unless a line says otherwise.

Contents:

- [A zombie that comes out of the ceiling never lands](#a-zombie-that-comes-out-of-the-ceiling-never-lands)
- [An entrance of your own: a custom spawner entry](#an-entrance-of-your-own-a-custom-spawner-entry)
- [Place the animation: it moves from its first frame](#place-the-animation-it-moves-from-its-first-frame)
- [A traversal node over 18 units up links nothing](#a-traversal-node-over-18-units-up-links-nothing)
- [A piece of floor stays an island](#a-piece-of-floor-stays-an-island)

## A zombie that comes out of the ceiling never lands

`script_noteworthy` `faller_location` sends the zombie through `_zm_ai_faller.gsc`, which ends on `self waittill( "zombie_land_done" )`. In the install the one function that sends it, `zombie_land()`, has its call commented out, and the actions of a faller are in Shangri-La's tree, `behavior/zm_temple_zombie.ai_bt`, not in an ordinary zombie's: on an ordinary map he stays in his fall (read in the scripts, not tried). Use an entry of your own.

## An entrance of your own: a custom spawner entry

On the spawn struct, `script_noteworthy` `custom_spawner_entry hole`: two words, the second a name you choose. Before the first round:

```gsc
zm_utility::register_custom_spawner_entry( "hole", &come_through_hole );

function come_through_hole( spot ) // self: the zombie
{
	self endon( "death" );
	self Ghost();
	self ForceTeleport( spot.origin, spot.angles );
	wait 0.1;
	self Show();
	self thread stop_when_shot();
	self AnimScripted( "entry_anim", spot.origin, spot.angles, "my_zombie_drop" );
	wait GetAnimLength( "my_zombie_drop" );
	self notify( "entry_done" );
	self StopAnimScripted();
	self notify( "risen", spot.script_string );
}

function stop_when_shot()
{
	self endon( "death" );
	self endon( "entry_done" );
	while ( self.health > 1 )
	{
		self waittill( "damage" );
	}
	self StopAnimScripted();
	self DoDamage( self.health + 666, self.origin );
}
```

(The shape of a function that runs in game, shortened: this text itself wasn't linked.)

- **Without the notify `risen`, the zombie never starts to hunt**: `zombie_think` waits for it. Its argument is the entry the zombie then heads for, `find_flesh` for none.
- **Without the watch on its health, it can't be killed on the way**: damage stops at 1 point during an `AnimScripted`, as `_zm_ai_faller.gsc` says in a comment and works round in the same way.
- **`unable to find animation '…' in tree 'generic'`**: an AI takes only the `generic` tree. Zone your own copy of `animtrees/generic.atr` with your anims added, one `xanim,` line each, and comment the stock line out (**t7kb:compiling**). That file isn't UTF-8 and has CRLF line ends: edit it as bytes.
- **Zombies pile up at one entrance**: `level.zm_custom_spawn_location_selection`, which The Giant sets too, picks the place. Have it skip the last one used: two places then took 24 zombies at the pace of four players.

## Place the animation: it moves from its first frame

The origin you give `AnimScripted` is where `tag_origin` is on the clip's frame 0 **as authored**. A clip whose root starts at (37, 0, 23) and is placed as if it started at 0 ends 37 short and 23 low. Read the root on the first and the last frame (`exportx -f <name>.xanim_bin -m export`), and count from the difference. Started in its middle, by the start-time argument, the clip still hangs from its first frame: take away what the skipped part would have travelled.

To place the nodes of a jump, read the clip too: the frame where the hand lands gives the distance from the start to the ledge, the last frame where the zombie ends up.

## A traversal node over 18 units up links nothing

`node_negotiation_begin` and `node_negotiation_end` catch the navmesh only within `"nodeRange" : "18"` units (`radiant/configs/navmesh.json`). Higher, the jump links nothing, with no line in `.badnodes` and no warning: `FindPath` fails, and the zombie stands. Traversal prefabs made by the community often have the node 40 up. Put it 8 above the floor.

The stock table of an ordinary zombie, `zm_factory_zombie.ai_ast`, knows six traversals under `traverse@zombie`: `zm_jump_up_to_climb`, and `zm_jump_down_` `72`, `96`, `127`, `184` and `190`. Another name needs its line there and in the `.ai_am`.

## A piece of floor stays an island

When the mesh is there and `FindPath` still fails:

- **Two walkable surfaces that overlap in height don't join**: lay them edge to edge.
- **Two clip slabs one unit apart** left 32 of a passage of 72 in the compiled mesh: make them overlap.
- **A step too high on one side is enough**: a `clip_ai` slope catches it.
- **A low lintel just past the end of a passage** cuts all of it, and nothing on the floor shows it: look at the height, 72 at least.

To find the cut, ask `GetClosestPointOnNavMesh` every 4 units along a line through the place, then along two parallels 12 and 24 to the side. `TracePassedOnNavMesh` can't do it: it answers no at the joints between faces.
