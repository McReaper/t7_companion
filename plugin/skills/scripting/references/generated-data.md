Detail for **t7kb:scripting** (`plugin/skills/scripting/SKILL.md`) — a large table of data in GSC, written by hand or by a generator. Read the parent skill first.

## One function a record, called through a pointer

A function that holds the whole table in one `switch` links, then stops the game with `Invalid opcode` on its first call (87 cases of about 35 assignments; verified in game). The likely cause is a jump inside the function that no longer fits its field; the exact limit isn't measured, and Treyarch's longest `switch` is about 4,300 characters of source. The same data, one function a record, runs:

```gsc
function data_12(d)
{
    d.origin = (2130, 420, 2);
    d.spots = [];
    d.spots[0] = (2055, 420, 2);
}

function get_data(id)
{
    fill = [];
    fill[12] = &data_12;
    // one line a record

    d = SpawnStruct();
    [[ fill[id] ]](d);
    return d;
}
```

An error inside a generated `.gsh` is reported at the line of its `#insert`, so generate a `.gsc` of its own, with its `#namespace` and its zone line: the call stack then names the record.
