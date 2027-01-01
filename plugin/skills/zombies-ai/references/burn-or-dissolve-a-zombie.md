Detail for **t7kb:zombies-ai** (`plugin/skills/zombies-ai/SKILL.md`): changing the material of a living or dying zombie, to burn, freeze or dissolve it. Read the parent skill first. Seen in game on a usermap, solo.

## One material in place of all of his: the duplicate render filters

An AI wears several models (body, head, hat), each with its materials. `duplicate_render::set_dr_filter_framebuffer` (CSC, `duplicaterender_mgr.csc`) draws them all with one material of yours while a flag is set; `set_dr_filter_framebuffer_duplicate` draws yours **over** them. Treyarch's `_zm_weap_raygun_mark3.csc` is the short example: one filter at init, then `self duplicate_render::set_dr_flag( "dissolve_on", n )` and the update from an actor clientfield.

For a change that spreads, use one after the other: over him while it spreads, in his place once it covers him. Name the material with its prefix, in the filter and in the zone: `material,mc/<name>`.

## His whole shadow stays on the wall

The override is for the picture only. The shadow pass still draws his own materials, even when yours has a `build shadowmap depth` technique, so the body is eaten away in front of a whole shadow. Change the model instead: a twin xmodel whose `skinOverride` puts your material in (**t7kb:assets**), swapped in with `SetModel`, and `Detach` then `Attach` for the head and the hat. A material whose shadow is cut like its picture: **t7kb:shaders**.

- **A head is attached by a bone**: its world matrix starts there, not at the feet, so a pattern that rises from the floor needs the actor's own origin.
- **`GetTagOrigin` of a bone the new model lacks is a script error**, and the notetracks of the animation under way still fire after a `SetModel`.

## Keep him standing and whole while it happens

- `self.tesla_death = true` before `DoDamage` plays the Wunderwaffe's standing death (`_zm_behavior.gsc` reads it).
- `self.no_gib = true` keeps him in one piece.
- To replace his death by your own scene, `self.dont_die_on_me = true`: `_zm.gsc` then doesn't apply the fatal blow, and a function given to `zm::register_zombie_damage_override_callback` is told that it would have killed.
- Play the sound at his place, `PlaySound( localClientNum, alias, origin )`, rather than on him: he is about to be deleted.
