# Zombies and other AI

A zombie runs on four files that name each other: its behavior tree (`.ai_bt`), its anim state machine (`.ai_asm`), its selector table (`.ai_ast`) and its mapping tables (`.ai_am`). They are text, and nothing says a name is wrong before the link, or before the game. [All commands](../cli.md).

## `t7kb ai check <aitype | file name>`

**Experimental**: its rules are the ones Treyarch's own files keep, and none was tried on a link that fails, so the link decides.

Reads an AI's files and says where they don't fit together. Give the name the files share, or the name of an aitype one of your GDTs defines.

```
t7kb ai check zm_zombie
t7kb ai check zm_zombie --map zm_castle
```

An error is what the linker stops on: a line that ends in LF, a file that isn't there, a state, a selector or an alias the next file doesn't have, an alias written twice or with no anim, an anim whose type or looping the substate can't use. A warning is what fails without a word in game: a row whose value never matches, anims nothing defines, and with `--map`, the functions the tree calls that no script of the map registers. Those leave zombies standing still, and the answer names the script to `#using` when the install has one. It exits 1 on an error.

It doesn't follow the subtree of a `link_node`, and says nothing of what the functions do.

| Option | What it does |
| --- | --- |
| `--map` | the map or mod it is for: its own copies of the files come first, and its scripts are followed |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |
