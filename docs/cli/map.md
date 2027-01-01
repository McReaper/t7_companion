# A map's navmesh

[All commands](../cli.md).

## `t7kb map navmesh <map name | .map path>`

Reads the navmesh the map's last compile wrote, `share/raw/maps/<mode>/<map>_navmesh.hkt`: a binary file, given here in the map's units. It says what the file holds and judges none of it. Radiant needn't run.

```
t7kb map navmesh zm_castle
t7kb map navmesh zm_castle --near 120,-340,8
```

- `pieces` are the groups of faces an AI can go between, along their edges and the traversals, each with its box. Nothing in the mesh joins two of them; a window's boards, a teleporter or a script may in game.
- With `--near`, what is within `--radius` of that point instead: the `faces`, nearest first, each with its piece, how far `off` it is seen from above (0: over or under the face), how far `up`, and its corners; the `traversals`, as the boxes of the two faces each joins; the `seeds`, the points the compiler kept a region from. No face there means no mesh there.
- `compiled` and `map_saved` say whether the map was saved since. Its prefabs aren't looked at.

What the game cuts out of the mesh as it runs, a perk machine or a shut door, isn't in the file.

| Option | What it does |
| --- | --- |
| `--near` | a point `x,y,z`: what the mesh holds around it, in place of its pieces |
| `--radius` | with `--near`, the distance in units (default 256) |
| `--tools-path` | the mod-tools root (default `$TA_TOOLS_PATH`) |
