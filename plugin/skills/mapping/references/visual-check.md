Detail for **t7kb:mapping** (`plugin/skills/mapping/SKILL.md`) — checking your own work by its pictures: the loop, the instrument for each question, and what makes two pictures lie. It serves every craft whose result is seen. Read the parent skill first; which render to pick is in `map-looks.md`.

Contents:

- [Same camera, one change, side by side](#same-camera-one-change-side-by-side)
- [Pick the instrument that can show it](#pick-the-instrument-that-can-show-it)
- [What makes two pictures lie](#what-makes-two-pictures-lie)

## Same camera, one change, side by side

A setting trusted from its description, with no picture before and after, cost a night of relighting on one map: the description was backwards.

1. **Say what the picture must show** before taking it: "the puddle's edge is soft", not "it looks good".
2. **Fix the cameras first**, and keep them for the whole task: `t7kb:map_view` answers with the `camera` of each shot, to pass again. A new angle each time proves nothing. When there is a reference picture, take its angle.
3. **Take a picture before.** Without it, "better" is a memory.
4. **Change one thing.**
5. **Take a picture after, and look at both**, with the reference if there is one: edges, shapes, what is missing. Never an average: the gap in brightness to a reference has gone down while the picture got worse.
6. **Say what still differs**, and go on until nothing on that list matters.
7. **After three tries without progress, stop tuning the scene.** Isolate: one light, one effect or one wall in an empty test map, one key changed. The description you trusted is probably wrong.
8. **Ask the mapper for what a picture can't tell**: taste, feel, sound, decisions. Hand over the two pictures with the question.

## Pick the instrument that can show it

| Question | Instrument |
|---|---|
| surface, shape | Radiant, `fullbright` or `fake` |
| scale | Radiant, a `defaultactor` model beside the piece |
| light, relief, gloss | Radiant, after a bake |
| low LODs, Umbra, your own HLSL, water depth, fog and effects in motion | **the game only**: Radiant always draws LOD0, a tools shader in place of yours, and no culling (**t7kb:debugging**, driving the game) |
| zombies, paths, timing | counts printed to `console_mp.log`, never one look |
| does a sound play | `PlaySoundWithNotify` and the time it takes (**t7kb:atmosphere**) |
| an animation | the model posed by the anim's own matrices, before any build (**t7kb:animation**) |

## What makes two pictures lie

- **Taken too early.** After `gdtdb /update`, Radiant applies a value or an image some seconds later: a series of settings then reads one step late. Wait 5 to 10 s. A material's **type** waits for the map to be loaded again (`map-tools.md`).
- **Tools in the picture.** Clips draw red over what they cover, and have been taken for a material bug. Hide them in both pictures, or in neither.
- **No `volume_sun`.** The exposure floats, and no two pictures compare.
- **Another field of view.** A reference from another game has its own: crop it to Radiant's before comparing.
- **A map full of effects.** With `Fx Rendering Enabled` and 550 `fx`, the 3D view drew no frame in 3 s, and `map_view` refused. Check effects in a small test map.
