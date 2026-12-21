---
name: knowledge-base
description: How to answer a Black Ops 3 modding question no craft skill owns, and how to ground any answer — perks and perk packs (Harry Bo21's `hb21_*`, Sphynx's `spx_*`), wonder weapons, easter eggs, the box and Pack-a-Punch, a community pack's rules, how a stock zombies feature works, and the community's optional tools, sites and Discords (UGX, t7wiki, GSCode, Blackbird, MTPlugins, T7Patch). Use when a BO3 question fits no other t7kb skill, when choosing a community tool or a place to ask people, before asserting from memory how BO3 behaves, or to weigh t7kb results (source filters, reliability, full bodies) and check a claim against the raw mod-tools install. A craft skill owns its topic and comes first — t7kb:scripting, t7kb:debugging, t7kb:mapping, t7kb:compiling, t7kb:assets, t7kb:animation, t7kb:anim-retarget, t7kb:zombies-ai, t7kb:moving-platforms, t7kb:hud-lui, t7kb:fx-editing, t7kb:shaders, t7kb:atmosphere, t7kb:lighting, t7kb:localization, t7kb:porting-from-cods.
---

# Answering BO3 modding questions with t7kb

You have a local knowledge base of the Black Ops 3 modding community via the **t7kb** MCP server — tools `t7kb:search` (hybrid keyword + semantic) and `t7kb:get` (full document by `doc_id`). For any non-trivial BO3 modding question, query it before answering from memory; the corpus is the authority on what BO3 modding actually contains, your training data is not. That holds mid-task too, not only for a question or an error: before asserting how the pipeline behaves (what the linker packs, how a zone, assetlist or GDT works) or asking the user to confirm it, search, and load the skill that owns it.

_If `t7kb:search` isn't among your tools, the t7kb MCP server isn't registered for this session, even when the `t7kb` command runs in a shell. Tell the user once and offer `/t7kb:setup-or-update`: it installs t7kb if needed and registers the server. Until then, use the `t7kb` CLI, which has a command for every tool._

_If you're working under a BO3 mod-tools root (it holds `bin/`, `share/` and `map_source/`, with `usermaps/` or `mods/`) whose `CLAUDE.md` doesn't record it yet, offer `/t7kb:setup-or-update`: its step 3 writes a short `CLAUDE.md` stub there naming the root, which covers every map/mod under it._

## Query it well

- **Search broad, then narrow.** Issue several short, differently-phrased `t7kb:search` queries (symptom-side, mechanism-side, exact-jargon-side). The full-text index is conjunctive, so a single phrasing misses the long tail.
- **Read both parts of a result list.** Unfiltered, a search lists 7 guides, threads and docs, then 3 code and data files under their own heading (Treyarch's scripts, mod-tools files, entity and asset definitions), ranked apart so they never push a guide out. The code part is where a stock implementation turns up. `source: scripts` or `workspace` lists 10 of those files.
- **Narrow by source when you know the kind of answer.** `source` takes a group — `api` (a function's exact signature and parameters), `scripts` (how Treyarch's own code does it), `docs` (official docs, asset and entity schemas), `wiki` and `forums` (tutorials), `discord`, `video`, `workspace` (the files of a mod-tools install) — or several (`wiki,forums`). A filtered search is one list, without the code part. Unfiltered, Discord threads (70% of the corpus) can fill every page slot: `clientfield register set lua` returns no API page until `source: api`, where `RegisterClientField` is third. Search unfiltered first for a symptom or an error message, where the threads are often the answer.
- **Get a definition by its id, without a search.** A Radiant entity's keys, with their types, defaults and Treyarch's descriptions, and its spawnflags are at `defs-bo3::entity.<classname>` (from `bin/t7.def.json`): `t7kb:get defs-bo3::entity.trigger_use`. An asset type's APE fields are at `defs-bo3::asset.<type>` (from `deffiles/<type>.awi`); `t7kb:gdt_schema` reads the same from the install, with a material type's texture slots.
- **Read full bodies.** `t7kb:get` the top `doc_id`s — don't answer from snippets. A long document (a whole script, GDT or transcript) comes a page at a time, ending with the `offset` for the next part. To reach the passage the search matched, pass `find` with a phrase from its snippet: the page then starts at it, wherever it sits — rather than paging through everything.
- **Weigh reliability.** Each result carries a `reliability` score. On conflict, prefer higher-reliability sources and surface the disagreement when it matters.
- **Cite.** When a claim comes from the corpus, name the `source` + `url`.

## Verify shipped tokens against ground truth

The corpus is a starting point, not the final authority. For anything Treyarch **shipped** — exact function names, entity KVPs, asset fields, error strings, file paths — confirm against the raw mod-tools install (the game's own files under the BO3 root) before stating it as fact. Decompiled and community sources can be paraphrased or subtly wrong; the shipped files are ground truth. Drop any claim you can't ground.

Check the BO3 root's `CLAUDE.md` first for a "Raw mod-tools root" fact (`/t7kb:setup-or-update` records it there when found; an `AGENTS.md` from t7kb 2.x has it too, until the user migrates) — if it's there, use that path directly instead of searching for the install.

### When the raw install isn't available

The raw mod-tools install is the preferred ground truth, but it may be absent (not installed, on another machine, or a headless run). Then say so, and fall back in this order:

- **Detect and disclose.** If you cannot locate the install, say so in your answer, and mark any shipped-token claim (function name, KVP, asset field, error string, path) as corroborated by community sources only — not verified against shipped files.
- **Last-resort web supplement.** When the corpus is thin and the install is unavailable, a targeted web search may fill gaps. Rank it strictly below the corpus and the install, never as ground truth. Prefer higher-reliability sources (e.g. UGX, resolved/accepted threads) over random posts, keep the "may be paraphrased or subtly wrong" caution, and state in the answer what was verified versus merely corroborated.
- **Ordering.** Always: corpus → raw install → web. Drop any claim you cannot ground in at least one of these.

## Community packs are t7kb lookups, not engine behaviour

Perk, box, Pack-a-Punch, trap and craftable packs (Harry Bo21's `hb21_*`, Sphynx's `spx_*`, and the like) install as `include,` zone lines plus copied scripts; their rules — unique trap letters, box numbering — belong to the pack, not to BO3. Answer from the pack's own docs in t7kb, and don't generalise a pack's rule into a claim about stock code. Their scripts often sit inside the install (`share/raw/scripts/Sphynx/`, …) — that doesn't make them ground truth either.

## The community's tools, sites and Discords: search t7kb, then point to them

The optional tools beside the mod tools (other launchers and linkers, editor plugins, script and Lua tooling), the community patch, ready-made packs, and the community's sites and Discords, with their links, are in **`references/community.md`**. Most of those sites' pages are already in the corpus: search t7kb first, then send the user to a site or a Discord for what it lacks, or to ask people. None of these tools is needed, since the stock mod tools build, run and publish without them.

## When the corpus or a skill turns out wrong

If a session proves a t7kb skill wrong, stale, or missing a trap that cost real time, finish the user's task first, then offer once to send the fix upstream — **t7kb:contribute** is how.

## Don't invent

BO3 has its own vocabulary. Cross-game intuitions (other CoD titles, generic engine terms) are usually wrong here. If neither t7kb nor the raw install supports a function, KVP, or concept, don't assert it exists.
