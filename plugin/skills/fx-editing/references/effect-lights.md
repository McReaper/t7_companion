# A light inside an effect: a torch, a lamp that fades, a headlight

Referenced from `plugin/skills/fx-editing/SKILL.md`. Read that file first. Seen in game on a usermap, solo, unless a line says otherwise.

## Contents

- [The torch lights all round: `SPOT` isn't a cone](#the-torch-lights-all-round-spot-isnt-a-cone)
- [Its cookie is missing: the `fx,` line comes too late](#its-cookie-is-missing-the-fx-line-comes-too-late)
- [Stop it: `StopFX` lets it finish, `KillFX` cuts it](#stop-it-stopfx-lets-it-finish-killfx-cuts-it)
- [The light is missing, though the effect plays](#the-light-is-missing-though-the-effect-plays)
- [Carry it with the player's view](#carry-it-with-the-players-view)

## The torch lights all round: `SPOT` isn't a cone

Hundreds of stock effects say `PRIMARY_TYPE SPOT`, and copying one gives a light that goes every way as soon as its radius is large. **`PRIMARY_TYPE PRIMARY_SPOT` gives a real cone.** Start from `vehicle/fx_headlight_mil_macv_ri.efx`, which has it, with a cookie (`def`).

What drives the light is its curves, not the keys of the same meaning: `lightIntensityGraph` (2 to the power of the stops), `lightRadiusGraph`, `lightFovGraph` (the whole angle) and `colorGraph`, where `_color` changes nothing. **`near_edge` is a share of the radius**: at 0.5, all that is nearer than half the reach stays black, which is nothing on a headlight and everything on a torch. 0.09 suited a reach of 1,200.

## Its cookie is missing: the `fx,` line comes too late

`Cookie "…" ignored for light, try adding this asset earlier in the zone file`, among the warnings of a link that passes. The light works, without its pattern. Put the effect's `fx,` line **before** `gfx_map,` in the zone.

## Stop it: `StopFX` lets it finish, `KillFX` cuts it

`StopFX` ends the spawning, and an element already born lives out its life: a light that loops over several seconds still shines two seconds later, then goes out at once. `KillFX( localClientNum, handle )` puts it out on the spot. Neither fades.

For a lamp that comes up and dies down without a step:

- **In**: in the same effect, a first turn played once, its intensity curve multiplied by a rise, then the looping element with a `spawnDelayMsec` of that turn's length.
- **Out**: `KillFX`, and at the same instant a one-shot effect that starts from the loop's average and falls to zero. Keep the flicker small, or the joint shows.

Check it on a film, by the average of a patch of wall every 0.2 s: the eye forgives what the curve doesn't.

## The light is missing, though the effect plays

- **Played on the frame its entity appears**, an effect lost its light and all that must follow it (`runRelToEffect`), even after `util::waittill_dobj`. Played 0.1 s later, alone, it held each time.
- **Inside a model, it lights the wall and leaves the model dark.** Put it in front.
- **A strong light of an almost pure red or orange floods the room in one flat colour**: keep some green and blue in it.

## Carry it with the player's view

On the player, the effect doesn't always show; linked to `tag_weapon_right`, the light went off at an angle. What held: a client `script_model`, `tag_origin`, whose origin and angles are written each frame from `GetCamPosByLocalClientNum( localClientNum )` and `GetCamAnglesByLocalClientNum( localClientNum )`. For another player's torch, copy the origin and angles of `tag_weapon_right` each frame in the same way.
