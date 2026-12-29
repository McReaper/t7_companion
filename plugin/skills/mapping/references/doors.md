# Doors: the way back for zombies, the swing, and the prompt

Referenced from `plugin/skills/mapping/SKILL.md`. Read that file first. This is for a door zombies won't path through once it is open, one that swings through the wall, one that shows no prompt, or one that cuts the floor above.

## `DYNAMICPATH` isn't what makes an opened door passable

`_zm_blockers.gsc` calls `DisconnectPaths()` on every door `script_brushmodel` at init and `ConnectPaths()` on the `script_noteworthy "clip"` piece when it opens, so the community fix of ticking `DYNAMICPATH` on the clip is not the missing piece (zm_giant's one door clip carries it, beside the script's own calls). A door zombies still won't path through after opening is usually a clip too thin to cut the navmesh cleanly (community report: use thick clip brushes).

## A leaf with `DYNAMICPATH` keeps the way shut until `ConnectPaths()`

A `script_model` with `DYNAMICPATH` (`spawnflags 1`) cuts the navmesh by itself, where it stands, like the clip. **`NotSolid()` gives nothing back**: players walk through the leaf, and zombies still have no path. The way returns when the script calls `ConnectPaths()` on the leaf, or once the leaf has moved clear of the opening: the cut follows it, turned by `RotateYaw`, by its `angles` or by the entity it is linked to (verified in game, `FindPath` through the doorway after each step). So a leaf that is hidden, only made `NotSolid()`, or stops halfway keeps the door shut, though every clip was removed.

Two ways out: leave `DYNAMICPATH` off the leaf and what hangs on it, the clip alone cutting the navmesh, or call `ConnectPaths()` on every piece as it opens, as `_zm_blockers.gsc` does for a `script_model` as well as a `script_brushmodel` (`door_activate`).

## A leaf that swings through the wall: give `RotateTo` a yaw turn from the angles it has

A door opens to the right place but goes round the wrong way, through its frame, while another with the same keys opens well. Its model lies down in its file and is stood up by its angles, a pitch of `-90`. There yaw and roll turn it about the same axis, so one pose has many triplets, and the engine gives back another than the one typed in Radiant: a leaf placed at `-90 90 0` read `(270, 270, 180)` in script. `RotateTo` takes each of the three numbers to its target by its own shortest way, so from there to `-90 180 0` the leaf turns by yaw and roll at once and can go the long way round. `_zm_blockers.gsc` hands a `"rotate"` door's `script_angles` to `RotateTo` as they are, so a bought door does it too. A leaf with pitch 0 is safe (verified in game: 12 of 19 doors went the wrong way, none after the fix, the leaf's yaw read along each swing).

Work out the turn, then change only the yaw, from the angles the leaf has in game:

```gsc
// open_angles: the open pose, pitch -90 and roll 0, as typed in Radiant
turn = AngleClamp180( open_angles[1] - leaf.angles[1] - leaf.angles[2] );	// at pitch -90, its heading is yaw + roll
leaf RotateTo( leaf.angles + ( 0, turn, 0 ), 1 );
```

For a stock bought door, write `leaf.angles + ( 0, turn, 0 )` back into its `script_angles` before the door opens. A positive `turn` is counter-clockwise seen from above. `AngleClamp180` picks the short way, so a leaf that opens by more than 180° needs its turn written by hand. To check a door, print `leaf.angles[1] + leaf.angles[2]` a few times during the swing: the heading must go steadily from shut to open, on the side of the room the leaf opens into.

## A shut door's clip taller than the storey cuts the floor above too

`DisconnectPaths()` cuts every navmesh its brush reaches: a 149-high clip under a floor took the way off the floor above, and a 72-high one didn't (verified in game). Zombies upstairs then avoid a spot where nothing stands. Keep the clip that cuts the mesh lower than the ceiling; a taller `clip_player` may still stop the players.

## A buy door's `trigger_use` prompts only with its centre in sight

`trigger_use` draws its hint when the player looks at it (`t7kb:get` `defs-bo3::entity.trigger_use`, its definition): a `zombie_door` `trigger_use` straddling the doorway, its centre inside the door's own visible `script_brushmodel`, showed no prompt and logged no error, though the script had set its hint (the log registers `ZOMBIE_BUTTON_BUY_OPEN_DOOR_COST`). The same trigger, bounds and keys unchanged, prompted once that one brush was retextured `clip`, its centre still inside two `clip` brushmodels (verified on real runs, one change apart; community reports the hint shows only around the middle, t7kb 0.25). Keep a `trigger_use`'s centre clear of any drawn brush — a `clip` one there is fine, as on Treyarch's doors, whose triggers overlap only `clip` brushmodels, the door's look a `script_model` (zm_giant's `factory_doors.map`, verified in the install) — or use a `trigger_use_touch`, used on touch (`bin/t7.def.json`), which prompted in front of the same door.

The use trigger a script spawns follows the same rule: **t7kb:scripting**.
