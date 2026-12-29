# Doors: the way back for zombies, and the prompt

Referenced from `plugin/skills/mapping/SKILL.md`. Read that file first. This is for a door zombies won't path through once it is open, or one that shows no prompt.

## `DYNAMICPATH` isn't what makes an opened door passable

`_zm_blockers.gsc` calls `DisconnectPaths()` on every door `script_brushmodel` at init and `ConnectPaths()` on the `script_noteworthy "clip"` piece when it opens, so the community fix of ticking `DYNAMICPATH` on the clip is not the missing piece (zm_giant's one door clip carries it, beside the script's own calls). A door zombies still won't path through after opening is usually a clip too thin to cut the navmesh cleanly (community report: use thick clip brushes).

## A leaf with `DYNAMICPATH` keeps the way shut until `ConnectPaths()`

A `script_model` with `DYNAMICPATH` (`spawnflags 1`) cuts the navmesh by itself, where it stands, like the clip. **`NotSolid()` gives nothing back**: players walk through the leaf, and zombies still have no path. The way returns when the script calls `ConnectPaths()` on the leaf, or once the leaf has moved clear of the opening: the cut follows it, turned by `RotateYaw`, by its `angles` or by the entity it is linked to (verified in game, `FindPath` through the doorway after each step). So a leaf that is hidden, only made `NotSolid()`, or stops halfway keeps the door shut, though every clip was removed.

Two ways out: leave `DYNAMICPATH` off the leaf and what hangs on it, the clip alone cutting the navmesh, or call `ConnectPaths()` on every piece as it opens, as `_zm_blockers.gsc` does for a `script_model` as well as a `script_brushmodel` (`door_activate`).

## A buy door's `trigger_use` prompts only with its centre in sight

`trigger_use` draws its hint when the player looks at it (`t7kb:get` `defs-bo3::entity.trigger_use`, its definition): a `zombie_door` `trigger_use` straddling the doorway, its centre inside the door's own visible `script_brushmodel`, showed no prompt and logged no error, though the script had set its hint (the log registers `ZOMBIE_BUTTON_BUY_OPEN_DOOR_COST`). The same trigger, bounds and keys unchanged, prompted once that one brush was retextured `clip`, its centre still inside two `clip` brushmodels (verified on real runs, one change apart; community reports the hint shows only around the middle, t7kb 0.25). Keep a `trigger_use`'s centre clear of any drawn brush — a `clip` one there is fine, as on Treyarch's doors, whose triggers overlap only `clip` brushmodels, the door's look a `script_model` (zm_giant's `factory_doors.map`, verified in the install) — or use a `trigger_use_touch`, used on touch (`bin/t7.def.json`), which prompted in front of the same door.

The use trigger a script spawns follows the same rule: **t7kb:scripting**.
