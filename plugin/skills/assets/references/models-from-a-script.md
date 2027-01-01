# A model made by a script: what to check before the game

Referenced from `plugin/skills/assets/SKILL.md`. Read that file first. This is for a model that exists in no game, built by Blender in the background or by code of your own. Writing the `xmodel_export` text is **t7kb:porting-from-engines**', its clips **t7kb:animation**'s. Seen in game or at link on several models, solo.

## Contents

- [Blender in the background says it succeeded when it didn't](#blender-in-the-background-says-it-succeeded-when-it-didnt)
- [A part modelled inside out: Blender draws both sides, the game one](#a-part-modelled-inside-out-blender-draws-both-sides-the-game-one)
- [The link's words for a mesh it can't take](#the-links-words-for-a-mesh-it-cant-take)
- [A metal that looks too smooth up close: count the metres of one image](#a-metal-that-looks-too-smooth-up-close-count-the-metres-of-one-image)
- [A model with no shadow after a copy](#a-model-with-no-shadow-after-a-copy)
- [The order of work that saves the rounds](#the-order-of-work-that-saves-the-rounds)

## Blender in the background says it succeeded when it didn't

```
blender -b --factory-startup --python-exit-code 1 -P make.py -- arguments
```

- **Without `--python-exit-code 1`, a script that raises still ends with exit code 0** (checked with Blender 5.3). The next step then takes the old files, and nothing says so.
- `--factory-startup` keeps the user's add-ons and settings out of the result.
- Its Python has numpy, but neither scipy nor Pillow. Run what needs them outside, and pass the arrays as `.npz`.
- `bmesh.ops.bisect_plane` then `triangle_fill`, on a part made of volumes that cross, makes no face and raises nothing: check the area of the cut.

Blender earns its place for geometry: building, unwrapping, baking. A lid or a lever is animated by a function of the time, written straight to `.xanim_export`.

## A part modelled inside out: Blender draws both sides, the game one

In game one sees the bottom of a bucket **through** its side, and the camera's near plane gets the blame. The ambient occlusion baked on such faces is 0, so the metal also comes out dark and flat. Blender shows nothing wrong, as it draws both sides of a face.

- **In the preview, turn on backface culling** on every material (`material.use_backface_culling = True`).
- **By numbers**: weld the corners by position, split the mesh into connected shapes, and for each closed one take the signed volume, `sum( dot( a, cross( b, c ) ) ) / 6` over its triangles, the corners taken from the shape's middle. Its sign says which way the faces look; get the sign for "outwards" from a cube in your own file format. Skip a shape with more than 12% of its edges on a single face: a sheet has no inside.
- **A small one is a hint, a large one is the fault**: on 60 stock models, 16 closed shapes out of 1,004 look inwards, always one to five small ones in a model, never the whole.

Sheets that should show from both sides take a `nocull` material type (this skill's page on material traps).

## The link's words for a mesh it can't take

- **`Could not load mesh '…'`** on a file that is there, with no reason: one material holds more than 65,534 corners. Weld the corners that are the same, or split the material in two. The other cause is an automatic LOD (this skill's page on LODs).
- **`DROPPED VERTS … Degenerate triangle`**: slivers, as marching cubes make them. No hole shows. A cut that leaves hundreds of them can end on `Could not load mesh`: cut a convex opening with one plane a side, not corner by corner, and throw out the triangles under 0.05 high.
- **`Error:Vertex:Weight too small`**, one line a vertex: bone weights under about 0.01. Drop them and share the rest out again.

To bring a dense mesh down, go step by step, to 60% each time: in one go, the thin plates vanish. Faces no pose shows can go first, but a pose added later shows the holes.

## A metal that looks too smooth up close: count the metres of one image

Divide the area of the surface in metres by its area in UV, and take the square root: that is how many metres one image covers. At 7 m for 4,096 pixels, a pixel is 1.8 mm, and nothing baked in it gives a grain at arm's length. Then a detail map does: `lit_detail_advanced_fullspec` (`Geometry Advanced`) has the fields of `lit_advanced_fullspec` plus `detailMap`, `detailScaleX`, `detailScaleY` and `detailScaleHeight`. `detailScaleX` is those metres divided by the size you want for the tile. Give the tile bumps of several sizes: a fine grain alone is gone at two metres.

A line drawn in a texture needs three pixels of width where the UVs are most stretched, or it comes out dotted in game: work the width out triangle by triangle.

## A model with no shadow after a copy

An xmodel copied from another loses the LOD files that were the donor's, and keeps its `ShadowLOD`. On `Lowest`, which your model doesn't have, the link passes and the model casts no shadow at all; a `BulletCollisionLOD` in the same case stops the link. Set `ShadowLOD` to a LOD you have: `t7kb:gdt_get` warns about it.

To make a variant with other materials and no new export, copy the xmodel and write its `skinOverride`, the old material, a space, the new one, and `\r\n` as plain characters after each pair (seen in game).

## The order of work that saves the rounds

1. **Look at how Treyarch does it**, in the install, before you invent, and again after a first failure.
2. **Preview with the very numbers the game gets**: draw the exported mesh with the exported matrices. A preview with numbers of its own shows another object.
3. **Look from the player's eyes, close up, from two sides**, before you show it.
4. **A new pose reopens the old checks**: removed faces, parts that cross.
5. **Try what wasn't the example**: a pistol where you tuned a rifle.
6. **Keep the source and the licence of each recording or scan beside it.**
