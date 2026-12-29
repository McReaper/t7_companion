---
name: lighting
description: How to light a Black Ops 3 map in Radiant. Use when lighting is flat, washed out, blotchy or too dark, exposure pumps between rooms, probes look dirty or bleed, a ceiling shows hot disks, a light ends on a ring or crosses a wall, sun leaks at a wall's foot or corner, a cookie doesn't show, lights must change with the power, or on `BOUNDING SUN VOLUME DOES NOT SUPPORT ACTIVE LIGHTING STATE`, `N of N probes need raytracing`, `Probe at … out of range` or `Too many shadowing omni lights`. Covers exposure, stops, light shapes, cookies, reflection probes, the sun volume, lighting states, the bake. Distinct from t7kb:atmosphere (fog, visionsets, weather) and t7kb:mapping (geometry, sealing).
---

# Lighting a Black Ops 3 map

**Lighting is exposure first, lights second.** A light's `stops` means nothing until the map's exposure is fixed: the same light reads blown out under one SSI and black under another, and stock SSIs lock theirs anywhere from 0.5 to 13. The bounce is the other half: a surface takes its indirect light and reflections from the reflection probe covering it, baked (official, `Reflection_Probes.pdf`), and a surface no local probe covers falls back to the global probe, which by default floats at the sun volume's centre and sees mostly sky. Look up exact KVPs, defaults and error strings in **t7kb** (`t7kb:search` then `t7kb:get`); Treyarch's own guides are the `docs_modtools` PDFs (`source` `docs`) and Verk's "Lighting Tutorial" parts 1–5 (`source` `video`). Geometry and sealing are **t7kb:mapping**; fog, visionsets and exploders are **t7kb:atmosphere**; the build's light stage is **t7kb:compiling**.

## Lock the exposure in the map's own SSI before placing a light

The template's `volume_sun` uses `default_day`, whose exposure runs from `evmin` 1 to `evmax` 16 (`source_data/ssi.gdt`): auto exposure then re-exposes each room on its own, and no stops value means the same from one room to the next. Copy a stock SSI into the map's own GDT and narrow the range: `t7kb:gdt_edit` with `copy_from` (`default_day`, `mp_sector`…) into `source_data/<map>.gdt`, then `evmin`/`evmax` about a stop apart (`deffiles/ssi.awi` holds `evmin`, `evmax`, `evcmp` and `bounceCount`). Treyarch's rule for MP: exposure always between 8 and 12, an interior about a stop darker than the exterior, light everything relative to that exposure (official, `Multiplayer_Lighting_Workflow.pdf`).

| Stock SSI | evmin–evmax | sun stops | mood |
|---|---|---|---|
| `default_day` | 1–16 | 14 | the template's: unlocked |
| `mp_sector` | 11.5–13 | 13.3 | daylight |
| `default_sunset` | 8–12.5 | 11 | dusk |
| `zm_zod` | 4–6 | −2.5 | night, sun off |
| `zm_factory` | 0.5–3.5 | −2 | night (zm_giant narrows it to 3–3.5 with `evauto`, `evmin`, `evmax` on the worldspawn) |

Then set the `volume_sun`'s `ssi1` (and `ssi`) to it. **A new SSI is unknown to Radiant until `gdtdb /update`**: the 3D view prints `BOUNDING SUN VOLUME DOES NOT SUPPORT ACTIVE LIGHTING STATE` and keeps the old exposure (verified); the build's first pass runs gdtdb, or run `gdtdb.exe /update` from the install's `gdtdb` folder. `bounceCount` 4 to 6: never under 4, and more costs bake time for little (Verk, t7kb 0.30). Two "I changed it and nothing happened" traps (Treyarch's SunSky doc, per the corpus):

- **`ssiN_runtime_override` wins in game, the baked `ssiN` wins in the probes**, unless the `volume_sun`'s `override_reflections` is on (`t7.def.json`): edit the one that's showing.
- **`pitch`, `yaw`, `skyStops` and the bounce part of `stops` change only after a rebake**; a relink alone shows the old sun. `skyRotation` and `skyStops` are fields of the sky *material*, not the SSI (`deffiles/material.awi`, `ssi.awi`).

**The 3D view's `Exposure EV x (y GPU)` line is the meter.** Stuck on `evmax`, the scene is too bright for the range; stuck on `evmin`, too dark; resting inside it, the lights fit (verified).

## Set a light's stops for where its light lands

