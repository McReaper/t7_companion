---
name: shaders
description: How to make a custom Black Ops 3 shader. Use when someone wants a surface no stock material type gives (glowing, pulsing, scrolling, fading with distance, a hologram), asks for a stock shader's HLSL, or when a custom material type or shader edit doesn't show in game. Covers a stock techset copied under a new name, its technique pointed at custom HLSL in `share/raw/shaders_stable`, started from the stock shader `t7kb:shader_decompile` gives, with its material constants, textures, game time and distance. Distinct from t7kb:assets (stock material types, `failed to open source file` on a stock techset) and t7kb:fx-editing (particle effects).
---

# Writing a custom shader for Black Ops 3

A custom shader isn't written from scratch: it is **a stock technique with one source swapped for your HLSL**. Copy a stock techsetdef under a new name, point a technique's pixel (or vertex) shader at a file in `share/raw/shaders_stable`, and start that file from the stock shader decompiled with `t7kb:shader_decompile` — so every name the techset and the engine bind by is already right. Look up techset syntax and stock material types in **t7kb** (`t7kb:search`, `t7kb:gdt_schema` with a `material_type`); the material's GDT side is **t7kb:assets**, building is **t7kb:compiling**, particle effects are **t7kb:fx-editing**.

## The linker compiles your source and keeps the stock shaders from its cache

(Verified on a real build.) The mod tools ship the stock shaders compiled, not their HLSL: `share/assetconvert/shaders/pc/v7` holds ~26,000 files named `<source>_<stage>_main_<hash>` (`techsetdef_unlit.hlsl_ps_main_CJK6…`). For a technique whose source is stock, the linker looks the compiled shader up there by source and `defines`; for a source the cache doesn't have, it compiles the file from `share/raw/shaders_stable` and **adds the result to `v7`**, under a hash of the source's content.

So, in a copied technique:

- **Keep a stock source's `defines` as they are.** The cache holds only the combinations of a stock source and its defines that Treyarch compiled. With any other, the linker compiles the source from `share/raw/shaders_stable`, where stock sources aren't shipped, and fails like **t7kb:assets**' `failed to open source file` (inferred from the cache, not link-tested).
- **Your own source can replace any stage, the vertex shader included** (`vs_main`): the linker compiles it like your pixel shader (seen in game). Its outputs must match what the pixel shader reads, or the link fails with `Pixel shader input '…' doesn't have a corresponding vertex shader output`.
- **Every edit of your source adds a file to `v7`** (`my_shader.hlsl_ps_main_<new hash>`). They are harmless, but when you remove a custom shader, delete its `my_shader.hlsl_*` files there too.
- **A shader-only edit needs a relink, not a compile**: `t7kb:build` with `stages="link"`.

## Start from the stock shader: t7kb:shader_decompile

Call `t7kb:shader_decompile` with the material type you're copying and the stage (`name="emissive_add", stage="ps"`). One stock source compiles to many permutations, most of them the same program; when it compiled to several, **pick the one whose globals are the constants the techset gives** (for `emissive_add`: the program reading `colorTint`) and decompile that one.

The HLSL compiles back to the same shader — t7_dxbc is checked against the game's own shaders by recompiling and running its output — with the names a techset binds by: entry point `ps_main`/`vs_main`, material constants as global variables, the reflected texture and sampler names and registers. It reads at the register level (`r0`, `i0` banks, `asuint`): **leave the decompiled block as it is and add your code after it**, working on its output (`out_SV_TARGET0`). That keeps a known-good baseline: comment your block out and you're back to the stock look.

A shader written from scratch works too (a hand-written one linked): the decompiled one is then the reference for its interface — the inputs the stock vertex shader passes, and the texture, sampler and constant names the techset binds.

## Copy the techset, change only the source

1. **Copy** `share/raw/techsetdefs_stable/<category>/<stock>.techsetdef` to `<category>/my_material_type.techsetdef`. The file name **is** the material type.
2. **In each in-game technique** (the `#else` side of `#if TOOLSGFX == "1"`), change only the pixel shader's `source`: `ps = PixelShader() { source = "my_shader.hlsl" … }`. Keep its `defines` and its bindings (`colorMapSampler = "colorMap"`), and the vertex shader's stock source.
3. **Put the same file in `share/raw/techsetdefs_stable_toolsgfx/`** at the same path: the install keeps a twin of every techsetdef there (verified in the install: 1,153 of 1,154 identical).
4. **Write `share/raw/shaders_stable/my_shader.hlsl`**: the decompiled HLSL, then your code.
5. **The material**: `materialCategory` = the techset's `Globals()` category, `materialType` = the file name. An effect material (category `Effect`) on brushes also needs a `surfaceType`: without one the linker stops on a modal `SANITY CHECK FAILURE` dialog (`surfaceTypeName '<error>' not in surfaceTypeParms array`), which a headless `t7kb:build` waits on (verified on a real link).
6. **Use it** on brushes (built as `wc/<material>`) or a model (`mc/<material>`), never as a bare `material,` zone line (**t7kb:assets**), and build.

