# Your own vertex shader, the values it reads, and the shadow

Referenced from `plugin/skills/shaders/SKILL.md`. Read that file first. "Seen in game" means on a usermap, solo. All of it gives no error at the link unless a line says so.

## Contents

- [The surface is in place, but black: the outputs don't fall where the pixel shader reads](#the-surface-is-in-place-but-black-the-outputs-dont-fall-where-the-pixel-shader-reads)
- [The model is drawn at the map's origin](#the-model-is-drawn-at-the-maps-origin)
- [Script values, and the constant set 0](#script-values-and-the-constant-set-0)
- [Don't carry data in the UVs](#dont-carry-data-in-the-uvs)
- [Bend or move a lit model](#bend-or-move-a-lit-model)
- [A custom material casts no shadow, or too much of one](#a-custom-material-casts-no-shadow-or-too-much-of-one)
- [Ask a shader a question](#ask-a-shader-a-question)

## The surface is in place, but black: the outputs don't fall where the pixel shader reads

The linker pairs the outputs of the vertex shader and the inputs of the pixel shader by name; the card pairs them by register. One output the pixel shader doesn't declare moves every one after it, which then reads another's value: a wrong instance number, script constants at 0, a black surface. The stock vertex shader you decompiled may be the variant of another pass, with such an output more.

**Write out exactly what the pixel shader declares, in the same order and with the same types, and add your own after all of them on both sides** (seen in game). To check without the game, read the `OSGN` block of the compiled vertex shader and the `ISGN` block of the pixel shader, in `share/assetconvert/shaders/pc/v7`: each gives a name, a register and a mask.

## The model is drawn at the map's origin

A `script_model` made in CSC, with one bone, keeps its place in `boneMatrixBuffer[boneArrayIndex]`, and its `worldMatrix` is 0. Apply the bone if there is one, then `worldMatrix` if it isn't 0, then take `eyeOffset` away. `mc/` materials are always compiled with `USE_GPU_SKIN`.

## Script values, and the constant set 0

`MapShaderConstant( localClientNum, 0, "scriptVector0", x, y, z, w )` from CSC fills the `scriptVector0` to `scriptVector7` a shader finds in `shaderConstantSetBuffer`, at the index `shaderConstantSet` of its instance.

- **Index 0 is a valid set**: it is the local player's, for what they hold. A test `!= 0` before reading drops the values there.
- **Called on a player, it reaches the gun in the view and the world gun too**, if both models have the material. The other players' guns need the state sent to each client, by an `allplayers` clientfield (not tried with two players).
- **The pattern must turn with the object?** A pattern worked out from the place in the world slides over an object that turns. Send the object's axes, and read the place in them.

## Don't carry data in the UVs

To tell the shader which part of the model it draws, a range of UVs looks handy, and breaks. On an `animated` model, UVs between 6.5 and 7.5 reached the vertex shader between 0 and 1. On a `rigid` one, UVs near 10 came through, until an unrelated change of shape moved them too. What holds is the vertex colour: three channels at 0 or 1 tell eight kinds of surface apart, whatever the gamma, and the alpha carries a size. Keep the UVs between 0 and 1, and scale them in the shader.

## Bend or move a lit model

Give your vertex shader to the `gbuffer` and `lit` techniques of a copied `lit_advanced_fullspec`, and the model bends while the rest of the stock material, its lighting included, stays (seen in game on a client `script_model`).

- **Cut large faces first**, always in the middle of their longest side, so that neighbours still touch: a face bends only at its vertices.
- **Something that flows or falls reads better from the vertex shader than from bones.** A loop of bone animation shows at once. Give each ring of a tube the time since it left, have the shader place it on its fall (`p + v*t - g*t*t/2`), and let the script say two things only: since when it runs, and since when it is cut.
- **A liquid's surface takes few, wide triangles and a computed normal.** Bone weights are rounded to a 255th: on narrow triangles each facet stretches its UVs a little differently, and a normal from `ddx`/`ddy` draws a star in the reflection.

## A custom material casts no shadow, or too much of one

- **No shadow**: the material type has no `build shadowmap depth` technique. Inherit the stock one, `Technique( "build shadowmap depth" ) : "build shadowmap depth base"`, and `"build shadowmap depth layered"` in the same way (from `include/shadowmap_technique_base.techsetdef`, which it must `#include`), as the stock lit types do: it draws the whole model.
- **The shadow of what the pixel shader has cut away**: the shadow pass has its own programs. Give both techniques your source, with `state = "buildShadowmap"`: a vertex shader that skins and projects by `viewProjectionMatrix`, `eyeOffset` being the light's place in that pass, and a pixel shader that does nothing but the same `discard`. For a transparent type, the flags are `renderFlags = "lit transparent shadow"`.
- **A `scriptVector` read 0 in that pass** (measured on one dead zombie whose model had been swapped), while stock `lit_alphatest_reveal_script` reads `scriptVector0` there, so it must arrive in some cases. A material constant does arrive: when the value doesn't come, use one material per step.

Changing the material of a whole AI, and why its shadow doesn't follow: **t7kb:zombies-ai**.

## Ask a shader a question

A shader can't print. Give each question its own part of the model, several in one build: the legs disappear if the time is 0, the head if the `discard` runs. For a number, draw bands of plain colours and read the picture.
