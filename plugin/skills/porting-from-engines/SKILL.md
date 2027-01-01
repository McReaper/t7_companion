---
name: porting-from-engines
description: How to port a scene, prop or character from Unity or Unreal into Black Ops 3. Use when porting a Unity or Unreal map or asset, when a converted model is inside out or its text mirrored, relief looks inverted, floors turn into mirrors, a prop comes out white, an invisible wall blocks a doorway after a port, or on `Vertex normal is 0`. Covers reading it with UnityPy or AssetRipper, axes and triangle order, writing an `xmodel_export` from a script, baking tints and scale, normal maps, colliders to clip, its lights, sounds and particles. Distinct from t7kb:porting-from-cods (another Call of Duty) and t7kb:assets (APE, GDT, materials in BO3).
---

# Porting from another engine

**A scene from another engine is data to convert, not files to import**: no BO3 tool reads it, so scripts read the source, change its space, and write what the mod tools take: `xmodel_export` text, images, GDTs, `.map` prefabs, sound aliases. Each conversion rule that is wrong gives a map that builds and looks nearly right. Unity's tables are in `references/unity.md`; the rules here come from one Unity level (about 19,000 props, 600 lights, one boss) and **nothing here was verified on Unreal**: its axes, units and materials differ, so measure them on one prop first.

## Port one prop to the end before the scene

Pick a prop with **readable text** on it, not symmetrical, with a normal map. Convert it, place it beside its picture in the source, and check in this order: it stands the right way up, at the right size (a `defaultactor` beside it), its text reads, its relief isn't inverted, its colour matches. The text is what tells a mirrored model from a turned one. Then a room, then the level.

1. **Look for how Treyarch does it before inventing a conversion.** Water, blended layers, doors and clips with a surface were each invented on that port, then found in stock files (**t7kb:mapping**, **t7kb:assets**).
2. **Compare at the source's own camera**, side by side, in Radiant and in game (**t7kb:mapping**, visual check).
3. **End every check with a list of places to look at**, not a statistic: a blocked door had been "a 78% outlier" for a day.
4. **Keep generated and hand-made files apart**: one prefab per theme, GDTs of their own, and a generator that never writes the mapper's `.map`.

## The model is inside out, or its text is mirrored

BO3 is right-handed, Z up, in inches. Coming from a left-handed engine, the change of axes is a mirror, and a mirror reverses which side a triangle faces. **A front face is clockwise seen from the front**, as in DirectX (checked on 3,920 triangles of 25 stock models, with none the other way). So:

- From Unity, keep the vertex order as it is: the mirror and the two conventions cancel out.
- From another source, take one triangle: the normal of the right-hand rule must point **away** from the vertex normals.

Wrong, the inside of the model shows and its text is mirrored, while everything stands in the right place.

## A script can write the model: no Maya, no Blender

`export2bin` takes a static `xmodel_export` of one bone (converted here from a file written by hand, then read back with `exportx`; whole levels seen in game). One triangle:

```
MODEL
VERSION 6
NUMBONES 1
BONE 0 -1 "tag_origin"
BONE 0
OFFSET 0 0 0
SCALE 1 1 1
X 1 0 0
Y 0 1 0
Z 0 0 1
NUMVERTS 3
VERT 0
OFFSET 0 0 0
BONES 1
BONE 0 1
…
NUMFACES 1
TRI 0 0 0 0
VERT 0
NORMAL 0 -1 0
COLOR 1 1 1 1
UV 1 0 1
…
NUMOBJECTS 1
OBJECT 0 "quad"
NUMMATERIALS 1
MATERIAL 0 "my_material" "Phong" "my_material"
```

The material goes on with twelve fixed lines (`COLOR` to `PHONG`): copy them from a stock model unpacked with `exportx -f <model>.xmodel_bin -m export`. Over 65,535 vertices, write `NUMVERTS32` and `VERT32`.