APE and Radiant preview the material with the `#if TOOLSGFX` branch, which keeps a stock tools shader (`ToolsGfx/…`): **your HLSL only shows in game** (read in the install's techsetdefs). Check it there with a picture before and after (**t7kb:debugging**, driving the game).

## What your HLSL can read, and how it binds

(Verified in game.)

- **Material constants** — a techset's `Color( "colorTint" )`, `float1( "hdrScale" )` … fill the HLSL **global variable of the same name** (`float3 colorTint;`). Declare them as globals, not in your own cbuffer: the compiler gathers globals into `$Globals`, which the techset fills by name. A constant the techset declares but no global reads is simply unused.
- **Textures and samplers** — the technique line `colorMapSampler = "colorMap"` binds the HLSL resource `colorMapSampler` to the techset's `Texture( "colorMap" )`. Keep the decompiled names and registers.
- **The engine's per-scene constants** — declare only what you read, at its offset:
  ```hlsl
  cbuffer PerSceneConsts : register(b1)
  {
    float4 gameTime : packoffset(c69); // w: seconds — stock shaders scroll with gameTime.w
  }
  ```
  For another constant, decompile a stock shader that reads it: its `PerSceneConsts` declaration gives every name and offset.
- **Distance** — in a pixel shader, `SV_Position.w` is the pixel's view depth: how far in front of the camera it is, in world units. `.xy` is its position on screen.
- **What the vertex shader passes** — the decompiled shader's input parameters match, register for register, what the technique's stock vertex shader writes. Keep them. To read something it doesn't pass (vertex color, normal), pick a stock program whose `inputs` include it.
- **While a model is drawn, `cameraLook`, `cameraSide` and `cameraUp` are zero.** Take the camera's axes out of `viewProjectionMatrix`, normalized: ahead is its fourth column, right its first, up its second. Skinning in your own vertex shader, and the space of the first-person hands' bones: **t7kb:animation**, in its left-hand gesture reference.
- **Your own values from the vertex to the pixel shader** go through a semantic up to `TEXCOORD9`, declared last on both sides. At `TEXCOORD10` the linker stops on a modal `ASSERTION FAILURE` (`unhandled case 37`, `r_material_load_obj.cpp`), which a headless link waits on forever.

## Effects that work this way

(Verified in game: a material that is a cyan, scanlined hologram from afar, turns real cell by cell as the player walks up, and shows an energy wave sweeping it up close.)

- **Pulse**: `color * (1 + 0.25 * sin(gameTime.w * 2))`.
- **Scroll**: sample at `uv + gameTime.w * speed`.
- **Fade or reveal with distance**: `saturate((far - SV_Position.w) / (far - near))` drives a `lerp`.
- **Glitch, dissolve**: a hash of `floor(uv * cells)` against a threshold.

On an additive material (`emissive_add`'s `"add + depth"` state), what you output is added to what's behind it: black is invisible, and brighter adds more light.

## A particle cloud's shader is in `oit`

A pixel shader replaced in the `lit` technique of an `effect_cloud_*` material changes nothing in game: clouds are drawn by the technique `oit` (all seen in game). Replace it there too, under the `#else` of `#if TOOLSGFX == "1"`, keeping the stock blocks it inherits from:

```
ps = PixelShader()  : "ps_lit_blend_oit" { source = "my_ps.hlsl" }
vs = VertexShader() : "vs_lit_oit"       { source = "my_vs.hlsl" }
```

- **The pixel shader writes to `gOit_Pixels` and `gOit_Nodes`**, not to a render target: start from the stock one, decompiled.
- **The vertex shader places the grains**, from `particleCloudVertexBuffer`: `TEXCOORD15 >> 12` is the cloud's number, `TEXCOORD15 & 4095` the grain's. Start from the stock program whose outputs include `COLOR2`. The light is computed after the position, so a moved grain is lit where it ends up.
- **A glowing grain shines in the dark**, because its glow is `hdrScale × max( luminance( COLOR0 ), relHDRExposure.x )`. For dust seen only in the light, output the light alone, above a threshold.

How a cloud behaves, and how many grains a scene takes: **t7kb:fx-editing**.

## Removing a custom shader cleanly

Delete the techsetdef (both copies), the HLSL, its `v7` files and the materials. Then run `gdtdb /rebuild` (the build tool's `gdt_rebuild=true`), not `/update`: `/update` keeps a deleted GDT's assets in its database (verified on the install).

## Don't invent

The stock HLSL sources aren't shipped. Header trees from community packs (LG-RZ's `BlackOps3Shaders`: `code/`, `gfxcore/`, `lib/`) are reconstructions, useful for names but not ground truth. A decompiled stock shader is. Ground a constant's name and offset in a decompiled shader that reads it, and a techset's syntax in the install's own techsetdefs, before writing either.
