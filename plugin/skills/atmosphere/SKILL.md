---
name: atmosphere
description: How to make a Black Ops 3 map sound and feel right. Use when an alias is silent or too quiet, changing footstep sounds, the link says `wav is not 48k sample rate`, `wav is not 16 bit sample depth`, `'FileSpec' cannot contain a space` or `no files for filespec`, reverb never changes between rooms, `ambientgeometry.json` is empty, fog ignores an edit, a visionset won't apply, rain falls indoors, or the sound banks (`.sabs`, `.sabl`) weigh too much. Covers sound aliases, ambient rooms and reverb, footsteps, visionsets, fog, rain, snow, lightning, exploders. Distinct from t7kb:fx-editing (making the particle effect) and t7kb:lighting (sun, exposure, lights, probes).
---

# Atmosphere: sound, fog & FX in Black Ops 3

**Atmosphere fails quietly by design** — an alias that never plays, a reverb that never switches, a fog edit that never shows — because every piece is baked or converted at a build step you don't watch. The craft is knowing which build step owns each piece and where it reports. Look up exact CSV columns, KVPs, and error strings in **t7kb** (`t7kb:search` then `t7kb:get`). Ground on files dated with the install, not the community packs that commonly overwrite `share/raw/sound/` and the Radiant templates.

## Sound: aliases are the unit, not WAV files