- **`Vertex normal is 0`, then `Failed loading xmodel file`** (Radiant; `export2bin` says nothing): two back-to-back faces share their vertices, and their normals average to nothing. Give each face its own vertices, moved apart by 0.05.
- **A `misc_model` has one scale**, `modelscale`, uniform and 0.1 at least (`t7.def.json`). Bake a scale per axis, a mirrored or a tiny one into a variant of the mesh; normals take the inverse scale. About a third of one area's props needed it.
- **Port the source's own LODs**, never a donor's automatic ones, which close arches with one triangle in game while Radiant looks fine (**t7kb:assets**).
- **Radiant holds the files it shows**: a converter run with the map open must try a locked `.xmodel_bin` again (`WinError 32`), and index the GDT before a model names a new material, or it draws `Can't find material … in gdtDB`.

An animated one, bones and anims included: **t7kb:animation** (compile without Maya); a boss's behaviour: **t7kb:zombies-ai**.

## What a material keeps in its properties, BO3 wants in its images

Take them in this order, since each one hides the next:

- **Tint**: bake it into the colour image. **A prop with no colour map comes out white**: give it a plain image of its tint.
- **Tiling and offset**: bake them into the UVs, for each part of the mesh.
- **Cut-out threshold**: make the alpha 0 or 1 at the source's own threshold; BO3's test is another.
- **Inverted relief** (dents instead of bumps): BO3's normal maps are Y−, as DirectX (50 of 60 stock maps measured, and domes baked in Radiant). A Y+ one, Unity's and OpenGL's, needs its **green channel flipped**.
- **Floors like mirrors**: a `lit_advanced_fullspec` with no `specColorMap` takes `$specular`. Without a map of its own, give it a plain sRGB grey of 56, about 4%.
- **Green or purple walls**: vertex colours that were blend weights in the source, which BO3 multiplies with the texture. Write white, unless the source's shader really tints with them.

Decals that change only the relief, or wrap an object, have their own traps (**t7kb:assets**, decals).

## Colliders block doors once they become clip

- **A one-sided collider has a back in BO3.** A room's mesh collider often keeps a flat piece across an opening, harmless in the source; as a brush it is a wall. Look for thin blocks the size of an opening, on a floor, far from anything drawn.
- **A room's shell isn't an object**: its faces look inwards, its signed volume has the other sign, and its hull fills the room. Make a slab behind each triangle.
- **A hull only suits a squat piece.** One of a wall with a door in it closes the door: no hull for a piece taller than its smallest width.
- **An upright box around a turned object** blocked 1,245 passages on that port: use a box turned with it.
- **`Brush plane with no normal`**: snap the vertices to a quarter unit before the hull, and take the three points farthest apart on each face. Boxes snapped to a 4-unit grid share their planes, which counts against the map's 131,072: `t7kb:map_check` on the generated `.map` says how many, and which brush won't compile.
- **Take the surface from the source's own data** (physics materials, ballistic colliders), not from the names; a floor of clip needs `<surface>_clip`, or steps on it are silent (**t7kb:mapping**, collision).

At the end, check that every floor players reach has clip under it, and that a group of zombies fits the doors (**t7kb:zombies-ai**, navmesh).

## Light, sound and effects: port the numbers, then judge by eye and ear

The tables are in `references/unity.md`. The five that surprise:

- **A Unity spot has a soft disk by default, BO3's a hard cone**: give it a cookie of that disk, 512 × 512 (**t7kb:lighting**).
- **Light comes through one-sided walls**, which the source shadowed with separate, invisible meshes. Port those as models with a `shadowcaster` material.
- **A prop you took out leaves its shadow**, though its model and its clip are gone: such a mesh often holds the shadows of a whole room in one piece. Take out of it the triangles inside the prop's bounding box, then build again (seen in game: 12 triangles out of 14,127).
- **Don't copy a sound's minimum distance**: `DistMin` is the radius of full volume (**t7kb:atmosphere**).
- **Port a particle system from its shader and its curves, not from its look** (**t7kb:fx-editing**, `rotGraph` and `velGraph` count half).

## Don't invent

Every number here comes from one port or from a stock file. A field's meaning in another engine is that engine's: read its documentation or its shader. Before a rule goes over a whole level, test it on one object with a witness beside it.
