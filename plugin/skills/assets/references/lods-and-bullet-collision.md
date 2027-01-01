# LODs and bullet collision: what a copied xmodel entry gets wrong

Referenced from `plugin/skills/assets/SKILL.md` — read that file first. Radiant always draws LOD0, so a wrong LOD shows only in game, or as a link error that names the donor.

## The donor's LOD files are its own meshes

`mediumLod`, `lowLod`, `lowestLod` and `lod4File` to `lod7File` of a copied entry still point at the donor's meshes, so your model links with another model's lower LODs. Symptom: `Part 'tag_animate' in lower lod '<donor>' doesn't have the same name as part 'tag_body' in higher lod '<yours>'` (verified porting a BO2 vehicle). Blank every LOD path you don't supply; `t7kb:gdt_edit` does it on `copy_from`.

## The donor's automatic LODs close your openings

- **Symptom, in game only**: an arch filled by a diagonal triangle, holes, smeared textures, from some distance on.
- **Cause**: a stock prop's entry turns on up to 7 automatic LODs (`autogenMediumLod` … `autogenLod7`, down to 1% of the faces). The linker makes them by thinning the mesh out, which a solid prop survives and a whole room or an open frame doesn't.
- **Fix**: set the `autogen*Lod` fields to 0 on scenery that comes from elsewhere. Check it with LOD0 alone, then add the source's own LODs.

**They can also stop the model from linking**, behind a message about the file:

```
Could not load mesh '….xmodel_bin' for xmodel '…'
bad static model '…' at (x y z), using default_static_model
```

The file exists and converts fine. The reason is only in Radiant's console: `XModel '…' failed. Auto LOD failed for face count 16. Produced out of bounds vertex.` (seen on a ported scene). Few faces isn't the fault by itself, since most stock props with automatic LODs go under 64 faces and link: the thinning moved a vertex out of the model's bounds. Turn that LOD off, or raise its `Percent`.

## `BulletCollisionLOD` and `ShadowLOD` name a LOD you have

An inherited `Low` on a model with only LOD0 gives `Lod 'Low' does not exist in model '<name>', but it is set as the bullet collision`. **A `ShadowLOD` in the same case stops nothing**: the link passes and the model casts no shadow (seen in game with `Lowest` on a model with LOD0 alone).

## A mesh made for collision goes in `BulletCollisionFile`, never in a LOD slot

The linker's bad bulletmeshes are models with many small collision triangles: `<map>_bulletreport.csv` gives each one's count and average face area. The cure is a simpler mesh for bullets.

- **Trap**: put that mesh in a free LOD slot, at a distance nobody reaches, with `BulletCollisionLOD` pointing at it. The link is happy, but the player's Mesh Quality setting drops a model's first LODs at any distance, so the game draws the crude mesh at arm's length (seen on a ported scene; a mapper reports LOD3 drawn up close until Mesh Quality went from Medium to High, t7kb 0.25).
- **Treyarch's way**: `BulletCollisionLOD` `Custom`, and the mesh in `BulletCollisionFile`, as `p7_nc_sin_bs_02` does with its `_col` file. It takes no LOD slot.

`t7kb:gdt_check` warns when the slot `BulletCollisionLOD` names has under a tenth of the faces of the LOD before it.

## A LOD1 far poorer than LOD0 can show up close

A corpse of 27,609 faces with a LOD1 of 912 showed its LOD1 at point-blank range; neither the LOD distances nor `dropLOD` `High` prevented it, and only removing the LOD1 did (one case; Mesh Quality is the likely cause, not proven). Working rule: no LOD1 under a quarter of LOD0's faces.

## Animated props often fail the LOD bounds check

`XModel '<name>' failed. Bounding box of all LODs 2.17 times base mesh` on ripped `*_anim_*` props: their exported bounds don't match what the linker expects. Substituting an already-ported equivalent unblocks the build while you sort the source model out.
