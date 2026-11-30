---
name: setup-or-update
description: How to install, update, or repair the t7kb Black Ops 3 knowledge-base tool — downloads the binary and database, removes a `t7kb` MCP server registered by hand (the plugin starts its own), records the BO3 mod-tools root in a short `CLAUDE.md` there (replacing the old `AGENTS.md` primer), offers MTPlugins (Radiant's plugin host, which loads the bridge the map tools drive Radiant through), and offers to turn on the plugin's auto-update. Run once right after installing the plugin, invoked explicitly as `/t7kb:setup-or-update` — but also use whenever the user asks to install, set up, reinstall, update or upgrade t7kb, when the SessionStart hook reports the t7kb binary and plugin versions differ or a newer release is out, when the user wants its MCP server (re)registered, or reports the `search`/`get` tools are missing, unavailable, won't connect, or listed twice, and when `radiant_open` or a `map_*` tool answers that the map tools need MTPlugins.
---

# Install or update t7kb

Download the t7kb tool + database, which the plugin's MCP server runs, record the BO3 root, and keep the plugin current. Do these steps for the user's OS, reporting what you run. On an update, every step still applies: each one checks what is already in place.

## 1. Run the installer — it installs, updates, or does nothing

Detect the OS and run the matching command. It downloads the binary, the embedding model, and the ~0.9 GB database archive into one folder, and prints the install path. The same command installs t7kb, updates an install that isn't the latest release, and does nothing when it is; the database downloads again only when the release's changed. It is safe to run after a manual or earlier install.

If a binary already exists at the target path, run `<path>/t7kb update-check` (`.exe` on Windows) first — one call to GitHub's API — and act on what it reports:

- **Up to date** — the installer would do nothing: skip it.
- **"Running a local/dev build"** — the binary at the install path was built from source, not downloaded from a release, so it may lack tools the skills name. Unless the user says they put it there on purpose, treat it like an available update: the installer replaces it.
- **Update available** — tell the user, and offer to run the installer below. That refreshes the binary + database only, never the plugin. **Tell the user first that it stops t7kb's MCP server in every open session** (Windows can't replace the binary or the database while one runs): they restart Claude Code afterwards. When the release changed the database, the update deletes the old one, and the first session to start unpacks the new one, about 20 s once.
- **"The t7kb Claude Code plugin (its skills) is behind …"** (with either verdict above) — one or more installs of this plugin, per scope, are on an older version. Relay the listed installs and offer to run the printed `claude plugin marketplace update` / `claude plugin update … --scope …` commands (a `project`/`local` one from the project path it names); after they succeed, tell the user to restart Claude Code, which is what loads the new skills. Step 4 keeps it from falling behind again.
- **Check failed** (e.g. offline) — don't block setup on it; skip the install, with a one-line note that the check itself couldn't run. The installer would do nothing either, without GitHub's answer.

When the SessionStart hook sent the user here (the binary and the plugin versions differ, or a newer release is out), the update-check above says which side is behind.

Releases are Windows-only, like the mod tools. In PowerShell:

```powershell
irm https://raw.githubusercontent.com/McReaper/t7_companion/main/install/install.ps1 | iex
```

It installs to `%LOCALAPPDATA%\t7kb`; the binary is `%LOCALAPPDATA%\t7kb\t7kb.exe`. Only to reinstall the latest release over itself, when the user asks for it, pass `-Force` to the same script: `& ([scriptblock]::Create((irm https://raw.githubusercontent.com/McReaper/t7_companion/main/install/install.ps1))) -Force`. Never save the script and run it with `-ExecutionPolicy Bypass`.

**Validate before moving on:** check the command's output for an error (network failure, permission denied, disk space) rather than assuming success. If it failed, stop and report the exact error — don't proceed to step 2: the plugin's MCP server can't start without the binary.

## 2. The plugin starts the MCP server — remove one registered by hand

The plugin declares the `t7kb` server itself (`.mcp.json`): Claude Code starts `%LOCALAPPDATA%\t7kb\t7kb.exe mcp` in every session where the plugin is on, and its tools are named `mcp__plugin_t7kb_t7kb__<tool>`. Nothing to register.

**A server registered by hand** with `claude mcp add t7kb` (every setup before this one did) runs beside it, and each tool then comes twice. Run `claude mcp get t7kb`. If it finds one, remove it with `claude mcp remove t7kb -s <scope>`, the scope it printed, and tell the user; no need to ask, since the plugin's server replaces it. Then, from what it printed:

