# Zombies and other AI

A zombie runs on four files that name each other: its behavior tree (`.ai_bt`), its anim state machine (`.ai_asm`), its selector table (`.ai_ast`) and its mapping tables (`.ai_am`). [All commands](../cli.md).

## `t7kb ai get <aitype | file name>`

Reads the four as one, so you don't follow a name from file to file by hand. Give the name of an aitype or an AI vehicle one of your GDTs defines, which names each file, or the name the files share.

```
t7kb ai get zm_zombie
t7kb ai get zombie --state "melee@*"
t7kb ai get zombie --map zm_castle
```

It lists the files read, every state with its flags and its selector tables, and the functions the tree calls with the scripts that register each. With `--map`, `loaded` says whether the map's scripts hold one: a function none does can leave zombies standing still. With `--state`, those states are followed to their anims instead: the rows of their tables, the aliases those name, and each alias' xanims with the type and looping their GDT gives.

It judges nothing. What one file names and the next doesn't hold is there with nothing beside it: a state with `in_machine` false, a table with no `rows`, an alias with no `file`. [`ai check`](#t7kb-ai-check-aitype--file-name) says what the linker makes of it. The tree a `link_node` names is read as part of the one that names it.

| Option | What it does |
| --- | --- |
| `--map` | the map or mod it is for: its own copies of the files come first, and its scripts are followed |
| `--state` | the states to follow to their anims, as `substate@state`, `*` matching any run of characters |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |

## `t7kb ai check <aitype | file name>`

Finds what the four files ask of one another and don't hold, before a link does. Run it after writing or editing one.

```
t7kb ai check zm_zombie
t7kb ai check spawner_my_zombie --map zm_castle
```

Each finding has its file, its line, what was looked up and where, and a level. It exits non-zero when there is an error.

| Level | What it means |
| --- | --- |
| `error` | the linker refuses it, or stops on it: every such rule was seen on a real link made to break it |
| `warning` | the linker says so, and links |
| `note` | it links without a word; what it is worth in game isn't known |

What is an error:

- **Files:** one that isn't there; a behavior tree or state machine that isn't JSON (a comma too many, a comment); a byte order mark; a line of the `.ai_ast` that ends in LF alone.
- **Behavior tree:** a node that plays a state the machine doesn't have; an action with no `ActionName`; a condition with neither `scriptFunction` nor `interruptName`; a `link_node` to a tree that isn't there.
- **State machine:** a substate or transition with no `animation_selector`; a selector that is no table of the `.ai_ast`; a transition to no known state; a flag that is neither true nor false.
- **Selector table:** an alias the first mapping table doesn't hold; a table with no row or no alias column, or with an empty line in it; no `_animation_mocomp` column in a table an AI with a behavior tree plays; no valid `_aim_table` where a state aims.
- **Mapping tables:** an alias twice, or with no xanim; an alias a second table has and the first doesn't; an empty line, a comment, a space around a name.
- **Xanims:** one in no GDT and no stock list; one a state plays that is only in a stock list, as no GDT gives its type; one that isn't `delta` (`additive` for an aim or a shot); a looping one in a state without `loopsync`, and the reverse. `void` is fine anywhere.

Notes are for a value, a column, a key or a node type that Treyarch's files don't have and, with `--map`, for the functions the tree calls that no script the map loads registers.

`not_checked` lists what it couldn't see: anims that have to move `tag_origin`, which their GDT doesn't say, and without `--map` the functions and the stock lists the map's zone takes. The stock lists were tried on zombies zones only. No finding isn't a promise: models, sounds and scripts can still fail the link.

| Option | What it does |
| --- | --- |
| `--map` | the map or mod it is for: its own copies of the files come first, its scripts are followed, and its zone says which stock lists count |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |
