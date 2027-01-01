# Zombies and other AI

A zombie runs on four files that name each other: its behavior tree (`.ai_bt`), its anim state machine (`.ai_asm`), its selector table (`.ai_ast`) and its mapping tables (`.ai_am`). [All commands](../cli.md).

## `t7kb ai get <aitype | file name>`

Reads the four as one, so you don't follow a name from file to file by hand. Give the name of an aitype one of your GDTs defines, which names each file, or the name the files share.

```
t7kb ai get zm_zombie
t7kb ai get zombie --state "melee@*"
t7kb ai get zombie --map zm_castle
```

It lists the files read, every state with its flags and its selector tables, and the functions the tree calls with the scripts that register each. With `--map`, `loaded` says whether the map's scripts hold one: a function none does can leave zombies standing still. With `--state`, those states are followed to their anims instead: the rows of their tables, the aliases those name, and each alias' xanims with the type and looping their GDT gives.

It judges nothing. What one file names and the next doesn't hold is there with nothing beside it: a state with `in_machine` false, a table with no `rows`, an alias with no `file`. The link, then the game, say what that is worth. It doesn't follow the subtree of a `link_node`.

| Option | What it does |
| --- | --- |
| `--map` | the map or mod it is for: its own copies of the files come first, and its scripts are followed |
| `--state` | the states to follow to their anims, as `substate@state`, `*` matching any run of characters |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |
