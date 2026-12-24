Detail for **t7kb:fx-editing** (`plugin/skills/fx-editing/SKILL.md`) — what each `.efx` field does to a particle, and how to measure one. Read the parent skill first.

Contents:

- [What each field does](#what-each-field-does)
- [How to measure a field in Radiant](#how-to-measure-a-field-in-radiant)

## What each field does

A graph is a scalar and curves over the particle's life, time running from 0 to 1. Pairs named `base range` draw evenly between `base` and `base + range`. All measured in Radiant, one generated effect per field, read pixel by pixel.

| Field | Rule |
|---|---|
| `rotGraph` | a speed: the angle is ½ × scalar × the curve's integral over the life, in degrees and seconds |
| `velGraph0*`, `velGraph1*` | also half the integral: a scalar of 64 moves at 32 units/s. `useRandVel0`, `useBackCompatVel` and `runRelTo*` don't change that |
| `gravity` | a percentage of 800 units/s², without the half |
| `colorGraph`, `alphaGraph` | **their scalar is ignored**: put the values in the curves. Colour is linear, on 8 bits: under 1/255 it is 0 |
| `sizeGraph0` | the whole width in inches, not a radius. The curve is capped at 1, so the size goes in the scalar |
| `sizeGraph1` | the height, only with `nonUniformScale` |
| `scaleGraph` | nothing on a sprite or a tail; on a cloud, half the side of the box its grains fill |
| `tail` | aligned with its speed; `billboardPivot` `0 0`, `0 0.5` and `0 1` put the particle at its head, centre and back |
| `useWorldUp` | doesn't make a vertical billboard |
| `zFeather` | a soft fade over that many inches where the sprite meets a surface |

Two materials: `effect_lit_emissive_blend` gives alpha² × colour × `scaleRGB`, the texture's alpha counted once; `effect_lit_emissive_add` looks the same in Radiant, where overlapping particles don't add up (not checked in game).

A negative `delay` on the `fx` entity runs the effect before it is seen, so smoke or dust is already there when the player arrives.

## How to measure a field in Radiant

Two sprites on black, the same texture with an arrow on it, one field changed on one of them. For the rotation: life 4 s, `rotGraph 90` with a flat curve at 1. After 4 s it has turned by 180°, the other by 0. Four things spoil the reading:

- Without a `volume_sun`, Radiant has no fixed exposure and every emissive saturates.
- The playback stops after a while: `Fx/Retrigger FX` before each capture.
- An `.efx` missing when the map loaded stays "not found": give it another name.
- A material copied from a stock one keeps its `alphaRevealMap`.
