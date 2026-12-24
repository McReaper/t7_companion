Detail for **t7kb:assets** (`plugin/skills/assets/SKILL.md`) — decals: which type reads which map, and the four ways one fails without an error. Read the parent skill first.

Contents:

- [Pick the type by the maps the decal has](#pick-the-type-by-the-maps-the-decal-has)
- [A volume decal stops at 60° from its axis](#a-volume-decal-stops-at-60-from-its-axis)
- [`layerSortDecalNames.size() == 0`: the map has decals on models only](#layersortdecalnamessize--0-the-map-has-decals-on-models-only)
- [Treyarch's puddles are squares in Radiant](#treyarchs-puddles-are-squares-in-radiant)
- [A ported decal that draws stripes carried relief only](#a-ported-decal-that-draws-stripes-carried-relief-only)

## Pick the type by the maps the decal has

`materialCategory` is `Decal`; what a type doesn't read is dropped without a word:

| The decal has | `materialType` |
|---|---|
| a colour, its alpha the shape | `lit_decal_diffuse` |
| a colour and a gloss | `lit_decal_diffuse_spec_gloss` |
| a colour and a normal | `lit_decal` (`lit_decal_diffuse_normal` is the lighter one) |
| a colour, a normal, a gloss and an occlusion | `lit_decal_plus` |
| the same and a specular colour | `lit_decal_advanced` |
| a normal and a gloss, no colour | `lit_decal_normal_gloss_reveal`, its shape in `alphaRevealMap` |

The slots are `colorMap`, `normalMap`, `cosinePowerMap` (gloss), `occMap`, `specColorMap`; a `_reveal` in the name adds `alphaRevealMap`, which shapes the decal. `t7kb:gdt_schema` with the type gives its fields (verified in the install's techsetdefs, about 65 decal types).

The order between decals is `layerSortDecal`, from `Debris (top)` down to `Asphalt (bottom)` (`deffiles/material.awi`). A `misc_volume_decal` has its own, `decalLayerSort`.

## A volume decal stops at 60° from its axis

On pipes, crates, rubble and corners, a `misc_volume_decal` is only partly applied, with a sharp, jagged edge. Its shader discards every pixel whose surface, normal map included, turns more than 60° away from the decal's local X axis (read in the compiled shader). No key and no material field changes that. On a port from an engine that projects wider, 281 of 600 decals lost more than a tenth of their area.

Fix: keep volume decals for fairly flat surfaces. To wrap an object, use a mesh with a decal material, or a patch.

## `layerSortDecalNames.size() == 0`: the map has decals on models only

`Material_GetLayerDecalSortNameIndex(<layer>): layerSortDecalNames.size() == 0` at link, once per decal material. The linker looks the layers' names up in the `.d3dbsp`, and cod2map writes there only those that a brush, a patch or a volume decal uses. A map whose decals are all models has none, so the order set in the GDT is probably ignored in game, while Radiant shows it right.

Fix: hide a few small decal patches under the map, one for each `layerSortDecal` in use, in the order of the list in `material.awi`, then a full compile. 143 warnings became 0 (verified at link).

## Treyarch's puddles are squares in Radiant

`lit_decal_normal_gloss_reveal` (`t7_decal_grunge_water_puddle_02`) takes its shape from its reveal map, which Radiant may not apply: it draws the whole quad, a dark mirror with straight edges, plain yellow in fullbright, since its colour is its normal map. Judge these in game. To see the shape in Radiant too, put it in the alpha of `colorMap`, with `lit_decal_diffuse_spec_gloss` (seen on one map).

## A ported decal that draws stripes carried relief only

In other engines a decal can write the normal and the gloss and leave the colour alone. Ported with its colour map, it draws stripes and stains its author never saw. Read the source's blend mode or write masks before porting: one that writes no colour becomes `lit_decal_normal_gloss_reveal`.
