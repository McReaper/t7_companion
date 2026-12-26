# A left-hand gesture, with or without the gun

Referenced from `plugin/skills/animation/SKILL.md` — read that file first; the techset copy, the relink and what an HLSL source can read are **t7kb:shaders**'. Everything below was seen in game on a usermap, with Treyarch's four `c_zom_der_*_viewhands` (a thumb tossing a coin, at 65 and 120 of field of view), unless tagged otherwise.

## The gun may go away: a weapon, as a perk's bottle is

Copy a perk bottle's weapon, put the gesture in its `raiseAnim` (and `raiseTime` to the clip's length), then `GiveWeapon`, `SwitchToWeapon`, `TakeWeapon` as `_zm_perks.gsc` does. Two traps, neither with an error:

- **Keep the bottle's `_ads_` anims.** The game always blends them in, and they alone place the viewmodel, by `tag_torso`. Replaced with a whole pose, they drag the hand some ten units down and aside.
- **The held object follows `tag_weapon_right` before `tag_weapon`**: animate both, or it leaves with the right arm.

## The gun stays usable: the hands' vertex shader takes the left arm over

The other ways fail: `HidePart` on the player says nothing and changes nothing in first person, in CSC it stops on `HidePart: Only works on fake entities`, `LinkToCamera` isn't in the release game (community), and an arm drawn as a client `script_model` trails the camera while the real one stays on the gun (community).

1. **The hands' materials, with your vertex shader.** Point the `gbuffer` technique (`lit` for a `lit_transparent` one, the hair and threads) of a copied techset at your source. The shipped hands keep their model: only their `material,mc/<name>` is replaced, so zone it and comment its line out of the assetlist (**t7kb:compiling**). The model's own material names are in its `.xmodel_export`.
2. **Skin as Treyarch does when there is no gesture**: decompile the skinned program (inputs `BLENDWEIGHT0`, `BLENDINDICES0`) and keep those inputs under `#if USE_GPU_SKIN`, since the linker compiles your source for the rigid case too.
3. **The gesture is a table in the source**: for each frame and each bone, `pose × inverse(bind)`, as a quaternion and a place in the eye's axes, in a `static const float4` array. It holds 4,096 rows: 30 bones over 62 steps fit. `BLENDINDICES0` numbers the bones as the model's export lists them, and on these models the left arm is `POSITION0.y > 0`.
4. **The frame comes from script**: a `toplayer` clientfield starts a client loop that calls `self MapShaderConstant( localClientNum, 0, "scriptVector7", frame, away, 0, 1 )` on the local player each frame. It reaches the hands.
5. **Leave and come back out of sight**: push the gun's own left arm down out of the picture, switch to the table there, and back the same way. No blend is needed.
6. **A gun in each hand** (`weapon.isDualWield`) has no free hand: use the weapon way.

## What goes wrong, with no error

- **The arm is nowhere, though the table is right.** The hands' bone matrices go to the world's directions about the eye (`worldMatrix` is 0, `eyeOffset` is zero in that pass), so a pose left in the eye's axes lands beside the player. Turn it into the world's.
- **Turned by `tag_view`'s matrix, it is still nowhere**: the game computes only the bones that carry vertices, and leaves the others at zero.
- **Turned by `cameraLook`, `cameraSide` and `cameraUp`, too**: those constants are zero while models are drawn. Take the axes out of `viewProjectionMatrix`, which is filled: ahead is its fourth column, right its first, up its second, each normalized.
- **The hand shrinks as the player's field of view grows**: the hands' lens follows it. For one framing at any setting, divide the pose's left and up by `tan(half the height you want) × length(the second column)`.
- **A fast finger melts for a frame**: between two frames 90° apart, blending two bones' matrices collapses the skin. Cut that stretch of the table finer.
- **The held object never shows on the hand.** Any model but the hands and the gun is drawn behind them, whatever its depth: the last 64th of the depth range is theirs. Draw the object as a client `script_model` whose vertex shader places it by the same axes, at the near end of the depth (it runs from 1, near, to 0), and have the hands' pixel shader `discard` where the object is nearer than the hand.

## See the numbers instead of guessing

Two tests settled the above, and either takes one link:

- **Draw each vertex in a screen cell of its first bone index**, and compare with the same picture made from the export: it shows whether the numbering is what you think.
- **Print the constants on screen**: pass them as `nointerpolation` outputs, spread the mesh over the screen by its UVs, and draw digits in the pixel shader.
