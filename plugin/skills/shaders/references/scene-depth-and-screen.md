# Shaders that meet the scene: depth, marks on walls, full-screen passes

Referenced from `plugin/skills/shaders/SKILL.md`. Read that file first. "Seen in game" means on a usermap, solo.

## Contents

- [Read the scene's depth, and decode it](#read-the-scenes-depth-and-decode-it)
- [A transparent surface that enters a wall: fade it](#a-transparent-surface-that-enters-a-wall-fade-it)
- [A mark on a wall: paint the wall, not a card in front of it](#a-mark-on-a-wall-paint-the-wall-not-a-card-in-front-of-it)
- [An opaque surface can only be eaten away](#an-opaque-surface-can-only-be-eaten-away)
- [A hole drawn on a flat face](#a-hole-drawn-on-a-flat-face)
- [A full-screen effect: copy `screen_refract_blur`](#a-full-screen-effect-copy-screen_refract_blur)
- [Tune it out of the game, with the same text](#tune-it-out-of-the-game-with-the-same-text)

## Read the scene's depth, and decode it

A model's own material can read the depth of the opaque scene behind it, with no special `renderFlags`: Treyarch's `specialty/lit_emissive_scroll_transparent_fx_zfeather` does. In the in-game technique's `PixelShader()` block, bind your texture's name to the engine's:

```
sceneDepth = CodeTexture( "floatZSampler" )
```

```hlsl
Texture2D<float4> sceneDepth : register(t29);   // any register the decompiled shader leaves free

float SceneDepth(float2 pixel)                  // inches ahead of the camera, the same measure as SV_Position.w
{
    float z = sceneDepth.Load(int3(int2(pixel), 0)).x;
    z = z >= 0.984375 ? z * 64.0 - 63.0 : z * 1.0158731;
    return rcp(max(z, 1e-8));
}
```

**The stored value is encoded, not a distance**: the last 64th of the range, from `0.984375`, belongs to what the player holds. A mask that compares the raw value with a number of inches covers the whole picture or nothing, and nothing says so: paint the mask on the screen once before you build on it. (The constants: read in the decompiled `specialty/lit_emissive_fx.hlsl` and `postfx/vision_pulse.hlsl`; the result seen in game.)

## A transparent surface that enters a wall: fade it

Smoke, a beam or a hologram is cut by the wall as if by a knife. Multiply its opacity by the room left before the wall: `smoothstep(0, 7, SceneDepth(pos.xy) - pos.w)`, `pos` being `SV_Position`. The 7 is the depth of the fade in inches, so take it from the size of the thing. Some noise added to the difference hides the straight edge.

**Going from an opaque state to a blended one blurs every mask.** What `clip( a - 0.5 )` cut sharply becomes a soft grey rim: tighten it, `smoothstep( 0.38, 0.62, a )`.

## A mark on a wall: paint the wall, not a card in front of it

A flat card an inch off the wall shows as soon as one looks from the side, and sticks out past a corner. Use a box with its faces turned inwards, in the state `premul`, which has no depth test. Each pixel finds the scene's point behind it and paints there:

```hlsl
float3 behind = offPosition * SceneDepth(pos.xy) / pos.w;   // offPosition: the pixel's place from the eye, in the world's axes
```

The mark follows the relief, turns with the corners, and is never drawn on thin air. Take the noise of its edge from that place in the world: noise by the angle round the centre draws a sun with rays.

## An opaque surface can only be eaten away

It writes the depth, so it can neither read it nor fade. Cut it instead: the stock G-buffer pixel shader, decompiled, with a `discard` ahead of everything, and a vertex shader of yours that passes the world position. The shader can't know where the wall is, so the client script tells it: a few `BulletTrace` around the object, the nearest plane as a normal and a distance through `MapShaderConstant`. Compare the distance to that plane with noise, and the edge crumbles.

- **The stock shader compiles to two programs**, with and without `GENERATE_MOTION_VECTOR`: change both, or the cut comes and goes.
- **Ignore what lies far behind the plane**, which is the other side of the wall, and a plane parallel to the object, which would melt it all at once.

## A hole drawn on a flat face

Parallax in the pixel shader gives the hole its depth, and the eye still reads the surface as soon as something stops there or goes in. What settles it is real geometry: a rim a few inches thick, modelled, that hides what goes behind it. A rim painted on the face isn't read as an edge. An object that goes through is cut by its own shader at the plane of the hole, or its end shows on the other side.

The two axes of a face come from `ddx` and `ddy` of its position and of its UVs, with no tangents in the model.

## A full-screen effect: copy `screen_refract_blur`

`2d/screen_refract_blur` is the smallest stock one: one technique, whose vertex shader (`postfx/screen_warp.hlsl`) you keep and whose pixel shader you give another `source`. `frameBuffer = CodeTexture( "resolvedPostSun" )` is the picture; add `floatzTexture = CodeTexture( "floatZSampler" )` for the depth, as `2d/vision_pulse` does. The material is of the category `2d`, which has no prefix: zone it bare, `material,<name>`.

From CSC, `filter::map_material_helper( player, name )` (`filter_shared.csc`), then `SetFilterPassMaterial( player.localClientNum, filterid, 0, filter::mapped_material_id( name ) )`, `SetFilterPassEnabled( …, true )`, and `SetFilterPassConstant` on each frame. Best is to send one value, the time in the scene, and work the rest out from it in the shader: the effect can then be judged out of the game.

- **The picture is HDR light, before the exposure.** Its values go far past 1. A small colour added to it can't be seen: multiply the picture by the colour. A threshold on a difference (`c.b - c.r > 0.1`) makes a hard-edged patch in a bright room and none in a dark one: compare ratios. A darkening tuned on a screenshot does far less here: work on the square root, and give back the square.
- **What moves the picture reads past its edge**, and the last row stretches into streaks: mirror the coordinates, and zoom in by a few percent.
- **Mask the hands where the picture is read**, after the shift, not where it is drawn, or the fingers are cut and leave grain around them.

## Tune it out of the game, with the same text

Write the look as functions in words HLSL and GLSL share, a few `#define` doing the rest (`float3` as `vec3`, `lerp` as `mix`), and draw that same text in an offscreen OpenGL context over a screenshot of the game: a change shows in two seconds, against minutes for a link and a launch. Then compile the HLSL with `D3DCompile` (`d3dcompiler_47.dll`, in Windows): syntax errors come out at once, before any link. What it can't tell is the names and the registers: those are the linker's and the game's.
