Detail for **t7kb:porting-from-engines** (`plugin/skills/porting-from-engines/SKILL.md`) — Unity's side: reading a built game, and what each value becomes in BO3. Read the parent skill first.

Contents:

- [Reading a built game](#reading-a-built-game)
- [Space and size](#space-and-size)
- [Materials](#materials)
- [Lights and fog](#lights-and-fog)
- [Sound](#sound)
- [Particles](#particles)
- [Water](#water)
- [Characters and animations](#characters-and-animations)
- [What that port left unsolved](#what-that-port-left-unsolved)

From one port of a Unity 2022.3 level in gamma colour space. Each line says how it was checked: **game**, **Radiant**, **link**, **files** (read in the source's files), or **applied** (in the port and played, never checked alone).

## Reading a built game

- Scenes are `levelN` and `sharedassetsN.assets`, their ordered list in `globalgamemanagers`. UnityPy reads one scene without loading the whole game when opened with `Environment(path=<Data folder>)`, so that it finds the `.resS` files (files).
- The fields of the game's own scripts (`MonoBehaviour`) have no type tree in a release build: `TypeTreeGeneratorAPI` rebuilds it from the game's assemblies. Without it, door states, decal settings, script-driven lights and sound rooms can't be read (files).
- A light whose intensity is 0 in the scene is often driven by a script: look there before dropping it (files).
- UnityPy gives vertex colours from 0 to 255.
- "ShadowsOnly" renderers are the shadows of one-sided walls: port them as `shadowcaster` models. As brushes, that level's would have cost 664,000 planes, against a limit of 131,072 (Radiant).

## Space and size

| Unity | BO3 |
|---|---|
| position `u`, metres | `(u.z, -u.x, u.y) × 39.37` |
| triangle | its vertices in the same order |
| UV | `v = 1 − v` |
| rotation | `Rz(yaw) · Ry(pitch) · Rx(roll)`, positive pitch looks down |
| `LODGroup` | the same meshes; distance `size / (2 × screenRelativeHeight × tan(fov / 2))`, doubled there, with floors of 500, 1,000 and 1,500 (game) |

## Materials

| Unity | BO3 | Checked |
|---|---|---|
| `_Color` | baked into the colour image, sRGB | applied |
| texture scale and offset | baked into the UVs of each submesh, before the V flip | applied |
| no main texture | a plain image of `_Color` | applied |
| normal map, DXT5nm (X in alpha, Y in green) | rebuild Z, then flip the green | Radiant |
| specular mask | `specColorMap`, never empty on `lit_advanced_fullspec` | Radiant |
| cut-out (`_Cutoff`) | alpha 0 or 1 at that threshold | applied |
| cut-out that looks washed out | `lit_alphatest_advanced`, whose `specColorMap` is a linear mask multiplied by `specColorTint` | applied |
| `_EMISSION` | `lit_emissive`, `colorMap00` = emission × colour | Radiant |
| two-sided cloth | a `nocull` type | applied |

**Layers blended by vertex colour**: no stock model type does it. Keep layer 0 opaque, and add each other layer as a copy of its triangles in `lit_decal`, its weight in the vertex alpha: `w1 / (w0 + w1)` for layer 1, `w2` for layer 2. Drop the triangles under 0.02 (Radiant).

**Projected decals** larger than 60° of turn: a mesh cut to the decal's box over the surfaces it covers, 2 mm off them, gives the source's look, at a price in triangles (Radiant; **t7kb:assets**, decals).

## Lights and fog

| Unity | BO3 | Checked |
|---|---|---|
| intensity `i` | `stops = base + log2(i)`, one base for the whole map | Radiant |
| point light, range `r` | `radius` about `r / 2 × 39.37`, `far_edge` 0: Unity's light is already at 14% at half its range | Radiant |
| spot, candle | the full range | Radiant |
| spot over 120° | 120°, the cookie faded to black at its edge | Radiant |
| fill without shadows | `PROBE_ONLY` and `PRIMARY_NOSHADOWMAP` | Radiant |
| lightmaps | no equivalent: use them as a picture to match | |
| fog of density `D` a metre | `halfdist = ln 2 / D × 39.37`, its colour made linear | applied |

A lamp's own model casts a ring round its bulb: `noCastShadow` 1 on that model.

## Sound

| Unity | BO3 | Checked |
|---|---|---|
| looping source | `script_struct`, `script_label` `looper`, `script_sound` | game |
| random clips | `script_label` `random`, `script_wait_min` and `max`; the clips are variants of one alias | game |
| source along a curve | `script_label` `line_emitter`, one per straight part | not checked |
| audio room | `trigger_multiple`, `targetname` `ambient_package` | game, its reverb not measured |
| max distance | `DistMaxDry`, × 39.37 | game |
| min distance | not copied: `DistMin` at 30% of the range | game |
| volume `v` | `90 + 20 log10(v / 0.6)` dB SPL in 3D, 85 in 2D, then one offset by ear for the whole map | game |

## Particles

The fields themselves: **t7kb:fx-editing**. Measured in Radiant.

| Unity | BO3 |
|---|---|
| start lifetime `a..b`, seconds | `lifeSpanMsec 1000a 1000(b − a)`: a pair is a base and a range |
| emission rate | `spawnLooping` at `1000 / rate`, after the cap: the real rate is the smaller of `rate` and `maxParticles / mean life` |
| start speed | the `velGraph0*` scalar at **2 ×** the speed in inches a second |
| rotation over life | the `rotGraph` scalar at **2 ×** the degrees a second |
| start rotation | `initialRot`, degrees |
| start size × size curve | `sizeGraph0`, the whole width in inches; its curve stops at 1, so the size goes in the scalar |
| gravity modifier `g` | `gravity` at `48.3 g` |
| colour `c`, gamma | `c^2.2` in the curves of `colorGraph` |
| a very dark colour | in the texture: the curve rounds it to 0, and a lit particle then turns into black smoke |
| additive | nothing equal in Radiant; a low alpha (0.25) with the colour raised by 1 / alpha² comes close |
| vertical billboard | a `tail` with `nonUniformScale`, pivot `0 0.5`, its texture turned by 180° |
| random frame of a sheet | the atlas's `startRandom` |
| soft particles, `_InvFade` `k` | `zFeather` about `39.37 / k` |
| `prewarm` | a negative `delay` on the `fx` entity |

Unity's old particle shaders give `2 × tint × vertex colour × texture`; a custom one may use a vertex channel for something else (brightness in red, distortion in green). Read it first.

## Water

A `mesh` patch with a `t7_water_*` material and `contents umbraTarget`, as Treyarch's: reverse its rows when it can't be seen from above (Radiant). Its transparency by depth shows only in game. A Unity water surface can be a renderer with no material, which comes out as BO3's default grid.

## Characters and animations

- **Skeleton**: BO3's own, the bones of the stock zombie body, each on the source joint it replaces, keeping the stock axes turned by the smallest rotation that lines it up with its child. Hit locations, ragdoll and stock anims then find what they expect (game).
- **Clips**: a "Generic" clip holds a streamed part (cubic keys), a dense and a constant one, and names each bone by the CRC32 of its path. Its Euler curves turned X, then Y, then Z there, not Unity's usual order: compare the pose at time 0 with the clip's own prefab.
- **Retarget**: move each BO3 bone by the skinning matrix of the joint it replaces, and the mesh follows the source vertex for vertex. Root motion goes on `tag_origin`; remove an idle's drift.
- **Parts skinned in other poses** (a mask, a vest): bring them all to one pose first.

## What that port left unsolved

Cloth moved by wind, glitching screens, sound portals between rooms, additive blending in game, and the source camera's colour grading.