A **sound alias** is a named row in a CSV under `share/raw/sound/aliases/` — script and triggers reference the alias name, never a WAV path. Add your CSV as an `ALIAS` source in the map's `.szc`, `Name` matching the CSV's base filename. Rather than filling ~80 columns by hand, copy a **stock row** (from t7kb's alias dumps — the CSVs under `share/raw/sound/aliases/` on a modded install are usually pack files) whose behaviour already matches (a `BUS_MUSIC`/`2d`/`streamed` row for music, a `BUS_FX`/`3d`/`loaded` row for a one-shot) and change `Name` and `FileSpec`; a `Template` column names a template alias for the boilerplate (` missing template alias '` in the log means that template isn't loaded).

- **`FileSpec` resolves from `sound_assets/`, not from the CSV's folder** — written with backslashes like the shipped rows, so `mus\zm\nacht\mus_undone.wav` means `sound_assets/mus/zm/nacht/mus_undone.wav`. Pointing it under `share/raw/sound/` is the usual cause of `no files for filespec`. No spaces in `Name` or the path (`'FileSpec' cannot contain a space`), and no absolute path (`Cannot use rooted path as filespec`).
- **The WAV format is enforced — and reported, if you read the link log.** snd_convert rejects anything but 48 kHz, 16-bit, PCM, mono or stereo, with literal messages: `wav is not 48k sample rate`, `wav is not 16 bit sample depth`, `wav is not format 1 or 0xFFFE` (float/ADPCM), `wav is not one or two channels`. Grep the link output for `wav is not` before assuming anything else. (Verified from `snd_convert.exe` strings.) `Missing source checksum` and `Object reference not set to an instance of an object` are reported harmless (community).
- **Aliases are rebuilt at the *link* step** — no separate sound build; a script-only relink picks up CSV edits.
- **On PC the banks are FLAC at a fixed ratio, so `Compression` changes nothing.** An empty column resolves to 100; a lower value re-converts the sound (it becomes `…SN0.pc.snd`) but `.sabs`/`.sabl` keep their size to the byte — the column is for consoles (verified on a real build, as Treyarch's sound docs say). The WAV is what weighs, 40–60 % of it reaching the bank: a WAV referenced under two file names is stored twice (the banks don't dedupe), and a stereo file costs about twice its mono version (verified on a real build). Point duplicate aliases at one file; make a stereo 3D sound mono only after listening to it.
- **`Storage` matters for timing.** A `streamed` one-shot can silently fail to fire at a precise instant (the first frame of a scripted sequence) because the stream isn't ready; make must-play one-shots `loaded`, keep long loops/ambience `streamed`.
- **`DistMin` is the radius of full volume, not a dead zone.** An emitter inaudible at one metre, under a 2D ambience that covers everything, usually has a `DistMin` of a few units, copied from another engine: the sound fades from the first inch, and the `default` curve takes 23 dB off before 86% of `DistMaxDry` (`globals/curve.csv`). Start at about 30% of `DistMaxDry` (measured by recording the game).
- **`VolMin` and `VolMax` are dB SPL** (default 92), before the attenuation of the alias's group for the mode (`globals/volume_group.csv`), and `snd_convert` cuts their decimals without a word: 82.6 becomes 82.
- **To know whether an alias plays, time it**: `SoundExists( alias )`, server only, says no more than that the alias is there. The time is the file's length when it played; a missing alias ends at once or never, so add a timeout (verified in game).

  ```gsc
  t = GetTime();
  entity PlaySoundWithNotify( "my_alias", "snd_done" );
  entity waittill( "snd_done" );
  IPrintLnBold( "my_alias " + ( GetTime() - t ) + " ms" );
  ```
- **A `script_struct` with `script_label` `looper` or `random` plays its `script_sound` by itself**, inside a `misc_prefab` too: the client starts them (`audio_shared.csc`), the map's script needs nothing. A 2D alias on a `looper` is heard everywhere.
- **Silent footsteps on one floor are the floor's fault, not an alias's**: its clip has no surface (**t7kb:mapping**).
- **`user_aliases.csv` is overwritten on mod-tools updates** — make your own CSV (same header) as its own `.szc` source.
- **Variants go through sound contexts**, not naming: `ringoff_plr` (indoor/outdoor/underwater) and `water` select the variant, with the context value set by the ambient room the listener is in (community, Ardivee's wiki 0.70).
- Thousands of aliases and ~1,150 ZM / ~470 MP FX already ship (corpus lists) — `t7kb:search` before authoring a new one. Localized voice lines go under `soundloc_assets/` (**t7kb:localization**).

## Tune a sound by numbers: you can't hear it

- **How loud an alias comes out can be worked out**: its `VolMin`, with the level of its `VolumeGroup` in the column `AttenuationZm` of `globals/volume_group.csv`, less what the distance takes (`globals/curve.csv`). `grp_weapon` is at 92, `grp_foley` at 86, `grp_ambience` at 78: the same file comes out 14 dB lower through an ambience template than through a weapon one (read in the install's tables).
- **Level by loudness, not by the peak.** One crack at 0 dB and the rest at -23 is a sound nobody hears. Measure in LUFS over 0.4 s, and look at how long it lasts: turning everything up around a gunshot made its peak come out 3 dB **lower**, through the game's limiter. Make it longer, not louder.
- **Measure what the game plays without recording the PC**: Windows' own meter of the game's audio session (`IAudioMeterInformation`) gives a level every 10 ms, even with the session muted. Beside the times the script logs, it shows a rise that never comes or a layer lost under another (seen in game).
- **A sound that must stop when the player lets go isn't a loop.** In CSC, `id = self PlaySound( localClientNum, alias )`, then `StopSound( id )`. A looping alias doesn't begin at its beginning, so a charge written as a rise comes out at full level at once, and `PlaySound` on a looping alias plays nothing (measured in game).
- **A held loop of three seconds is heard to repeat the third time.** Lay two over each other, of different lengths (24 s and some 15 s), each recognisable noise once in its own. What comes back every few seconds, a breath or a creak, wants several takes, drawn in a shuffled order.
- **The same file from several places at once beats with itself**: one variant a place.
- **A gunshot is layers**: the shot, the mechanism, the low end and the echo, chained by `Secondary`, each with several rows of the same `Name`, which the game draws from. One file sounds thin and the same each time.
- **To hush the world for a scene**: `audio::snd_set_snapshot( "cod_alloff" )` in CSC, fades 31 duck groups to 0 in one second and leaves `snp_never_duck` at 100 (`share/raw/sound/ducks/cod_alloff.duk`): give that one as `DuckGroup` to the alias that must stay. Go back with `"default"`, on `callback::on_localclient_shutdown` too (runs in game with no error; the result wasn't judged by ear).

## Footsteps: redefine their aliases in the map's own bank, every layer included

Changing the players' footsteps on one map takes no script and no stock file. The chain, each step naming the next in its asset:

1. `playerbodytype`: `characterFootsteps` for the player's own (and `…Quiet`), `characterFootstepsNPC` for the others (and `…Quiet`, `…Loud`).
2. `footsteptable`: one per case.
3. `surfacesounddef`: one per gait (walk, run, sprint, crouch, prone, ladder).
4. The alias, one per surface: `fly_step_<gait>_<plr|npc>_<surface>`, `…_default` on a floor without one. Jumps and landings go through `footsteps_shared.csc` instead: `fly_step_run_…` and `fly_land_…`.

Define those alias names again in the map's own CSV, an `ALIAS` source of its `.szc`: the game takes the map's bank over the stock one (verified in game). Leave the `Secondary` column out: a stock step is a stack, the boot chaining the weight, the cloth and the gear through it, so a row that keeps it still plays Treyarch's boot on top. The stock rows, with their volumes and groups, aren't in the mod tools: they come from a HydraX export of a zone.

An AI's footsteps go through its animations' notetracks instead (**t7kb:zombies-ai**).

## Ambient rooms: `ambient_package` triggers, baked by snd_convert — not `ambient_room`

Per-space ambience and reverb is **baked**: snd_convert reads the `.map` named in the `.szc`'s `MapFile`, writes `usermaps/<map>/sound/zone/<map>.ambientgeometry.json`, and the engine switches rooms itself at runtime (calling `CodeCallback_SoundSetAmbientState`). Each of those links fails silently:

1. **The triggers are `trigger_multiple` with `targetname` `ambient_package`**, plus `script_ambientroom` `<room>` (a row in your `AMBIENT` CSV source), `script_ambientpriority` for overlaps, and `CLIENTSIDE_TRIGGER` checked. That is what Treyarch's own `zm_giant_audio.map` prefab uses (29 of them) and what snd_convert's parser looks for (the string `ambient_room` is absent from it).
2. **`"MapFile"` in the `.szc` must name the map** (relative to `map_source`, backslashes doubled: `"zm\\<map>.map"`). The stock usermap templates ship it **empty**, so nothing is baked and only the `DefaultRoom` ever plays.
3. **Triggers inside a `misc_prefab` are invisible to it** — the parser doesn't follow prefabs (Treyarch's `zm_giant.map` itself holds zero ambient triggers; they live in the audio prefab). Put the triggers in the map `MapFile` names, or point `MapFile` at the prefab that holds them (its bake lists them, verified at link; the switch in game isn't confirmed).
4. **Verify the bake**: `ambientgeometry.json` must have a non-empty `"Triggers"` array. snd_convert is reported flaky (it may need several links); ` invalid hull on trigger ` is its brush error.

`targetname ambient_room` + `CLIENTSIDE_TRIGGER` is a **different, community** mechanism: it only works with Ardivee's `_ambient_room.csc` (which finds the triggers client-side and calls `forceambientroom`), plus that script's zone lines. Pick one system; mixing the two recipes leaves rooms never switching. (Verified in the install: `snd_convert.exe` strings, the zm_giant prefab, the stock `.szc` templates.)

## Visionsets and exploders: runtime looks over the baked light

The sun, the SSI, exposure, lights and reflection probes are **t7kb:lighting**.

**Visionsets are a full runtime color-grading system.** `visionset_mgr::register_info` / `activate` / `deactivate` switch grading live — a GobbleGum wash, a black-and-white death, a zone's mood. Activation is driven from GSC, but the GSC `register_info` needs its matching CSC `register_visionset_info`, or `activate` does nothing visible. **Register during the first frame**: `visionset_mgr_shared.gsc:32` asserts *"All info registration in the visionset_mgr system must occur during the first frame while the system is initializing"* — so no `wait` before it — and it also asserts on a reused name or a priority already taken within that type. A `.vision` file (`vkTT` temperature, `vkTS` saturation, `vkTC` tint) lives under `share/raw/vision/` and zones via `rawfile,vision/<file>.vision`.

**Exploders** toggle a placed light/FX combo from script — set up in Radiant's Exploder Manager, then `exploder::exploder("name")` / `kill_exploder`.

## Fog: one asset, four sections, only two volumes

A `fog` GDT asset has **four independently-toggleable sections** — **world fog** (`worldfog`: `fogcolor`, `basedist`, `halfdist`, `baseheight`/`halfheight`, `fogopacity`), **lit fog** (`litfog`: volumetric, catches light, needs a light with the **volumetric** flag inside the volume), **sun fog** (`sunfog`: tint biased toward the sun) and **atmospheric fog** (`atmospherefog`: Rayleigh/Mie haze). Only the first two have a Radiant volume (`volume_worldfog`, `volume_litfog`); sun and atmospheric fog are extra sections of the same asset and apply wherever the referencing volume does — enable them by ticking the section in APE, not by placing anything — and check the volume's own flags too: `volume_worldfog` carries `ENABLE_SUN_FOG` (default on) and `DISABLE_FOG`, `volume_litfog` carries `ENABLE_SUN` (`t7.def.json`), so a volume can switch sun fog off even with the section ticked. **Radiant draws only the volumes of the active bank** (`View/Fog Bank/Bank 1-4`): a volume flagged `BANK_1` is invisible while another is active, and volumetric light has its own switches under `Light/Volumetrics` (seen in Radiant). Compare a fog edit at one camera, before and after (**t7kb:mapping**, visual check).

For scripted fog changes, `SetExpFog(startDist, halfwayDist, r, g, b, transitionTime)` takes all six arguments (older references showing five are wrong; stock `_art.gsc` calls it with six).

## FX for atmosphere: precache the effect, don't just place it

Building or editing the `.efx` itself is **t7kb:fx-editing**'s craft. Wiring one up: a common "it doesn't play" is a **missing precache** rather than a broken asset — `#precache("fx", …)` in GSC, `#precache("client_fx", …)` in CSC (stock `ctf.csc`). **The `_outdoor` FX techset (meant to cull weather indoors) is reported not to work in the released mod tools** — use outdoor occlusion volumes instead. The **blood-splatter** screen effect is off by default and needs a `blood.csc` override.

## Weather & skybox

Weather isn't one system, and none of it runs off a generic `level.weather_*` variable:

- **Snow**: stock attaches a player FX — `zm_usermap.csc`/`zm_giant.csc` precache `dlc0/factory/fx_snow_player_os_factory` as `level._effect["player_snow"]`. The CSC loop calling `PlayFX` on a timer (`falling_snow` on `on_localplayer_spawned`) is a community recipe (Ardivee's wiki, t7kb 0.70), not a stock script.
- **Rain** is four pieces: a player-attached FX tag (`PlayFxOnTag` + `SetFXOutdoor`, the latter community-reported, not in any stock script), a **Weathergrime Volume** (impact-splash decals), volume decals with a raindrop material (`t7_decal_raindrops`), and an outdoor occlusion volume to keep it off interiors.
- **Dynamic intensity** needs a clientfield you register yourself — community tutorials use a 2-bit `weather_intensity`; it is not a stock token.
- **Lightning sky-flash** is stock: a `vsky` KVP on WorldSpawn driven by `SetUkkoScriptIndex`, timed by the `lightning_strike` counter clientfield — read `zm_giant.gsc`/`.csc` for the working pattern.
- To switch the lighting state for a weather setup, call `level util::set_lighting_state(…)` from your own map script after `zm_usermap::main()` rather than forking `zm_usermap.gsc` as some tutorials do (**t7kb:scripting**).

**Rotating skyboxes are not a built-in live feature** — `skyRotation` is a static alignment. Community "rotating world" scripts rotate a sky brush/model themselves; treat any "just set X" claim about live sky rotation as unverified.

## Don't invent

CSV column names, KVPs, and dvars named here are shipped tokens — confirm them against files dated with the raw install (`share/raw/scripts`, `bin/t7.def.json`, `deffiles/*.awi`, Treyarch's `map_source/_prefabs/`), not against alias CSVs, sound templates, or Radiant templates a community pack replaced. If neither t7kb nor the raw install supports an alias column, FX behavior, or fog field, don't assert it exists.