- **`T7KB_VECTOR_INDEX=0` in its environment:** the user turned the search vectors off to save memory. Tell them the plugin keeps that as a setting: `/config`, search `t7kb`: *Keep the search vectors in memory · t7kb*, off.
- **Permission rules naming `mcp__t7kb__`** in their settings' `permissions` lists: those no longer match. Show them, and offer to rewrite each as `mcp__plugin_t7kb_t7kb__`; edit only on the user's yes.

**Memory:** from the first search until it has sat idle 10 minutes, the server keeps the knowledge base's vectors in memory, about 650 MB, so a search answers in ~0.1 s instead of ~2 s. On a machine short of memory (8 GB, with the game and the mod tools open), or if the user asks for it, have them turn *Keep the search vectors in memory · t7kb* off in `/config` (search `t7kb`): searches then read the vectors from the database.

**Validate before moving on:** after a first install, the server starts in the next session, or now from `/mcp`, where the plugin's t7kb server has a Reconnect action. If it fails there, check that `%LOCALAPPDATA%\t7kb\t7kb.exe` exists: the plugin starts it from that path only.

## 3. Record the BO3 mod-tools root in a `CLAUDE.md` there — t7kb:knowledge-base reads it

Walk up from the current directory to find the **BO3 mod-tools root** — the folder holding `bin/`, `share/` and `map_source/`, with `usermaps/` or `mods/` beside them (a map/mod project usually lives *inside* that tree, e.g. `usermaps/<name>/`, not at the root itself). That root is also where Treyarch's shipped files live: the ground truth `t7kb:knowledge-base`'s "verify against ground truth" section has the agent check. Record it so nobody repeats the search. Claude Code loads every `CLAUDE.md` from that root down to wherever a session starts, so one file there covers the whole install and every `usermaps/<map>`/`mods/<mod>` under it; a per-project `CLAUDE.md` still layers on top. Skip this step entirely if no BO3-root markers are found.

- **No `CLAUDE.md` at the root:** write this stub, `<root>` being the absolute path:
  ```markdown
  # Black Ops 3 mod-tools root

  - Raw mod-tools root: `<root>` (this file's directory) — confirmed present; use it as is.
  - BO3 modding goes through the t7kb skills and MCP tools; if the tools are missing, run `/t7kb:setup-or-update`.
  ```
  Everything else an agent needs comes from the MCP server's instructions and the skills, which update with t7kb; what the stub records never changes, so it never needs updating.
- **A `CLAUDE.md` without the root fact:** offer to append the first bullet (with confirmation). Check first, so a re-run doesn't add it twice.
- **The old primer:** an `AGENTS.md` starting `# AGENTS.md — Black Ops 3 modding workspace`, usually beside a `CLAUDE.md` holding only `@AGENTS.md`, which t7kb 2.x fetched. It digests the skills into always-loaded context, and that copy never updated, so an agent acts on it and never loads the skill. Tell the user it is superseded and offer to replace it with the stub, keeping the root it recorded under `## This install`. Before deleting, compare it with the primer's last version (`https://raw.githubusercontent.com/McReaper/t7_companion/v2.9.0/templates/AGENTS.md`) and show the user anything beyond it — lines of their own go into the new `CLAUDE.md` if they want them. In a `CLAUDE.md` with more than the import, remove only the `@AGENTS.md` line. **Delete either file only on the user's yes.**

### Offer to keep that root in git

Modding edits **shared, install-wide files** — an assetlist line commented out to override a stock asset, a GDT `gdt_edit` rewrites, files a community pack drops into `source_data/` or `deffiles/` — and Steam's "verify files" and APE saves overwrite files silently. A git history of the install root makes each change reviewable and revertible, and lets you read `git log`/`git diff` to see what changed since the last good build. `gdt_edit` keeps only one `.bak`.

- **The root is not a git repository** (`git -C "<root>" rev-parse` fails): explain that, and offer to set it up. **Run `git init` only on the user's yes.** With it: `git init` at the root, then fetch the default ignore and LFS rules beside it (skip a file that already exists), then suggest committing in steps — the install is ~10 GB — starting with `zone_source/all/assetlist/`, `deffiles/`, `source_data/`, `share/raw/`, `usermaps/` and `mods/`.
  ```bash
  curl -fsSL https://raw.githubusercontent.com/McReaper/t7_companion/main/templates/bo3.gitignore -o "<root>/.gitignore"
  curl -fsSL https://raw.githubusercontent.com/McReaper/t7_companion/main/templates/bo3.gitattributes -o "<root>/.gitattributes"
  ```
  ```powershell
  irm https://raw.githubusercontent.com/McReaper/t7_companion/main/templates/bo3.gitignore -OutFile "<root>\.gitignore"
  irm https://raw.githubusercontent.com/McReaper/t7_companion/main/templates/bo3.gitattributes -OutFile "<root>\.gitattributes"
  ```
  The ignore file keeps out what the tools regenerate and large stock art; the user adds their own art with `git add -f`, which the attributes send to Git LFS (`git lfs install` once).
