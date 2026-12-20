# Porting tools: extract, convert, bring into BO3

Referenced from `plugin/skills/porting-from-cods/SKILL.md` — read that file first: GrayWolf, the extractor an agent drives, has its section there. Each line says what a tool does for BO3. "README" marks the tool's own claim, unverified here. The landscape churns, so check a tool's latest release before relying on a line.

## Contents

- Extractors: pick by source game and by output
- Into the mod tools: `_bin`, textures, GDT
- Maya and Blender
- Hashed names
- Whole maps

## Extractors: pick by source game and by output

- **[GrayWolf](https://github.com/Kenshin9977/GrayWolf)** (Kenshin9977, GPLv3) reads every PC Call of Duty from 2003 to MW4, offline, from the game's files. It has a GUI, a CLI and an MCP server, and writes BO3 mod-tools files: `xmodel_bin`, material/image GDT, alias CSV, a Radiant `.map`. It is the default here; its use and current limits are in **SKILL.md**.
- **[Saluki](https://github.com/echo000/saluki-releases)** (echo000) reads every PC CoD up to Black Ops 7 and writes Cast/SEModel. It is Greyhound's successor, rewritten in Rust (README). **Aperion** (below) turns its exports into a BO3 port.
- **[Greyhound](https://github.com/Scobalula/Greyhound)** (Scobalula) is the BO3-era fork of Wraith, and can pull what a running game has loaded (a factory rig, a stock character). Its line continues in **[Greyhoundx](https://github.com/dest1yo/Greyhoundx)** (dest1yo, unchanged since 2023), then GrayWolf. Recent builds export neither a GDT nor effects.
- **[Kobra](https://github.com/VenomModding/Kobra)** (VenomModding, last change 2024) is a Greyhound fork that re-adds the auto GDT (`WraithBO3.gdt`) and XEffect export. Older titles' `.efx` come out of it (**t7kb:fx-editing**).
- **[FiggleFX](https://github.com/Aidan601/FiggleFX)** (Aidan601, a HydraX fork) takes the effects, lens flares, beams and screen filters of BO3, BO4 and Cold War from the running game, and writes them as BO3 sources: `.efx` (`iwfx 3`), `.klf`, and beam and postfx bundle GDTs. It names a hash-named effect material `gfx8_material_<hash>`, because Radiant renders only effect materials named `gfx…` (README).
- **[BO2 FX Porter](https://github.com/MrLednor2341/BO2-FX-Porter)** (MrLednor, GPLv3) reads Black Ops II's fast files through a modified OpenAssetTools. For each effect ticked, it writes the `.efx` and its child effects, the images as PNG, a GDT per effect category with the materials turned into BO3 effect types, the lines to zone and a report, every name prefixed `t6_` (README). Its v1.0 download leaves out the effects an element starts on impact, on death or by emission (`fxOnImpact`, `fxOnDeath`, `emission`), and the link stops on `Effect '…' not found`: build it from source until a later release. An effect that draws a model needs that xmodel ported on its own (the report names them). Materials shared across maps often sit in `common_zm.ff`, which its settings add to the search (README).
- **[Wraith (Archon)](https://github.com/dtzxporter/WraithXArchon)** (DTZxPorter, archived) is the original. Use it only for an old tutorial that requires it.
- **[Cordycep](https://github.com/Scobalula/Cordycep)** (Scobalula) loads the fast files of Ricochet-protected titles (AW, IW, MW2019, MWII, MWIII, Cold War, Vanguard, Warzone) through modified game executables, for an extractor to export from; it exports nothing itself.
- **[LegionPlus](https://github.com/r-ex/LegionPlus)** (archived) reads Apex Legends and Titanfall 2 archives (`.rpak`).
- **[Medusa](https://github.com/KingslayerKyle/Medusa-Releases)** (KingslayerKyle) is a BO3 fast file editor. It opens a `.ff`, extracts its assets (as source, through Cerberus and CoDLuaDecompiler placed beside it), imports edited ones and rebuilds the zone (README).
- **[OpenAssetTools](https://github.com/Laupetin/OpenAssetTools)** (Laupetin, a work in progress) is a modding suite for older CoD titles; GrayWolf reads its `*-oat` games through it.
- **[atian-cod-tools](https://github.com/ate47/atian-cod-tools)** (`acts`, ate47) reads fast files and scripts across titles; GrayWolf calls it to decompile scripts.

## Into the mod tools: `_bin`, textures, GDT

- **[Aperion](https://github.com/KingslayerKyle/Aperion-Releases)** (KingslayerKyle) ports a Saluki export into BO3 (README). It converts `.cast` and `.xmodel_export` to `xmodel_bin` and keeps every LOD. It splits each game's packed textures into BO3's maps, picks the materials, and writes the GDT under `_custom/<author>`. It needs two things from the Saluki export: **Export images into material folders** left on, and Saluki's folders untouched, since the game folder's name tells it how to convert the textures.
- **`export2bin.exe` / [`exportxbin`](https://github.com/Scobalula/exportxbin)**: `export2bin` ships in the mod tools' `bin/`, and exportxbin (Scobalula) converts both ways (`_bin` ↔ `_export`), by drag and drop. Both read only the text `*_export` format. Converting `_bin` to `_export`, `exportxbin` v1.0.0 may abort with `ERROR: Failed to decompress binary file … return: 0`. The fault is the tool's, not the rip's (the bins are plain LZ4: magic `*LZ4*`, size at +5, block stream at +9): use its drag-and-drop mode or ExportX instead.
- **[ExportX](https://dtzxporter.com/tools/exportx)** (DTZxPorter) converts on save in watcher mode, and unpacks a `_bin` back to text with its skeleton. `exportx.exe -f <file>.xmodel_bin -m export` gives a `VERSION 7` `.xmodel_export`; check `NUMBONES`/`NUMVERTS`/`NUMFACES` in its first lines. It supersedes Kronos.
- **[Paarl](https://github.com/rayjiun/Paarl)** (rayjiun): drop a GDT on it and it sets up its models' LODs by file size, and their bullet collision (README).
- **[GameImageUtil](https://github.com/Scobalula/GameImageUtil)** (Scobalula) prepares ripped images for the mod tools: power-of-two sizes, TIFF.
- **MakeCents** converts `_export` to `_bin` and DDS to TIFF by drag and drop, and writes the xmodel and material GDT. **Spiki's tools** automate GDT and APE work for BO3 and BO4.
- **[HydraX](https://github.com/Scobalula/HydraX)** (Scobalula) decompiles BO3's own *config* assets into GDTs under `source_data`: AI files, physics presets, weaponfiles, sound and FX tables, script bundles, localized strings. It works BO3 to BO3, so pair it with an extractor for models and images.

## Maya and Blender

- **[Cast](https://github.com/dtzxporter/cast)** (DTZxPorter) is the model and anim container every current extractor writes, with Maya (2016+) and Blender (3.6+) plugins. **[SETools](https://github.com/dtzxporter/SETools)** (SEModel/SEAnim) is deprecated in its favour (**t7kb:animation**). **[CastModelViewer](https://github.com/echo000/CastModelViewer)** (echo000) previews a `.cast`.
- **CoDMayaTools** exports `xmodel_export`/`xanim_export` from Maya. The [original](https://github.com/TheEnbyWitch/CoDMayaTools) is archived; [ManyAsset's fork](https://github.com/ManyAsset/CODMayaTools) is the maintained one for Maya 2022+. **[CODTools](https://github.com/dtzxporter/CODTools)** (DTZxPorter, archived) did the same job.
- **[ManyAnims](https://github.com/ManyAsset/ManyAnims)** (elfenliedtopfan5) exports anims in batch from Maya to `xanim_export`/`xanim_bin`, importing Cast or SEAnim. Version 1.2.0 and later need ManyAsset's CODMayaTools (README).
- **[CoDCharacterTools](https://github.com/KingslayerKyle/CoDCharacterTools)** (KingslayerKyle) are Maya utilities that automate porting a playable character from another CoD to T7, with example rigs for BO4 and Cold War (README).

## Hashed names

From Black Ops 4 on, the games keep most asset names as hashes, and an extractor names only what its dictionary knows.

- **[cod-name-db](https://github.com/echo000/cod-name-db)** (echo000) is the name database Saluki and GrayWolf read.
- **[hash-slinging-slasher](https://github.com/KingslayerKyle/hash-slinging-slasher)** (KingslayerKyle) recovers names for BO4, Cold War, MWII, MWIII, BO6, BO7 and MW4, and checks each one against the game (README); GrayWolf can import it.

## Whole maps

- **GrayWolf** exports a map as `.glb`, as Cast, or as a Radiant `.map` with its models and lights. Its CLI's `--bo3-usermap` creates, or builds, a `zm_<map>` usermap from it (its docs, untested here).
- **[Husky](https://github.com/Scobalula/Husky)** (Scobalula) exports a level's BSP geometry to OBJ. **[C2M](https://github.com/sheilan102/C2M)** (sheilan102) exports a map loaded in game to OBJ/MTL plus PNG.
- **[Zeus](https://github.com/Scobalula/Zeus)** (Scobalula) goes the other way: it turns a BO3 `.d3dbsp` from cod2map64 into OBJ or `xmodel_export`, to reuse map geometry as models or in cinematics.
