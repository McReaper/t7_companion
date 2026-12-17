# The community's tools, sites and Discords

Referenced from `plugin/skills/knowledge-base/SKILL.md` — read that file first. Everything here is optional: the stock mod tools build, run and publish a map without any of it. Extractors and converters for porting from another Call of Duty are **t7kb:porting-from-cods**'s. "README" marks a project's own claim, unverified here.

## Contents

- Sites and Discords: search t7kb first
- Other launchers, linkers and converters
- Editor add-ons
- Scripts and Lua
- Shaders
- The game: T7Patch, and BOIII's GSC
- Ready-made packs
- Other titles' tooling

## Sites and Discords: search t7kb first

t7kb's corpus already holds these communities' pages, each row linking its source, so a `t7kb:search` (with `source` to narrow) answers before a browser does. Send the user to a site or a Discord for what the corpus doesn't hold, or to ask people.

- **UGX**: the [forums](https://www.ugx-mods.com/forum/) (`forums-ugx`) and the [wiki](https://wiki.ugx-mods.com/) (`wiki-ugx`).
- **[t7wiki](https://www.t7wiki.com/)** (`wiki-t7`), **[Zeroy's wiki](https://wiki.zeroy.com/)** (`wiki-zeroy`), **[ardivee's wiki](https://wiki.ardivee.com/)** (`wiki-ardivee`) and **[MakeCents' site](https://sites.google.com/site/makecentsgaming/)** (`wiki-makecent`).
- **Modme**: the site is gone. Its wiki pages are in t7kb as `wiki-modme`, and its forum survives as an [archive](https://forum.modme.co/) (`forums-modme`).
- **The BO3 Mod Tools Discord**: its Q&A is in t7kb, anonymized, as `discord-bo3modtools`.
- Tool authors' Discords, from their READMEs: Saluki and Greyhound's (<https://discord.gg/eY2Y5p2PEp>), Scobalula's (<https://discord.gg/RyqyThu>), Medusa's (<https://discord.gg/tzzn6zAVBz>).
- YouTube tutorials are in t7kb as `video-youtube`, each transcript linked to its video.

## Other launchers, linkers and converters

- **[Blackbird](https://github.com/Blakintosh/blackbird)** (Blakintosh), a launcher that builds, runs and publishes maps and mods; it installs as `bin\modlauncher.exe`, in the stock launcher's place (README).
- **[Dragon](https://github.com/Blakintosh/dragon-releases)** (Blakintosh), a faster linker installed beside the stock one (README).
- **[Ultrasound](https://github.com/Blakintosh/ultrasound)** (Blakintosh), a faster sound converter; it installs as `sound\snd_convert.exe`, in the stock converter's place (README).
- **[Stock Library](https://github.com/Blakintosh/stocklib-releases)** (Blakintosh) lets a map use any stock asset by name, without copying it into the project (README).
- **[BO3 Mod Tools Black](https://github.com/Sphynxmods/BO3-Mod-Tools-Black)** (Sphynxmods), another launcher.
- **[T7MTEnhancements](https://github.com/Scobalula/T7MTEnhancements)** (Scobalula), a linker patch that takes a hash from a `var_`, `function_`, `hash_` or `namespace_` name, so a script can call another script's function by its hash.
- **[ModLauncher](https://github.com/TreyarchGames/ModLauncher)** (Treyarch, Apache 2.0), the stock launcher's own source.

## Editor add-ons

- **[MTPlugins](https://github.com/Aidan601/MTPlugins)** (Aidan601) is the plugin host for Radiant, APE and the Launcher: plugins go in `bin\plugins`, and Ctrl+Shift+P opens its window. t7kb's map tools need it (**t7kb:setup-or-update**). Its **[index](https://github.com/Aidan601/MTPlugins-Index)** lists the plugins that Browse plugins installs, each built from reviewed source.
- **[Neuron](https://github.com/Scobalula/Neuron)** (Scobalula) edits BO3's four AI file types and needs .NET 10. The AI craft is **t7kb:zombies-ai**'s.
- **[Harmony](https://github.com/Scobalula/Harmony)** (Scobalula) edits sound aliases in game, in real time, from their CSV. **[Harmonix](https://github.com/ardivee/Harmonix)** (ardivee) is a different tool: an Excel add-in for editing aliases.
- **[NevisX](https://github.com/Scobalula/NevisX)** (Scobalula) syncs weapon changes with the running game. **[GDTDupePurger](https://github.com/shidouri/GDTDupePurgerPy)** (shidouri) reads the linker's duplicate-asset errors (`Duplicate '<type>' asset`) and tries to resolve them. **[Better-Ape-Launcher](https://github.com/FanaticSoftware/Better-Ape-Launcher)** (FanaticSoftware) is a batch file that starts APE when it won't open.

## Scripts and Lua

- **[GSCode](https://github.com/Blakintosh/gscode)** (Blakintosh) gives VS Code IntelliSense for GSC, CSC and GSH, through a language server.
- **[Cerberus](https://github.com/Scobalula/Cerberus-Repo)** (Scobalula, archived) decompiles BO2 and BO3 GSC/CSC. **[t7-source](https://github.com/shiversoftdev/t7-source)** (shiversoftdev) holds BO3's scripts decompiled with a modified Cerberus, and **[bo3-source](https://github.com/ate47/bo3-source)** (ate47) the pools dumped with acts; both are in t7kb (`source-scripts`, `source-dump`). The mod tools ship BO3's scripts as source, so these matter only for what the mod tools don't ship. t7-source's README warns that its main branch's hashes are wrong for recompiling in the mod tools.
- **[T7-API-Function-Hashes](https://github.com/shidouri/T7-API-Function-Hashes)** (shidouri) lists the GSC API's hashes, from `docs_modtools/bo3_scriptapifunctions.htm` and GSCode.
- **[t7-compiler](https://github.com/shiversoftdev/t7-compiler)** (shiversoftdev) compiles GSC and injects it into a running BO3 or BO4, outside the mod tools.
- **[T7Overcharged](https://github.com/Scroptss/T7Overcharged)** is a Lua ↔ C++ API: Lua hot reload, stack traces for UI errors, higher asset limits, HTTP from Lua. Scroptss' fork is the active one; [JariKCoding's original](https://github.com/JariKCoding/T7Overcharged) last changed in 2022. **[T7-LuaForge](https://github.com/Scroptss/T7-LuaForge)** (Scroptss) builds mods with Lua debug symbols, for readable stack traces under T7Patch. Lua and the HUD are **t7kb:hud-lui**'s.

## Shaders

[BO3 Shader Studio](https://github.com/SaintVertigo/BO3-Shader-Studio) (SaintVertigo), [olie304's BO3-Shader-Research](https://github.com/olie304/BO3-Shader-Research) and t7kb's own `t7kb:shader_decompile` belong to **t7kb:shaders**.

## The game: T7Patch, and BOIII's GSC

- **[T7Patch](https://github.com/shiversoftdev/t7patch)** (shiversoftdev) is the community patch for the Steam game: it fixes the known remote code execution exploits, and T7-LuaForge's Lua stack traces show under it (README).
- **A script written for a BOIII client may not run in BO3.** BOIII clients load raw GSC with a relaxed syntax and add their own utility functions (README of Ezz's client). Before using a function found in such a script, check it against the mod tools' API and scripts (**t7kb:scripting**).

## Ready-made packs

A pack installs files into the mod-tools root. Those files are not Treyarch's, so they are no ground truth (**SKILL.md**'s community-pack rule). Each pack's README says what to zone and whom to credit.

- **[Origins Soul Boxes](https://github.com/FanaticSoftware/Origins-Soul-Box)**, **[WW2 Power Switch](https://github.com/FanaticSoftware/WW2-Power-Switch)** and **[Skye Weapon Templates](https://github.com/FanaticSoftware/Skye-Weapon-Templates)** (FanaticSoftware) add Origins' soul boxes, WWII's power switch, and TheSkyeLord's weapons pre-added to every new map.
- **[Bo3Mutators](https://github.com/Scobalula/Bo3Mutators)**, **[Bo3Bloodsplatter](https://github.com/Scobalula/Bo3Bloodsplatter)** and **[Bo3OnScreenRainDrops](https://github.com/Scobalula/Bo3OnScreenRainDrops)** (Scobalula) add mutators in Lua and GSC (incomplete, kept for preservation), blood on screen near damaged AI, and the on-screen rain drops of the mission In Darkness.
- **[T7-FontIcons](https://github.com/S3RAPH-1M/T7-FontIcons)** (S3RAPH-1M) puts images inside text strings, by replacing `fonticon/defaultfonticon` in `core_post_gfx.csv` (overriding a stock asset is **t7kb:compiling**'s). **[T7FontLoader](https://github.com/rayjiun/t7fontloader)** (rayjiun) preloads fonts, against the hitch when a font first appears.
- **[t7-advanced-dolly](https://github.com/Airyzz/t7-advanced-dolly)** (Airyzz) stores FOV, focus distance, aperture and roll on Theater's dolly markers.

## Other titles' tooling

- **[cod2map](https://github.com/7894752/cod2map)** (7894752) is Call of Duty 2's map compiler, reconstructed in C with bit-identical output. It is CoD2's compiler, not BO3's cod2map64.
- **[T9ModManager](https://github.com/FanaticSoftware/T9ModManager)** (FanaticSoftware) loads script mods into Cold War Zombies; Cold War mods are code only (README).
