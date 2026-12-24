---
name: porting-from-cods
description: How to port from another Call of Duty into Black Ops 3 — picking and setting up the extractor (GrayWolf and its MCP server, Saluki with Aperion, Greyhound, Kobra, Cordycep, FiggleFX), getting its output to `xmodel_bin` (export2bin, exportxbin, ExportX), and reading that title's GSC/CSC dumps to rebuild a mechanic, with the decoder ring (t5–t9, iw4–iw8, s1–s4) and gsc-tool. Use when ripping a gun, prop, character, effect or map out of MW2, BO2, Cold War or any other CoD, choosing between rippers, a GrayWolf export that won't link (`Could not load mesh` on an `XMODEL_EXPORT`), a rip with no `.efx` in it, or reading how another title built a mechanic (reference only, never BO3 token names). Distinct from t7kb:assets (the BO3 side — APE, materials, collision), t7kb:anim-retarget (HumanIK retargeting) and t7kb:scripting (writing the GSC) — this skill gets the asset or the source out of the other game; one from Unity or Unreal is t7kb:porting-from-engines.
---

# Porting from another Call of Duty

**Getting an asset out of another CoD is a choice of tool, and the tools age fast**: one is superseded, a fork takes over, a release changes what it writes. Pick the extractor by the source game and the output you need, then hand the result to **t7kb:assets** (models, materials, GDT), **t7kb:animation** (anims) or **t7kb:fx-editing** (effects). The same title's scripts, read as reference only, show how it built a mechanic you want to rebuild. None of these tools or repos is part of t7kb, and none carries a reliability score: confirm the current release before relying on a line here.

## Pick the extractor by the source game and the output you need

Each extractor, converter and Maya or Blender plugin, with what it does for BO3, is in **`references/porting-tools.md`**. The choices that decide a port:

- **An agent extracting by itself**: GrayWolf, the one with an MCP server (below).
- **Every LOD and each game's packed textures split into BO3's maps**: Saluki's export, ported by Aperion (its README).
- **Effects**: **t7kb:fx-editing** says which extractor writes `.efx` for which game.
- **A Ricochet-protected title with Saluki or Greyhound**: Cordycep loads it first (its list of titles is in the reference). GrayWolf reads those titles from their files (its docs).
- **A Cast rip** (Saluki, Greyhound) needs Maya or Blender before it becomes an `xmodel_bin` (**t7kb:assets** says why).

## GrayWolf: the extractor an agent can drive, through its MCP

