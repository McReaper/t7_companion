# Maps and mods: create, build and the game

`create` and `build` drive the mod tools you have installed, as the Launcher does, without its window; `game log` reads what the game printed while it ran; `game view`, `game restart` and `game command` work on the game you have open. [All commands](../cli.md).

## `t7kb create <name>`

A new usermap or mod from the install's templates, as the Launcher's File > New makes one: for a map, its `.map` under `map_source/` and its scripts, zone and sound config under `usermaps/<name>/`; for a mod, its zone files under `mods/<name>/`. A map's name starts with `zm_` or `mp_`. Without `--write` it only lists the files it would create, and it never overwrites one.

```
t7kb create zm_leviathan
t7kb create zm_leviathan --write
```

| Option | What it does |
| --- | --- |
| `--write` | create the files |
| `--template` | a folder of `rex/templates` (default `ZM Mod Level` for `zm_`, `MP Mod Level` for `mp_`, `Mod` otherwise) |
| `--zones` | mods only: the zones to keep, among `core`, `mp`, `cp`, `zm` (default all) |

## `t7kb build <name>`

Runs the build pipeline on a map, or a mod with `--mod`: `gdtdb` first (so your GDT edits reach the link), then the stages you ask for. The build runs on its own and the command returns at once; `--status` then says how far it got, and gives its report once done, a short result per stage; `--cancel` ends it. A tool that stops on a message box, as the linker and Radiant do on a failed assertion, is ended and its stage fails with the box's text, so a build never waits on a click. One build of a map or mod runs at a time, and one that compiles or bakes is refused while the map has unsaved changes in Radiant (with MTPlugins), as both read the file on disk.

| Stage | What runs |
| --- | --- |
| `compile` | `cod2map64` turns the `.map` into the `.d3dbsp` |
| `light` | Radiant's lighting pass, at `--light` quality; a pass that crashes fails the stage at once |
| `link` | `linker_modtools` packs the fastfile: its errors and warnings come back whole, with what it looked for in no GDT |
| `run` | starts the game on the map, writing a fresh `console_mp.log`, and checks its start; where the game needs Steam and it isn't open and signed in, it says so and starts nothing; [`t7kb watch`](../cli.md#t7kb-watch) and `game log` take it from there |

```
t7kb build zm_leviathan
t7kb build zm_leviathan --status
t7kb build zm_leviathan --stages link,run --wait
t7kb build my_mod --mod --stages link
```

After a script-only change, `--stages link` is enough. A full compile and light can take tens of minutes.

| Option | What it does |
| --- | --- |
| `--wait` | run the build in the terminal and print its report as it ends |
| `--status` | the state of the map's last build: each stage's settings and what it took last time with them, the one running and since when, its report once done |
| `--cancel` | end the map's build that runs, and the tool it is running |
| `--stages` | which stages, comma-separated (default `compile,light,link`) |
| `--mod` | the name is a mod (`mods/<name>`), not a usermap |
| `--light` | light quality: `low`, `medium` (default) or `high` |
| `--onlyents` | a fast compile of the entities alone; invalid once a brush changed since the last full compile |
| `--language` | the language to link for |
| `--fresh-xpak` | link: write the `.xpak` from scratch instead of growing it; use it before publishing, since the whole `zone/` folder is uploaded |
| `--dvar` | run: start the game with this dvar, `name=value`, repeatable (`--dvar developer=2`); `logfile` is 2 unless you set it |
| `--modvar` | run: a dvar your map's own script reads with `GetDvarString`, `name=value`, repeatable; `--dvar` is for the engine's dvars and never reaches a script's own |
| `--launcher-dvars` | run: start the game with the dvars saved in the Launcher's Dvars dialog |
| `--game-path` | the game's root, if not the mod tools' (default `$TA_GAME_PATH`) |
| `--skip-gdt` | skip the `gdtdb` pass |
| `--gdt-rebuild` | rebuild the GDT database instead of updating it: only when an update reports 0 GDTs and the link then misses an edited asset |
| `--verbose` | with `--wait`: stream each tool's whole output as it runs |
| `--json` | the report as JSON, as the agent gets it |

## `t7kb game log [map-or-mod]`

What the game printed while it ran, from its `console_mp.log`: for when something goes wrong in game. It finds the current log (the newest of the game root's and each mod's), and sorts its last launch into script errors with their call stacks, the map's own problems (assets its zone lists that the game didn't find, other Error lines) and a count of the stock lookups every load fails, each with its line number in the file. It also names the other logs beside it, `crashes.log` among them. When the running game started after the log's last write, it says so instead: that log is an earlier launch's.

```
t7kb game log zm_leviathan
t7kb game log zm_leviathan --grep "zombie_door" --context 5
t7kb game log --tail 100
```

| Option | What it does |
| --- | --- |
| `--grep` | the last launch's lines matching a regular expression, case-insensitive, with the lines around them |
| `--context` | lines before and after each match (default 2) |
| `--max` | matches given at most (default 50); the rest are counted |
| `--tail` | the last launch's last lines |
| `--path` | a log file to read instead of the current one |
| `--after` | read only the lines after this line of the file: what is new since an earlier read |

## `t7kb game view`

Pictures of the open game's window, on one JPEG sheet, each with its number and its time in seconds. It copies that window alone, behind others too, and changes nothing in the game: the camera is the player's, or one your map's script sets. It never starts the game. The game must run windowed or borderless (`FullScreenMode` 0 or 2 in `players/config.ini`), and not minimised. A picture copied halfway through a frame is replaced by one taken right after, or left out, and the answer says which.

```
t7kb game view
t7kb game view --count 12 --every 0.5 --after "door opens"
```

| Option | What it does |
| --- | --- |
| `--count` | how many pictures (default 1, at most 30) |
| `--every` | seconds between two (default 1); `0` for as fast as they come |
| `--after` | start when a new line of `console_mp.log` holds this text, which your script can print with `IPrintLn`; gives up after 2 minutes |
| `--out` | where to write the sheet (default `game_view.jpg`) |

## `t7kb game restart [map]`

Loads the map's last link in the open game, without closing it, and answers once it has loaded: the script errors and the map's problems of that load, or what stopped it. Without a name, it reloads the map the game is on.

```
t7kb game restart
t7kb game restart zm_leviathan
```

| Linked while the game is open | The reload takes it |
| --- | --- |
| a map's light bake, script, model, material and its image, effect, sound, new sound alias | yes |
| a mod's script, model, material, effect, sound | no: close the game and start it again |

It refuses in the game's menu, where a load typed in the console stops the game on a fatal error.

## `t7kb game command <line>`

Types one line in the open game's console and prints what the log says after it. The leading `/` can be left out, and must be in Git Bash, which turns it into a path.

```
t7kb game command viewpos
t7kb game command timescale 0.2
```

`restart` and `command` send keys to the game's window alone, which needn't be in front; when it is, they refuse without `--in-front`, as you may be playing. All three say when no game is open, and when the game is stopped on a dialog, with its text.