`stops` is a light's level out to `falloffdistance`; past it the light falls with the square of the distance, so the level at distance *d* is about `stops − 2·log2(d / falloffdistance)` (the key's own description, `bin/t7.def.json`; measured in Radiant within a few percent). A larger `falloffdistance` spreads a light evenly (a well-lit community map's room fills use 30 to 65); `cut_on` starts it further out, past a lamp shade (Verk, t7kb 0.30). **`far_edge` is where the last fade starts, as a share of the way to `radius`: the default 0.95 ends a strong light on a hard ring, 0 fades it all the way** (measured in Radiant; `t7.def.json`: "the transition region for cut-off"). zm_giant lowers it on 450 of its 577 lights, to 0.75, 0.5 or 0.25 mostly (counted in the install); on 600 lights of one map, 0 with a high `falloffdistance` left no ring. Defaults: `stops` 11, `radius` 100, `falloffdistance` 12, `far_edge` 0.95, and **`PRIMARY_NOSHADOWMAP` true: a placed light casts no shadow until it is set to 0** (`t7.def.json`), and lights the room behind a wall too (community, t7kb 0.25).

- **Ceiling lights point down.** An omni a few units under the ceiling burns a disk on it (verified). A `PRIMARY_SPOT` under a fixture model lights the floor and leaves the ceiling to the bounce. **A spot points straight down at `angles` `0 0 0`**, and pitch tilts it from there: Treyarch's ceiling spots carry `360 0 0` (mp_combine) or no `angles` at all (most of zm_giant's), and `90 0 0` lays the cone on its side, streaking the walls and leaving the floor dim (verified in the install and on a real map). Then: `fov_outer` up to 120 (wider draws artifacts: official, `Lighting_Parameters.pdf`), `roundness` 1, and an inner `superellipse` value well under the outer one feathers the cone's edge (`0.2 1 0.2 1`; default `0.75 1.0 0.75 1.0`).
- **Give the light a source.** `p7_light_fixture_led_ceiling_01` (a flat LED panel, 120 stock placements) or `p7_light_metal_recessed_led` (a round downlight); the fixture is the mapper's choice.
- **Fill with `PROBE_ONLY` lights, not more visible ones.** Only the probes see them: they lift the bounce on walls and ceiling with no hot spot anywhere. Treyarch's zm_giant sources hold 155 among their 577 lights, big and low (verified in the install).
- **A neon tube is an omni with a `bulbLength`**: mp_combine's is 28.5 long, `bulbRadius` 2, `angles` `270 0 0` for a vertical one.
- **Judge one light alone**, in an empty map with one key changed, by the edges in the picture and not by an average (**t7kb:mapping**, visual check).