[GrayWolf](https://github.com/Kenshin9977/GrayWolf) (Kenshin9977, GPLv3) reads every PC Call of Duty from its files, offline, and writes BO3 mod-tools files. Its MCP server (`GrayWolf.exe mcp`, the `graywolf_*` tools) lets the agent find and export an asset without the user opening its GUI. Install it from its releases (installer or portable zip), then register it once, with the user's yes: `claude mcp add graywolf -- "<GrayWolf folder>\GrayWolf.exe" mcp`.

A prop's port, verified on a real link (a Modern Warfare 2 barrel into a BO3 map):

1. `graywolf_list_installs` gives each game's `game` id and `install` path; `graywolf_find_assets` lists the zones holding an asset, smallest first.
2. `graywolf_asset_info` confirms the asset is in that zone, with its bones, LODs, materials and images.
3. `graywolf_export` with `model_format: ["xmodel_bin"]` and `material_gdt: true` writes the model, its images and a GDT under `%LOCALAPPDATA%\GrayWolf\mcp\<out_name>\<game>\`.
4. Copy its `models\` and `images\` into `<bo3_root>\model_export\graywolf\<game>\`, and `source_data\graywolf_<game>.gdt` into `<bo3_root>\source_data\`: the GDT's paths expect that layout. The MCP writes nothing into the install; the CLI's `--mod-tools on` places the same files itself.
5. Run `t7kb:gdt_check` on the GDT, zone the model (`xmodel,<name>`), and build.

GrayWolf's limits in version 0.21.0, found on that port; check its changelog, since a newer release may lift them:

- **Ask for `xmodel_bin`.** Its MCP instructions suggest `xmodel_export` for BO3. The GDT then names the `.XMODEL_EXPORT`, `gdt_check` passes it, and the link fails with `Could not load mesh '…XMODEL_EXPORT' for xmodel '<name>'`, because the linker loads only `_bin` meshes.
- **An asset that isn't in the zone exports nothing, without an error.** The export answers `state: done` and `failures: []` with `written: {models: 0}`: read `written`, and take the zone from `graywolf_find_assets`.
- **Only LOD0 comes out**, though the barrel has four LODs: the model ships with no lower LOD unless you add one.
- **The link drops the gloss map.** GrayWolf writes a `lit` material with its gloss in `cosinePowerMap`, which `lit` doesn't read (**t7kb:assets**' material traps): the link packs the colour and normal maps only. `t7kb:gdt_check` names the lost image and the types that read it: `lit_plus` for a gloss.
- **Its CLI prints nothing to a pipe.** Pass `--report <file>` and read the file; the MCP needs no such step.
- **Effects come out as JSON, not `.efx`**, so take them from another extractor (the effects line above).

A weapon or a character still goes through Maya for its joints and parts (**t7kb:assets**' pipeline); GrayWolf's export of one is untested here.

## Other titles' source: reference, not BO3 truth

Cross-game source describes *other games*. **t7kb:knowledge-base**'s governing constraint applies here — "cross-game intuitions (other CoD titles, generic engine terms) are usually wrong here." So:

- **Never paste cross-game GSC into a BO3 script.** Function names, KVPs, asset fields, notetracks, and even calling conventions differ across titles. Read the other game to understand *how a system is shaped* — its state machine, event flow, data layout — then re-implement in BO3 idiom.
- **Verify every shipped token against the raw BO3 install** (the `scripts/` tree and assets under the mod-tools root) before asserting it exists in BO3. A function that's clearly there in BO2 or Cold War may be renamed, absent, or subtly different in BO3.
- **Rank them low.** These are community decompilations/dumps — inherently paraphrased and version-specific, on par with (or below) the low-reliability end of t7kb. Prefer t7kb and the raw install; use a cross-game dump to fill a *structural* gap, not a naming one.

## Engine lineage — what transfers

- **Treyarch line (`t5 t6 t7 t8 t9`) transfers most** — shared zombies architecture, powerup/perk lineage, and stdlib heritage. Mind the *syntax* split: BO3's `#using`/`#namespace`, `&func` pointers, `#insert` macros, and clientfields are the **t7-era** system, shared by **t8/t9** (so those read closest to BO3 line-for-line, though t8 moved the compiled format on again); **t5/t6 predate it** and use path-based `maps\...::func()` includes, so from BO1/BO2 you port the *concept and structure* and translate the syntax. **BO2 (`t6`) zombies is the direct ancestor of BO3 zombies** — the best lineage read for round logic, powerups, and perks.
- **Infinity Ward line (`iw4`–`iw8`, `h1/h2`) and Sledgehammer line (`s1 s2 s4`) are more divergent** — different stdlib, calling conventions, and asset APIs. Reach for them mainly (a) **source-side when porting an asset** from that game — the dump tells you the real function/asset/anim names of what you're extracting (pairs with **t7kb:assets**), and (b) as a **second opinion on a mechanic's general approach** — never for names you'll paste into BO3.

## The catalog: the id is the anchor, not the repo name

Game id → title → lineage → community source. The **id** is the anchor (it's what gsc-tool and rippers use); repo names churn, so treat these as starting points and confirm the current mirror.

**Treyarch (T-line — closest to BO3):**

| id | Title | Community source |
|----|-------|------------------|
| `t5` | Black Ops (2010) | [plutoniummod/t5-scripts](https://github.com/plutoniummod/t5-scripts) |
| `t6` | Black Ops II (2012) | [plutoniummod/t6-scripts](https://github.com/plutoniummod/t6-scripts) |
| **`t7`** | **Black Ops III (2015) — this is you** | mod tools ship the GSC/CSC source under `scripts/` (ground truth) |
| `t8` | Black Ops 4 (2018) | [shiversoftdev/t8-src](https://github.com/shiversoftdev/t8-src) |
| `t9` | Black Ops Cold War (2020) | [shiversoftdev/t9-src](https://github.com/shiversoftdev/t9-src) |

**Infinity Ward (IW-line):**

| id | Title | Community source |
|----|-------|------------------|
| `iw4` | Modern Warfare 2 (2009) | [shit-ware/IW4](https://github.com/shit-ware/IW4) |
| `iw5` | Modern Warfare 3 (2011) | [plutoniummod/iw5-scripts](https://github.com/plutoniummod/iw5-scripts), [Brentdevent/MW3-GSC-Dump](https://github.com/Brentdevent/MW3-GSC-Dump) |
| `iw6` | Ghosts (2013) | [alterware/iw6-scripts](https://git.alterware.dev/alterware/iw6-scripts), [mjkzy/iw6dev-gsc-dump](https://github.com/mjkzy/iw6dev-gsc-dump) |
| `iw7` | Infinite Warfare (2016) | [AuroraDoesCode/CODIW-Source](https://github.com/AuroraDoesCode/CODIW-Source) |
| `iw8` | Modern Warfare (2019) | [Sku-111/mw19-gsc-dump](https://github.com/Sku-111/mw19-gsc-dump) |
| `h1` | MW Remastered (2016) | [mjkzy/h1-gsc-dump](https://github.com/mjkzy/h1-gsc-dump) |
| `h2` | MW2 Campaign Remastered (2020) | [alicealys/h2-dump](https://github.com/alicealys/h2-dump) |
| — | H2M (MWR-era restoration mod) | [S3RAPH-1M/H2M-GSC-Dump](https://github.com/S3RAPH-1M/H2M-GSC-Dump) |

**Sledgehammer (S-line):**

| id | Title | Community source |
|----|-------|------------------|
| `s1` | Advanced Warfare (2014) | [mjkzy/s1-gsc-dump](https://github.com/mjkzy/s1-gsc-dump) |
| `s2` | WWII (2017) | [mjkzy/s2-gsc-dump](https://github.com/mjkzy/s2-gsc-dump) |
| `s4` | Vanguard (2021) | [mjkzy/s4-gsc-dump](https://github.com/mjkzy/s4-gsc-dump) |

## gsc-tool (xensik) — read/write compiled scripts across games

[github.com/xensik/gsc-tool](https://github.com/xensik/gsc-tool) is the compiler/decompiler/(dis)assembler these dumps are produced with. Five modes via `-m`: `comp` (source → `.gscbin`), `decomp` (`.gscbin` → source), `asm` / `disasm` (bytecode ↔ `.gscasm`), and `parse`. Reach for it when the game/version you want **isn't already dumped** — pull the compiled scripts from that install and `decomp` your own readable GSC/CSC.

Two things to get right:

- **Per-game support is uneven — check the current build's target list.** It covers `iw5 iw6 iw7 iw8 iw9`, `s1 s2 s4`, `h1 h2`, `t6`, and `t7 t8 t9 t10` / `jup` (MWIII 2023) — but several (t8/t9/t10, jup) are **work-in-progress**, and **`t7` (Black Ops III) is decompile-only** (no recompile). Note `iw9`, `t10` and `jup` have no row in the catalog above — no widely-mirrored dump, so decompiling your own is the only route for those.
- **For BO3 itself you rarely need it.** The mod tools already ship BO3's GSC/CSC as source under `scripts/`, and that raw source *is* the ground truth (see **t7kb:knowledge-base**). Decompiling `t7` is a fallback for a compiled script your install doesn't ship as source; its output is decompiler-reconstructed (paraphrased), so treat it below the shipped source.

For decompiling BO3's own *logic assets* (AI behavior/ASM, weaponfiles, tables, script bundles) into GDTs — a different job from script bytecode — that's **HydraX** (`references/porting-tools.md`).

## Where this hands off

- **Porting an asset?** Extract it with the extractor picked above, using the source-game dump for the *names and structure* of what you're ripping, then follow **t7kb:assets** for the BO3 side: APE, materials, collision (and **t7kb:animation** for the anim compile specifics).
- **Porting an animation specifically?** This skill only gets you as far as the source game's rig/anim and its real names — the cross-generation retarget itself (HumanIK characterization, bind-pose traps, `-mo` constraints for a viewhands rig) is **t7kb:anim-retarget**'s craft, not this one's. Hand off there once you have the source asset identified.
- **Placing a ported room?** It is often one closed mesh, which hides its own inside in game: set `umbra_target_only` on it when you place it (**t7kb:mapping** has why).
- **Reimplementing a mechanic?** Study the source for shape only, then write it per **t7kb:scripting** (header/usings, stdlib, hooks, clientfields) and confirm every BO3 signature in t7kb + the raw install.

## Don't invent

These dumps describe *other games*. A function, KVP, or asset that exists in BO2 / MW3 / Cold War may have no BO3 equivalent, a renamed one, or different semantics. If neither t7kb nor the raw BO3 install supports a token, don't assert BO3 has it — no matter how clearly the other game's source shows it.

A tool's README is its author's claim, as the references tag it: before telling the user a tool does something, check its current release, and let a real build, not the README, say whether its output links.
