Detail for **t7kb:animation** (`plugin/skills/animation/SKILL.md`) — compile an animation with no Maya and no Blender: a script writes the `.xanim_export` text, `export2bin` converts it. Read the parent skill first; `xanim-export-format.md` says what the numbers mean.

Contents:

- [The smallest file that converts](#the-smallest-file-that-converts)
- [A looping anim needs `NUMKEYS`, even `NUMKEYS 0`](#a-looping-anim-needs-numkeys-even-numkeys-0)
- [Take the skeleton from a stock model](#take-the-skeleton-from-a-stock-model)
- [Declare it with two file paths](#declare-it-with-two-file-paths)
- [Put a footstep where the foot lands](#put-a-footstep-where-the-foot-lands)
- [Check the motion before the game](#check-the-motion-before-the-game)

A whole boss came through this way: 14 movement and melee anims, hit reactions, notetracks (verified in game).

## The smallest file that converts

```
ANIMATION
VERSION 4

NUMPARTS 2
PART 0 "tag_origin"
PART 1 "j_mainroot"

FRAMERATE 30
NUMFRAMES 1

FRAME 0
PART 0
OFFSET 0.000000 0.000000 0.000000
X 1.000000 0.000000 0.000000
Y 0.000000 1.000000 0.000000
Z 0.000000 0.000000 1.000000

PART 1
OFFSET 0.000000 0.000000 40.000000
X 1.000000 0.000000 0.000000
Y 0.000000 1.000000 0.000000
Z 0.000000 0.000000 1.000000

NUMKEYS 1
FRAME 0 "footstep_left_large"
```

Offsets and axes are in the animation's own space, for every bone, not relative to its parent. The axes must stay orthonormal: clean them on each frame if they come out of a chain of rotations.

Run `export2bin <name>.xanim_export` from the file's folder, with the bare name. It answers with a `<name>.XANIM_BIN` in capitals: rename it if the GDT says it in lower case. `exportx -f <name>.XANIM_BIN -m export` turns it back into text, notes included: compare the two to check a writer.

## A looping anim needs `NUMKEYS`, even `NUMKEYS 0`

Without that last section, the file converts, and the **link** stops on `End of token file reached prematurely`, for the looping anims only. Write it always. The notes follow it as `FRAME <n> "<name>"`, with no `NOTETRACKS` header: **this is the form `export2bin` accepts**, and CoDMayaTools' own is the one it rejects.

## Take the skeleton from a stock model

`exportx -f <model>.xmodel_bin -m export` gives a stock model's bones with their place in world space, offset and axes: 78 for `c_zom_der_zombie_body1`. Animate those, under the same names, and the hit locations, the ragdoll and the stock anims go on working. `base_character\bo3_base_character.XMODEL_BIN`, the Model File stock zombie anims give, comes out with no bones: use a body.

## Declare it with two file paths

```
"zm_mymod_idle" ( "xanim.gdf" )
{
	"filename" "mymod\\zm_mymod_idle.xanim_bin"
	"model" "base_character\\bo3_base_character.XMODEL_BIN"
	"type" "delta"
	"looping" "0"
}
```

`filename` starts from `xanim_export/` and `model` from `model_export/`; an asset's name in `model` fails the link (verified at link). The skill says which `type` to take.

## Put a footstep where the foot lands

On the frame where the ankle comes down past its lowest point + 0.5 unit, the loop's seam included. On the lowest frames themselves, which are the middle of the stride, the steps come in pairs with a gap between.

## Check the motion before the game

Pose the BO3 model with the anim's own matrices and draw a few frames, beside the source at the same times. A limb on the wrong side or a foot under the floor shows there, with no link.
