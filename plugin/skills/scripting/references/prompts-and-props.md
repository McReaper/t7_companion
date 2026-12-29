# Prompts a script makes: unitriggers and use triggers

Referenced from `plugin/skills/scripting/SKILL.md`. Read that file first. This is for a prompt that doesn't show, or whose press does nothing.

## A unitrigger's press arrives as `"trigger_activated"` on its parent

The physical trigger only exists while a player is in range; stock `unitrigger_logic` waits on it, filters invalid players (downed, drinking), then does `self.stub.related_parent notify("trigger_activated", player)` (`_zm_unitrigger.gsc:900-924`). Inside the prompt function `self` is the spawned trigger (`self.stub` the stub), so `SetHintString` goes on `self`.

## A `create_unitrigger` prompt never shows in a zone still shut: use `create_dyn_unitrigger`

`register_static_unitrigger` files the stub under the zone it stands in, and the main loop only looks at the stubs of active zones, plus the dynamic ones (`_zm_unitrigger.gsc:236-306`, `391-406`). The prompt of a door that a script opens often stands inside the volume of the zone behind it: that zone waits for the door, and the door's prompt waits for the zone. Nothing is logged. **`create_dyn_unitrigger` takes the same arguments** and keeps the stub in `dynamic_stubs`, looked at whatever the zones (verified in game: same place, same radius, a prompt with it and none without).

## A use trigger is offered only with its middle in sight: raise it over the item

A `trigger_radius_use`, spawned by hand or by a unitrigger, gives no prompt and takes no press while a clip or a brush hides its middle. An item on a pipe or in rubble, whose clip is coarser than its model, has its origin inside that clip, so it can't be taken from any side. **Put the trigger some 14 units over the top of what hides it** (verified in game: the same press, one trigger inside a `clip` brush, one 14 over it). The rule is a door's too: **t7kb:mapping**.
