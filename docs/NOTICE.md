# NOTICE

`t7kb.db` bundles knowledge from the Black Ops 3 modding community. Every row carries its `source` and `url`, so attribution travels with the data.

Sources:

- **gscode-api** — GSC/CSC built-in reference ([Blakintosh/gscode](https://github.com/Blakintosh/gscode))
- **source-scripts** — decompiled engine scripts ([shiversoftdev/t7-source](https://github.com/shiversoftdev/t7-source))
- **source-dump** — BO3 game-data dump ([ate47/bo3-source](https://github.com/ate47/bo3-source))
- **docs-bo3**, **defs-bo3** — Treyarch docs + mod-tools editor schema (shipped with the mod tools)
- **source-workspace** — the maintainer's workspace, with imported community packs credited inline
- **video-youtube** — tutorial transcript references, deep-linked to each video
- **personal-notes** — the maintainer's own notes
- **tools-dtzxporter** — tool READMEs
- **wiki-\*** — community wikis (each row links its source page)
- **forums-\***, **discord-bo3modtools** — community forum / Discord Q&A (anonymized)

What `internal/ai` knows of the node types and fields of Black Ops 3's AI files was cross-checked against [Neuron](https://github.com/Scobalula/Neuron) by Scobalula (GPL-3.0): facts of the format only, no code or text of it is here.

The code in this repo is MIT — see [`LICENSE`](../LICENSE).

The release archive also carries, in `bridge/`, [T7RadiantBridge](https://github.com/McReaper/t7_radiant_bridge), the Radiant bridge t7kb has [MTPlugins](https://github.com/Aidan601/MTPlugins) load into Radiant: a separate GPLv3 program, with its `LICENSE` and `NOTICE.md` beside it and its source at the release whose version `t7kb radiant open` reports as `plugin`. t7kb talks to it over a named pipe only.

`docs/demo/` is the source of the README's demo video. Its sound effects are from [Pixabay](https://pixabay.com/sound-effects/), under the [Pixabay Content License](https://pixabay.com/service/license-summary/) (`docs/demo/assets/sfx/CREDITS.md`). Its music was generated with Meta's [MusicGen](https://github.com/facebookresearch/audiocraft) (`musicgen-small`), whose weights are licensed CC-BY-NC 4.0, so it is used for this non-commercial demo only. Its footage is recorded in Black Ops 3 (Treyarch / Activision) with the mod tools. It is rendered with [HyperFrames](https://github.com/heygen-com/hyperframes) (Apache 2.0), which is not bundled.

**Removal:** if you authored something bundled here and want it taken out, message the maintainer [McReaper](https://github.com/McReaper) privately and it will be dropped from the next build.
