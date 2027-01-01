Detail for **t7kb:debugging** (`plugin/skills/debugging/SKILL.md`): a script that plays the map by itself and says what works. Read the parent skill first; the camera and the capture are in `game-camera.md`. Each line here made a run say something false. Seen in game, solo.

Contents:

- [The test player dies without a word](#the-test-player-dies-without-a-word)
- [A teleport proves the purchase, not the way there](#a-teleport-proves-the-purchase-not-the-way-there)
- [A state that comes late is forced by its flag](#a-state-that-comes-late-is-forced-by-its-flag)
- [Count in the game's time, and film in slow motion](#count-in-the-games-time-and-film-in-slow-motion)
- [Compare frame rates between neighbouring runs](#compare-frame-rates-between-neighbouring-runs)
- [The next launch waits on a question](#the-next-launch-waits-on-a-question)

## The test player dies without a word

Giving the player 100,000 health at the start isn't enough: the game sets `maxhealth` back to 100, and `player.health = player.maxhealth` undoes it. In solo the death ends the game and reloads the menu, while the log goes on with no error. Set both again in the test's loop, and end the run on `ShutdownGame` in the log.

- **Zombies go elsewhere after a teleport off the navmesh**: the player keeps an old `last_valid_position`. Put the player on the floor beside it first.
- **`player.ignoreme = true` sends the zombies wandering**, even those with a goal of their own. Move the player away instead.
- **The player can be the obstacle**: three paths out of three "failed" in the room where the test had left the player, and none elsewhere.

## A teleport proves the purchase, not the way there

A test that puts the player in front of each wallbuy, doors open, passed 25 out of 25. Three were behind a grate, drawn on a door, and inside a trap. For anything a player must reach, check apart:

1. A player walks or jumps there from the start, doors shut.
2. No door model within its reach: to a trace, a door leaf is a wall like another.
3. It isn't wholly inside a volume that hurts.

Then look at one picture of each from the front.

## A state that comes late is forced by its flag

The third use of a perk, the last round of a quest, a machine that leaves: a normal run never gets there, and the error waits for the players. Find the flag or the notify the stock script waits for, and set it from the test (`level flag::set( … )`).

Write each step as one line, `ok` or `BAD`, with `IPrintLnBold`. Look at a moving part as well as at its flag: a lever that turns the wrong way sets the flag all the same.

## Count in the game's time, and film in slow motion

- **A press held "for five seconds" was a tap**: the run had slowed to two frames a second, and the film showed no effect at all. Time an input by `GetTime()`, printed by the script, not by the clock of the PC.
- **`PrintWindow` gives about 30 pictures a second, and about 4 with the display asleep**, whatever the game's own rate: a film that stutters doesn't say that the game does. `SetSlowMotion( 0.15, 0.15, 0 )` on the server, and pictures named in game time, give some 30 per second of game again. The engine goes no lower at an ordinary frame rate: asked for 0.125, it gave 0.15.
- **A picture a shade lighter, whole or in tiles**, comes from a capture taken in the middle of a frame, not from the map.
- **A film joined from two runs jumps at the joint**, which reads as a fault of the effect. Compare frames two by two, and cut nothing.

## Compare frame rates between neighbouring runs

The same build went from 225 to 166 frames a second within two hours, and the older build measured again gave 166 too. Before blaming a change, run the version before it once more, right after.

## The next launch waits on a question

A game that didn't close cleanly leaves an empty file, `BlackOps3.start`, at the root of the install, and the next launch opens the safe mode box and waits. Once no `BlackOps3.exe` runs, delete that file before the next test. A crashed game can stay in the list of processes with no thread left: count its threads before you take it for a running one.