A recipe that baked well in a 112-high office at `evmin` 11.5 / `evmax` 12.5 (verified in Radiant's bake): a spot under each panel every ~320 units, `stops` 16, `falloffdistance` 24, `radius` 260, shadows on; a `PROBE_ONLY` omni at each, 24 units under the ceiling, `stops` 9, `radius` 320, `falloffdistance` 64. The exposure then rests at 11.7. Change the SSI and every number moves with it.

**A light goes through a wall that has one face.** Its shadows are on, and what stands behind the wall is lit all the same: a one-sided wall casts none from its back. Treyarch adds something that only casts: brushes of the material `shadowcaster` (`noDraw`, `nonSolid`; 66 faces in the `Shadow_casters` layer of `zm_giant_light.map`), or, for a detailed shape, a model whose material is of the type `shadowcaster` with `onlyCastShadow` 1, which costs no planes (`mtl_p7_foliage_palm_doum_gobo`, in `model_export/t7_props_technicolor.gdt`).

**A cookie shapes a spot, and can put it out.** The key is `def`, a `light` asset; without one, a spot ends on a hard rim, and a soft disk as a cookie gives the gradient other engines have by default (all measured in Radiant):

- The image is 512 × 512, or the light goes out: `COOKIE LightDef '<name>' doesn't have the correct size (512x512)`.
- It is read as linear: a grey of 128 gives half the light.
- It covers `fov_outer`, and `roundness` 1 crops it to a disk. Its right is the light's local +Y, its top the local −X.
- One added while Radiant runs isn't found until `def` is set to something else and back.
- **Spots with a `def` are limited, all lighting states together**: near 255, the bake can stop on `p->cookieIndex not in [0, 255]`. Copying every lamp for another state is how a map gets there.

## Lights that change with the power or an event are two lights at the same place

A light has no key per lighting state but its on and off, so a lamp that comes on with the power, or turns red for a boss fight, is **two lights at the same place**, each on in its own `lightingstate1` to `lightingstate4` (all four are on by default: switch the original off in the new state).

- **A zombies map starts in `lightingstate2`, before any power**: the script counts from 0, and `zm_usermap::main()` sets 1 (verified in game). A usermap keeps it when the power comes on (The Giant's own script sets 0): call `level util::set_lighting_state( n )` from the map's script, after `main()` for the first state, then at the event.
- **Copy the lights in place, and change `_color` only**, relative to each original: `radius`, `falloffdistance`, `far_edge`, `stops` and `def` were set for the room. Copy the small ones too, and add no light without a fixture. A saturated color clips early, so keep some green and blue in a red.
- **The lamp's glass doesn't follow**: make it a `script_model` and call `SetModel` with the state (verified in game).
- **Give the `volume_sun` an `ssiN` for each state in use**; one bake covers them all, and takes longer.

## Reflection probes are the mapper's: one a room, joined through their blends

**Where a probe goes is a reading of the space, and the mapper's to make**: answer questions about probes with these rules, and place or move one only when the mapper asks for that piece of work.

A `reflection_probe` is a box by default: `size_min` and `size_max` its reach each way from its origin, 72 by default, no radius (`t7.def.json`). It fades out between that inner box and an outer one `blend_mins`/`blend_maxs` further out, default 3 (official, `Reflection_Probes.pdf`). In Radiant, Alt+click snaps the selected probe's side to the face clicked.

- **One probe a room** (a lighter's practice): the main room's larger, the rooms inside it cut out of it with `subtract` children (`target` its `targetname`, `Subtract_Probes.pdf`) or marked `override` to win (`Priority_Probes.pdf`). Neighbouring rooms, and a room and the outside, join where their outer boxes overlap, the inner boxes apart (Verk, t7kb 0.30); a blend past an inner wall reaches the next room's face, so keep it at the wall's thickness or less there.
- **A room off the grid** takes a box turned with `angles`, or a convex multiface probe: `box` 0, each `facePlaneN` `nx ny nz d` relative to the origin, inside where n·p ≥ d, with its `faceBlendN`, up to 24 planes (official, `Multiface_Probes.pdf`).
- **The capture point must see the room.** GI is computed on a grid inside the box (`resolution` 4x, AO `ao_range` 8, `ao_power` and `ao_strength` 1: Treyarch's defaults, `Multiplayer_Lighting_Workflow.pdf`) from rays that must reach the centre of one of the 8 nearest probes (official). Keep the origin out of stairs and counters, and **put no probe in a space nobody reaches**: in a sealed closet the bake prints `ERROR: Probe at x y z out of range. Color … exposure …`, gone once that probe is deleted (verified).
- Leave `evcomp` at 0 (official: its artifacts aren't wanted). Treyarch starts interior probes at a probe brightness of 2 (official, `Multiplayer_Lighting_Workflow.pdf`); Verk warns that raising `brightnessAdjust` splotches the bounce and lowers it only for a space meant to stay dark: reach for lights and `PROBE_ONLY` fills first.

A space no probe covers takes the global probe, which looks worse up close (official, `Lighting_Probe_Workflow.pdf`): every surface a player sees needs one.

## Move the global probe off the sky

The global probe sits at the `volume_sun`'s centre, high over a whole map, unless the `volume_sun` `target`s an entity: give an `info_null` a `targetname` and set the volume's `target` to it, at an average spot inside the play space, neither buried nor high up (official, `Lighting_Probe_Workflow.pdf`). It blends in only outside every local probe's reach (`Reflection_Probes.pdf`); `global_fill_color` tints what of it is occluded.

## Keep the sun out with a sharp sun shadow, walls 8 thick or more, probes and a high bake

Sunlight along a wall's foot or through a corner comes from the lighting's setup. Lower the `volume_sun`'s `shadowSplitDistance` (the sun's shadow map: smaller is sharper): the ZM Mod Level template ships 2000, zm_giant's sun has 900 and the ZM Advanced Level template 750 (verified in the install); community advice runs 700–1000 by the map's size (t7kb discord 0.25). Keep walls 8 thick at least, thicker where the sun still bleeds; give lights their shadows; see that every space has a probe (above); and build the final light `high` (`t7kb:build`'s `light`). A space open to the sky but meant to stay in shade still takes brushes all of `caulk_sun_shadow` over it (zm_giant's light prefab holds 12, 8-unit sheets over roofs among them, verified in the install).

## Count shadowed lights against the worldspawn's slices

The worldspawn's `numSpotShadowSlices` (64) and `numOmniShadowSlices` (24) bound shadowing lights; past them Radiant prints `Too many shadowing spot lights. Shadow for light at x y z is being dropped` and that light then shines through walls (the string is in `radiant_modtools.exe`; zm_giant raises the omni count to 96). The budget isn't a plain count over the map: a map with 70 shadowed spots baked without the warning (verified). The map tools don't edit the worldspawn's keys: ask the mapper to change one in Entity Info.

## See it baked before building it

Bake in Radiant (`t7kb:map_view` `bake`), read the exposure line and the bake's warnings, look from inside each space at the same camera before and after, under real lighting (F8), then build. Radiant's view lights only Radiant: the game reads the `.led` the build's light stage writes (**t7kb:compiling**), and Radiant asks to export one on close, an answer that is the mapper's.

## Don't invent

KVPs, defaults and strings named here are confirmed in the install (`bin/t7.def.json`, `deffiles/ssi.awi`, `source_data/ssi.gdt`, Treyarch's `map_source` prefabs, the Radiant binary) or carry their source. Stops that look right depend on the SSI: give numbers with the exposure they were judged under, and bake before calling a look good.
