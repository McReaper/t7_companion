Detail for **t7kb:mapping** (`plugin/skills/mapping/SKILL.md`) — why a room or its props vanish in game while Radiant shows them, and how to find the model at fault. Read the parent skill first.

Contents:

- [Umbra draws from a map of voxels, not from your walls](#umbra-draws-from-a-map-of-voxels-not-from-your-walls)
- [The three ways a model fools it](#the-three-ways-a-model-fools-it)
- [What must never be an occluder](#what-must-never-be-an-occluder)
- [Umbra's limits are four keys of the worldspawn](#umbras-limits-are-four-keys-of-the-worldspawn)
- [Find the model at fault](#find-the-model-at-fault)

## Umbra draws from a map of voxels, not from your walls

cod2map builds Umbra's database, the *tome*, from every static model and world surface without transparency. Each goes in as an **occluder**, which hides what is behind it, and a target, which is drawn or not. Any voxel that an occluder's triangle touches counts as solid, so a gap smaller than a voxel is filled in (Treyarch's `Umbra.pdf`, in t7kb). The compile says nothing of a mistake: its log only gives `UMBRA smallest_occluder` and `small_hole`.

`"umbra_target_only" "1"` on a `misc_model` keeps it drawn and stops it from hiding anything. Treyarch sets it on about 1,300 models of the maps it ships: gratings, pipes, brackets, chain-link fences, louvres (counted in the install). No Radiant definition lists the key: add it by hand.

## The three ways a model fools it

**A room and what is in it disappear from some positions, replaced by flat grey, its shadows still on the floor.** The room is one closed model (walls, floor and ceiling), and its door is smaller than a voxel: from outside, Umbra sees a solid box. Make the shell a target. Size alone doesn't find every shell (some are 250 units long): go by what the model is, a wall, a room, a corridor, a tunnel, a pit.

**Everything disappears at one precise spot, whichever way.** The camera sees many **backfaces** of occluders close by, and Umbra takes it for the inside of something solid. A pit under a floor does it: once the floor is a target, Umbra sees through it, onto the outside of the pit's walls. Make the pit a target too.

**It goes grey looking one way only, in a room whose shell is already a target.** The same cause, one room further: Umbra looks through this room's wall and meets the back of the next room's one-sided wall. Make that wall a target.

So one rule covers all three: **when a model becomes a target, so must whatever it hid that is now seen from behind**: pits, foundations, the next room's walls. (All three fixed in game on a map made of models.)

## What must never be an occluder

- decals, and materials with transparency or cut-outs: halo cards, puddles, grates, fences;
- sheets with no thickness: a player sees through them from behind, Umbra doesn't;
- a room shell made of a single model.

A room ported from another engine is often one closed mesh: make it a target when you place it.

## Umbra's limits are four keys of the worldspawn

cod2map reads them on the map's worldspawn, and no Radiant definition lists them: add them by hand (names, defaults and meanings read in `bin/cod2map64.exe`).

| Key | Without it | What it does |
| --- | --- | --- |
| `umbraSmallestOccluder` | 72 | a surface smaller than this hides nothing |
| `umbraSmallestHole` | 4 | a gap smaller than this counts as solid |
| `umbraBackfaceLimit` | 50 | the percentage of backfaces past which a spot counts as inside something solid |
| `umbraObjectGroupCost` | 0 | groups surfaces: faster in game, less hidden |

Treyarch sets the first two, 48 and 7, on mp_combine and mp_sector. The compile's log confirms those two (`UMBRA smallest_occluder=… small_hole=…`), not the third.

**`umbraBackfaceLimit` is the limit a room that goes grey from one spot has passed.** `"umbraBackfaceLimit" "100"` cures every such spot at once, where the search below finds them model by model: inside a shell of outward-facing patches, three walls gone at 50 are back at 100, seen from the same place (verified in game; what it costs a large map in frame rate isn't measured, so compare there). `t7kb:map_edit` doesn't touch the worldspawn: the mapper adds the key in Radiant, then a full compile and a link. It does nothing for a shell whose door is taken for a wall.

## Find the model at fault

1. Stand at the spot and type `viewpos`: the position goes to `console_mp.log`.
2. In the devgui, `Umbra > Filter > Show Occluders`, then `Debug Display`, draws what Umbra takes for a wall (`Umbra.pdf`).
3. Reading the map's sources instead, look for the models without `umbra_target_only` within about 160 units of the camera that show it their back. Don't go by bounding boxes: on a real map they blamed the wrong models, at the price of a full build. Rays do it: cast about 600 from the camera over the sphere, at the occluders' triangles only, and the model whose backfaces take 3% of them or more is the one. Make it a target and cast again, since what it hid may now show its back (verified in game; the script is in issue #198 of McReaper/t7_companion).
4. When no model can be blamed, draw a brush of `umbra_high_lod` around the spot: smaller voxels there. Treyarch does it on zm_giant, mp_combine and mp_sector.

Then a full compile and a link: the tome is written by the compile.
