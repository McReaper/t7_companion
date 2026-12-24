Detail for **t7kb:mapping** (`plugin/skills/mapping/SKILL.md`) — what to put under players, round models and over stairs so that everything stops where it should and sounds right. Read the parent skill first.

Contents:

- [Pick a clip by what must stop on it, and what it sounds like](#pick-a-clip-by-what-must-stop-on-it-and-what-it-sounds-like)
- [A floor made of clip takes `<surface>_clip`, not `clip`](#a-floor-made-of-clip-takes-surface_clip-not-clip)
- [Models: a collmap, a crude brush, or Generate Clip](#models-a-collmap-a-crude-brush-or-generate-clip)
- [Caulk hides a face, it doesn't open the way](#caulk-hides-a-face-it-doesnt-open-the-way)
- [Stairs: weapon clip on the steps, a ramp under the feet](#stairs-weapon-clip-on-the-steps-a-ramp-under-the-feet)

## Pick a clip by what must stop on it, and what it sounds like

| Material | Players | AI | Ragdolls, dropped items | Surface |
|---|---|---|---|---|
| `<surface>_clip` (`concrete_`, `metal_`, `wood_`, `dirt_`, `rock_`, `brick_`, `carpet_`, `grass_`…) | stop | stop | stop | its own |
| `clip_full`, `clip_nosight` | stop | stop | stop | none |
| `clip` | stop | stop | **fall through** | none |
| `clip_player` | stop | pass | fall through | none |
| `<surface>_clip_player` (`brick_`, `concrete_`, `foliage_`, `metal_`, `rock_`, `wood_`) | stop | pass, once the navmesh knows it (below) | fall through | its own |
| `clip_ai` | pass | stop | fall through | none |
| `clip_physics` | pass | pass | stop | none |
| `clip_weapon`, `clip_missile`, `clip_vehicle` | pass | pass | fall through | none: each stops only what its name says |

These are the flags `playerClip`, `aiClip`, `itemClip` and `surfaceType` of `art_assets/t6_legacy/texture_assets/clip.gdt` (verified in the install). Four don't follow their name: `glass_clip` lets items through, and `foliage_clip`, `clip_water` and `clip_water_shallow` stop nobody.

**The search trap**: the ones with a surface are named `<surface>_clip`, so a search for `clip_*` finds none of them.

**A player clip with a surface shuts the AI's way until you declare it.** The navmesh ignores clips by name, and only `clip_player` is on its list: **t7kb:zombies-ai** has the line to add.

## A floor made of clip takes `<surface>_clip`, not `clip`

Where the visible floor is a model and a brush does the colliding, plain `clip` holds the player up and hides two faults: footsteps and impacts are silent, for it has no surface, and dead zombies, dropped weapons and power-ups sink through, for it has no `itemClip`. Retexture the floor's brushes with the clip of its surface (`concrete_clip`, `metal_clip_catwalk`, `wood_clip`…), then a full compile and a link; no light bake, since clips draw nothing (verified in game).

To check from a script what a floor answers, read `PhysicsTraceEx( start, end, mins, maxs, ignore )[ "surfacetype" ]`. `GroundType`, which the API reference lists, doesn't resolve in the shipped game: calling it stops the map at load (verified in game).

## Models: a collmap, a crude brush, or Generate Clip

A model has no collision unless its xmodel carries a **collmap** (assigned in APE, baked in through `use_collmap`): then the placed model collides on its own and needs no hand clip. Otherwise, block movement with a clip brush around it, which needn't match its shape: one tall, long brush over a car or a barrel is enough. For a tighter fit, Radiant's Generate Clip builds a hull on the model's silhouette, but on a very detailed model it can give so many faces that the compile fails: fall back to a crude brush.

**Don't clip a `dyn_model`.** Its collision and physics come from the model and its `physpreset`; a clip brush round it fights the entity.

## Caulk hides a face, it doesn't open the way

Caulk is a *non-drawing* face, not a non-colliding one: a caulked brush still blocks the player (community-confirmed: a caulk doorway with colliding patches blocked the player until the patches were weapon clip). Use caulk to cut rendering and clip to shape collision, neither for the other.

A face's material is also what it collides as, so **never caulk a clip brush's hidden faces**: one caulk face makes a `clip_player` brush solid to the AI too, and the navmesh, which goes straight through `clip_player`, stops at it (verified on a real build, the navmesh read back).

## Stairs: weapon clip on the steps, a ramp under the feet

`Make Weapon Clip` on the visible steps keeps their bullet collision and drops the player's; a smooth ramp over them carries the feet, so players glide up instead of catching on each step. Give the ramp `metal_clip` or `concrete_clip`, as zm_giant's stairs: `clip` makes its steps silent, and a `<surface>_clip_player` shuts the zombies' way.