- **It is a repository with no `.gitignore`**: offer the same two files.
- **It already has one**: leave it alone.

### Offer MTPlugins — the map tools load their bridge only through it

t7kb's map tools (`t7kb:radiant_open`, `t7kb:map_find`, `t7kb:map_view`, `t7kb:map_edit`, `t7kb:map_command`) drive the user's Radiant through T7RadiantBridge, which [MTPlugins](https://github.com/Aidan601/MTPlugins), Radiant's plugin host, loads; t7kb loads nothing into Radiant itself. MTPlugins is installed when `<root>\bin\d3d9.dll` (its loader) has `RadiantLoader.ini` beside it, and on unless that ini says `enabled=0`.

- **Installed and on:** nothing to do; t7kb copies its bridge into `bin\plugins\` when a map is opened.
- **Not installed:** explain the above in two sentences and offer to fetch its installer. **Download and start it only on the user's yes**; the installer is a window the user goes through (it finds the BO3 folder and lets them pick MTPlugins' own plugins), so say so before it opens:
  ```powershell
  $a = (irm https://api.github.com/repos/Aidan601/MTPlugins/releases/latest).assets | ? name -like 'MTPlugins-Setup-*.exe'
  irm $a.browser_download_url -OutFile "$env:TEMP\$($a.name)"; Start-Process "$env:TEMP\$($a.name)"
  ```
  A Radiant open during the install doesn't get it: MTPlugins loads as Radiant starts, so the user closes Radiant once (the map tools say so otherwise).
- **`d3d9.dll` with no `RadiantLoader.ini` beside it:** another program's loader holds the name MTPlugins needs. Tell the user which file it is and let them decide; don't overwrite it.
- **Turned off (`enabled=0`):** tell the user the map tools need it on; set `enabled=1` only on their yes.

## 4. Keep the plugin current — its source, then auto-update

### The marketplace must point at `McReaper/t7_companion`

Installs made before 2026-09-29 added the marketplace from `t7-reapy/t7_companion`. That GitHub organization is deleted: updates still arrive through GitHub's redirect to the repository's new home, but the freed name can be registered by anyone, and the marketplace would then serve their plugins instead (a plugin's hooks run code on the user's machine).

- **Check** `claude plugin marketplace list --json`: the `t7-reapy` entry must have `"source": "github"` and `"repo": "McReaper/t7_companion"`.
- **Any other source:** explain the above in two sentences and, on the user's yes, set `extraKnownMarketplaces["t7-reapy"].source` to `{"source": "github", "repo": "McReaper/t7_companion"}` in the settings file that declares it (`~/.claude/settings.json`, else the project's `.claude/settings.json`), keeping every other key. Then run `claude plugin marketplace add McReaper/t7_companion`, which re-clones the marketplace from there; the installed plugin stays (verified on a test install). The settings edit comes first: Claude Code refuses an `add` whose source differs from the declared one.

### Offer auto-update — the skills then update themselves

The SessionStart hook says when a newer release is out, but a third-party marketplace such as `t7-reapy` doesn't auto-update by default, so the skills stay behind until the user updates them. With auto-update on, Claude Code updates the plugin in the background and the next session loads it; the hook then sees the binary behind and sends the user back here.

- **Read the setting** from the user's `~/.claude/settings.json`: `extraKnownMarketplaces["t7-reapy"].autoUpdate` (`claude plugin marketplace add` declared the marketplace there). Read only that settings file, never Claude Code's internal `known_marketplaces.json` — its format is Claude Code's own and can change.
- **Not `true`:** explain the above in a sentence and offer to set `"autoUpdate": true` on that entry. Write it only on the user's yes, editing the JSON in place and keeping every other key. If they'd rather do it themselves: `/plugin` → Marketplaces → `t7-reapy` → Enable auto-update.
- **When it can't take effect:** with `DISABLE_UPDATES`, `DISABLE_AUTOUPDATER` or `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` set and `FORCE_AUTOUPDATE_PLUGINS=1` not set, Claude Code skips the plugin auto-update pass whatever the setting says (and the hook skips its release check under the last one). Say so rather than setting it, and leave the choice of environment to the user.

## 5. Confirm what was done, and report a failed step as failed

Tell the user what was done. After a first install, the `t7kb:search` and `t7kb:get` MCP tools become available in the **next session** (or after `/reload-plugins`); after an update, a restart of Claude Code loads the new binary and skills. Either way, the ~3.3 GB database unpacks itself the first time the server starts, about 20 s once.

If the install or registration failed at any step above, report the exact error there instead of reaching this step — don't claim success.
