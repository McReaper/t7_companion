---
name: fx-editing
description: How to build, edit and play a Black Ops 3 particle effect (`.efx`) in Radiant's FX Editor. Use when a sprite or model won't spin or spins jerkily, particles flicker or vanish when there are many, an effect's texture is stretched, cut or discolored, the link says `type mismatch`, `Can't find material` or `Unknown editor elem`, a prop or rotor must spin without a script, or an effect goes on a vehicle or tag. Covers sprite and model elements, rotation, particle clouds, the Effect material it needs, PlayFXOnTag, zoning, porting an effect from an older CoD. Distinct from t7kb:atmosphere (placing existing effects, weather and fog for mood) and t7kb:shaders (custom HLSL).
---

# Editing and playing BO3 FX (.efx)

BO3 effects are **`.efx` files in the `iwfx` text format** (header `iwfx 2` or `iwfx 3`), authored in **Radiant's FX Editor**. They are **not JSON** — that's a common confusion because *scriptbundles* (scenes, vehicles, killstreaks) **are** JSON. An `.efx` is a brace-block of un-quoted `key value;` lines plus curve blocks. Look up exact field names/APE material fields in **t7kb** (`t7kb:search` then `t7kb:get`) and against the raw install; this skill is the craft and the traps (verified porting a BO1 huey rotor).

## Getting an FX out of an older CoD: Kobra, not Greyhound

**Greyhound has no XEffect (FX) or GDT export** — it emits models/anims/images/sounds only, **zero `.efx`**. **Kobra** (VenomModding's Greyhound fork) adds XEffect + GDT, so **BO1/older FX come out of Kobra**, under `.../black_ops_1/fx/**.efx`. If a `find` for `*.efx` in your extraction is empty, you ripped with Greyhound — re-rip that title with Kobra. GrayWolf writes effects as JSON, not `.efx`; BO3's own, BO4's and Cold War's effects come out of [FiggleFX](https://github.com/Aidan601/FiggleFX) as `.efx`, and BO2's out of [BO2 FX Porter](https://github.com/MrLednor2341/BO2-FX-Porter), with their materials, images and zone lines (**t7kb:porting-from-cods** lists the extractors).

BO1 `.efx` are `iwfx 2` — **identical field schema to stock BO3 `iwfx 2`** (BO3 ships both — ~8,400 `iwfx 2` and ~1,500 `iwfx 3`), so a copied BO1 effect loads in BO3 **as-is**, no format conversion. Copy it into your own folder under `share/raw/fx/` (e.g. `share/raw/fx/_mymap/…`); the only work is importing the models/materials it references (below).

## Element types and — the big one — how each ROTATES

An `.efx` is a list of elements (`name "wraith_looping_defN"`). Two visual types matter here:

- **Model element** — `model { "xmodel_name" }`. Rotates via the **geometry angular velocity** `angleVelPitch/Yaw/Roll` (deg/sec). Set `angleVelRoll -8380` and the FX engine spins the model, **continuously, no script**. This is the clean way to spin a rotor/prop.
- **(Oriented/camera) sprite** — a billboard. **`angleVelRoll` does NOTHING on a sprite.** A sprite's spin is the **"Rotation" field in the FX Editor = the `rotGraph`** in the file, and that field is a **speed in degrees per second**, not an angle:

> angle = ½ × scalar × the curve's integral over the life (degrees, seconds). **A flat curve turns at a constant speed.** It looks still when the scalar is a few units: at 12.57 (4π, a value meant as radians), a particle that lives 100 ms turns by half a degree (measured in Radiant).

So, for a sprite that turns by a whole number of turns over a life of `L` seconds, which makes its looping respawn **seamless**: a flat curve at 1 and a scalar of `720 × turns / L`. Any other amount, on a *visibly asymmetric* sprite, reads as stutter.

So on a compound rotor FX you'll see BOTH: a spinning **model** disc (angleVelRoll) plus **sprite** overlays whose spin lives in the rotGraph. What the other fields do (velocity, size, colour, gravity), and the units they take: `references/efx-fields.md`.

**Check a field with two effects side by side**, one key changed, on black; then in game, whose brightness differs from Radiant's (`references/efx-fields.md` has the bench).

## Clouds: thousands of grains, under ceilings nobody documents

A `cloud` element with an `effect_cloud_*` material fills a room with dust or sparks for the price of one particle. Its limits don't show in the editor (all measured in game):

- **The field flickers, a different part missing each frame** = too many grains in the scene. About 6,000 (12 clouds of 512) held, 21,000 (41 clouds) flickered; the ceiling is somewhere between.
- **Raising `cloudDensity` changes nothing past about 512 grains**, though 2048 is allowed. For a denser field, use more clouds.
- **Two clouds at nearly the same place double every grain**: all clouds share one layout.
- **A big cloud around the player never shows**: a cloud is drawn only while its centre is on screen. Spawn it in front of the view.
- **A lasting field that relays its clouds blinks**, even with a fade. Give it one birth, `spawnOneShot` with a very long `lifeSpanMsec`, and play it again when `IsFxPlaying` turns false.
- **Played on the player's own `tag_origin`, it doesn't show for that player.** Carry it on a client `script_model` moved to `GetEye()` each frame, as `mp/killstreaks/_helicopter.csc` moves its marker.

A lit, glowing cloud exists, `effect_cloud_lit_emissive_blend` (`gfx_dust_mote_1_pcloud_em`), though the material docs say it doesn't. A cloud with your own shader: **t7kb:shaders**.

## Spawn/Life and the respawn-reset stutter

`Method Looping` + `Life 100` + `Interval 100` = the element dies and respawns every 100 ms. That's fine for a **static** element (nothing to reset), but a **spinning** one restarts its rotation each respawn → stutter, unless the per-life rotation is a whole number of turns (see above) **or** you make it persistent (`One Shot`, spawn count 1, huge `Life`). A pre-blurred disc that doesn't rotate never stutters — which is why real rotors ship as a **static blurred disc**, not spinning sharp blades (see the math below).

## Texture atlas: wrong column count = stretched / cut image

A sprite/model material can be a **texture atlas** (multiple frames in one image). `textureAtlasColumnCount N` divides the texture into N columns; each element samples one frame via its `atlasIndex`. **If the count is wrong the image renders stretched and cut** — e.g. a single 512×256 texture at `columnCount 4` shows a 1/4-width sliver stretched to fill; at `1` it maps whole; a 512×256 that actually *is* two 256×256 frames needs `2`. Match the count to the real frame layout — **look at the PNG** (two discs side-by-side → 2 columns).

**Look at the sheet, not at its name.** `fxt_fire_inferno_burst_short_1_anim` is made from a candle's flame, `fxt_fire_candle_sm_1_anim.tif` (`source_data/black_ops_3_fx.gdt`): enlarged to an inferno it reads as orange smoke. `t7kb:gdt_get` gives the image's `baseImage`.

## FX materials: Effect category, and the junk a clone drags in

A model/sprite FX visual needs an **Effect** material, not a lit Geometry one:

- `materialCategory` **Effect**, `materialType` **`effect_lit_emissive_blend`** (or `…_nocull` to render both faces), `sort` **`effect - auto sort`**, `surfaceType` **`<none>`**.
- Its color image asset must have **`semantic` = `effectMap`** (a diffuse image's `diffuseMap` triggers a **"type mismatch" warning** on the Color Map in APE and can render wrong) and be **RGBA** (alpha for the blend). Setting `effectMap` also sets `premulAlpha` 1 and `streamable` 0, as APE does.
- **Keep the compression `compressed high color`** (the stock fx-sprite format). Do **not** switch it to `uncompressed`: a sprite goes through the **compute-sprite path**, which builds a **combo texture** from all sprite textures and requires them to be a compatible/compressed type — an uncompressed one fails the link with `Some textures are the wrong type for creating fx combo texture used in the compute sprite and decal rendering`. If you need uncompressed, tick **"Don't use compute sprites"** on the element instead. (Blocky green/blue/red discoloration on a blur is almost always the **material color settings** — `colorObjMin/Max` tints, `desaturationAmount` — not the compression; fix those first, below.)

**If you author the material by cloning a stock fx material, it drags that material's settings** and they will bite:
- **`desaturationAmount 1`** (a `_desat` source) → your texture renders **grayscale, no color**. Set 0.
- **`colorObjMin/Max`** color tints (e.g. `1 1 0.5` yellow) → **tints your effect**. Set both to `1 1 1 1`.
- **`textureAtlasColumnCount`** carried from the donor (often 4) → the stretched/cut bug above.
Neutralize all three. (These aren't visible in the FX Editor's element panel — they're on the **material in APE/GDT**.)

## Both-sides visibility: flip one, don't reach for nocull first

To see a flat rotor/disc FX from **above and below**, the shipped trick is **two identical sprite elements, one rotated 180°** on an in-plane axis (`spawnAnglePitch 180`, *not* Roll — Roll just spins it in-plane). It is **not** done via the material culling or a different atlas frame. (nocull makes a *single* sprite two-faced.)

## The wagon-wheel reality (why blur, not spinning blades)

You cannot show fast, sharp, *distinct* spinning blades at 60 fps without stroboscopic aliasing. A 2-blade rotor has 180° symmetry; per-frame rotation `A = angleVelDelta / fps`, and the disc **freezes/reverses** whenever `A ≈ 180°·k`. `10000°/s @ 60fps = 166.7°/frame ≈ 180°` → looks frozen. Pick `A` far from 180°·k (≈90–120°/frame, `≈5400–7200°/s`) if you must show blades — but the robust, ship-correct answer is a **pre-blurred disc texture** (the motion is painted in) with little or no rotation. BO1's vehicle def proves it: `rotorMainIdleFx` = sharp `fx_prop_huey_main_blade` (slow/idle), `rotorMainRunningFx` = the **blur** `fx_prop_huey_hub_blur` (running).

## Playing an FX from GSC (on a moving entity)

Vehicles play rotor FX automatically via the vehicle def (`rotorMain*Fx`), but a **script_model** heli/prop needs it played by hand:

```gsc
#precache("fx", "_mymap/fx_huey_main_blade_full");      // GSC; a CSC file precaches with "client_fx"
// init:
level._effect["heli_rotor_main"] = "_mymap/fx_huey_main_blade_full";
// play (fx rides the tag on the moving heli; looping fx loops until stopped):
main_rotor_fx = PlayFXOnTag(level._effect["heli_rotor_main"], heli, "main_rotor_jnt");
// cleanup: if (isdefined(main_rotor_fx)) { main_rotor_fx Delete(); }
```

Zone it with `fx,_mymap/fx_huey_main_blade_full` — that pulls the effect and its referenced models/materials. `PlayFXOnTag` attaches to the tag, so on a scripted/animated heli the rotor FX follows the body and crash for free.

**A flame that burns lying down was given the wrong forward.** `PlayFX( fx, origin, forward, up )` turns the effect's x along `forward`, and Treyarch's fires rise along its z. Pass `( 1, 0, 0 ), ( 0, 0, 1 )`; `( 0, 0, 1 )` alone, right for an effect that shoots along x, lays them on their side (verified in game on two torches and a barrel fire).

## The Radiant FX Editor ↔ disk `.efx` sync trap

The FX Editor **loads its own copy and re-saves the whole `.efx`** (often upgrading `iwfx 2`→`3`). So: edits you make to the `.efx` **on disk are invisible to an open editor**, and **saving from the editor overwrites your disk edits**. Split the work between them: **element properties (rotation, spawn angle, life, atlas index) in the FX Editor**; **materials/images in APE/GDT** (picked up on re-link, not live in the FX viewport). If you must hand-edit the `.efx`, do it with the **editor closed**, and preserve its **CRLF** line endings.

## Don't invent

iwfx field names, APE material `materialType`/`semantic` values, and the FX-play API are shipped tokens — confirm against the raw install and a working stock `.efx`/material before asserting them. The artifact→setting links are empirical, from one port, and the clouds' ceilings from one map: reproduce the check before relying on a number.
