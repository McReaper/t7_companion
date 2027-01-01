Detail for **t7kb:zombies-ai** (`plugin/skills/zombies-ai/SKILL.md`) — a boss or a special zombie with its own attacks, reactions, voice and way of hunting. Each trap here fails silently. Read the parent skill first.

Contents:

- [Give the map its own tree and tables, without touching stock](#give-the-map-its-own-tree-and-tables-without-touching-stock)
- [What the linker asks of its anims](#what-the-linker-asks-of-its-anims)
- [It spawns in the wrong place, or with the round's health](#it-spawns-in-the-wrong-place-or-with-the-rounds-health)
- [It groans like a zombie, or walks without a sound](#it-groans-like-a-zombie-or-walks-without-a-sound)
- [Tell it where to go, and what it sees](#tell-it-where-to-go-and-what-it-sees)
- [Pick a hit reaction by side and by limb](#pick-a-hit-reaction-by-side-and-by-limb)
- [An action the script asks for](#an-action-the-script-asks-for)
- [The game kills it, or counts it, behind your back](#the-game-kills-it-or-counts-it-behind-your-back)
- [Two glowing dots at its feet](#two-glowing-dots-at-its-feet)

Verified in game, unless a line says otherwise.

## Give the map its own tree and tables, without touching stock

An aitype names its four files: `behaviorTreeName`, `animStateMachineName`, `animSelectorTableName`, and `animMappingTableName`, which gives each alias its anims. Point them at copies in the usermap's `behavior`, `animstatemachines` and `animtables` folders, and zone each: `behaviortree,`, `animstatemachine,`, `animselectortable,`, `animmappingtable,`. The stock tree's linked nodes (pain, traversal, sidestep) go on working from the copy.

- **A combo is a `sequence`**: an `action`, then a `selector` that holds a `sequence` of `condition_script` and `action`, and so on for each blow. Each action is a substate of its own, under `states/zombie/substates`.
- **Register what the tree calls** in an `autoexec`: conditions, `StartFunction` and `TerminateFunction` with `BT_REGISTER_API` (`shared/ai/systems/behavior.gsh`), notetracks with `ASM_REGISTER_NOTETRACK_HANDLER` (`animation_state_machine.gsh`). The script must be zoned **and** reached by a `#using` of the map's script.
- **One bullet cuts the combo short**: `ZombiePainBehavior` is the first child of `PlayableAreaSelector` in `zm_zombie.ai_bt`, before melee. Replace that node with one whose condition refuses during an attack.

## What the linker asks of its anims

In a zombie selector table, `idle@zombie` and `juke@zombie` take anims that don't loop, and `pain@zombie` one that loops, with loop sync. The stock turn anims never play on a plain zombie: `zm_factory_zombie.ai_am` maps them, and no selector of `zm_factory_zombie.ai_ast` uses them.

## It spawns in the wrong place, or with the round's health

- **`SpawnActor` with a spawner entity ignores its `origin`**: that last argument copies the spawner's fields onto the actor, its place included. `ForceTeleport` the actor right after.
- **Health set right after the spawn is lost**: `zombie_spawn_init` (`_zm_spawner.gsc`) writes the round's health over it. Set `maxhealth` and `health` once the zombie has emerged.
- **`self.a.disablepain` does nothing on a zombie**, though `zombie_spawn_init` sets it. The engine reads `allowPain`: call `ai::disable_pain()`.

## It groans like a zombie, or walks without a sound

- **The groans come from the aitype's `voicePrefix`**: `_zm_audio.gsc` plays `zmb_vocals_<voicePrefix>_<type>`. To silence it, give the aitype a prefix no alias uses. Set in script, it covers only the spawns that go through that script; left undefined, it breaks `_zm_spawner.gsc`, which compares it to `"keeper"`.
- **Its own footsteps need `footstepScriptCallback` 1 on the aitype.** Then the client calls `level._footstepCBFuncs[ <archetype> ]`, as the mechz and the margwa do. In that function, `FootstepDoNothing()` mutes the engine's step.
- **That callback always gets the surface `default`**, and a trace on the client finds nothing on a clip floor. Trace on the server with `PhysicsTraceEx`, and send the surface through an actor clientfield.

## Tell it where to go, and what it sees

- **`level.enemy_location_override_func( zombie, enemy )`** sets the goal of one zombie with no fork: return a position, or undefined for the stock behaviour. `zm_giant.gsc` sets one: keep the function that was there and call it.
- **`SightTracePassed` goes through a wall that is a model** with bullet collision only: five pairs of points either side of one all passed it, and all failed `BulletTracePassed`. For an AI that must see, use the bullet trace.

## Pick a hit reaction by side and by limb

The selector table can read two columns after a hit (read in `shared/ai/archetype_utility.gsc`):

- `_damage_direction`: `FRONT`, `BACK`, `LEFT` or `RIGHT`, the side the shooter stands on.
- `_damage_location`: `HEAD`, `CHEST`, `GROIN`, `LEGS`, `LEFT_ARM` or `RIGHT_ARM`. A hit on the hips gives `GROIN` or `LEGS` at random.

## An action the script asks for

A taunt, a leap, a wait: give each a substate and a selector of its own, and a branch ahead of all the others in the tree, behind a condition the script sets (`self.boss_act == "taunt"`). The script names the action and the tree plays it, so there is no `AnimScripted` to release. Put the branches for melee, walk and idle in a `parallel` with the opposite condition, and they give way at once, in the middle of a blow.

**An action that lasts** takes a `parallel` with `"loopingAction": 1`, and its state in the ASM takes `"cleanloop": true` and `"loopsync": true`. Without these two the link stops on `requires "non-looping" animations`, which reads as the opposite of the cure (seen at link).

## The game kills it, or counts it, behind your back

- **`round_spawn_failsafe` kills whatever moves less than 24 units in 30 seconds.** It reads `ignore_round_spawn_failsafe` at the top of its loop, waits, and kills without reading it again. Set right after `SpawnActor`, it came too late once, and the boss died at 31 seconds: set it in the archetype's spawn function. Where its death moves a quest on, ignore one with no attacker.
- **`ignore_enemy_count` takes it out of the round's count** and `ignore_nuke` out of the nuke's reach, as on the margwa and the mechz. A `self.instakill_func` that returns `true` keeps Insta-Kill from finishing it (`_zm_powerups.gsc`).

## Two glowing dots at its feet

They are its eye glow. `_zm.csc` plays it on the bone `j_eyeball_le`, and at the model's origin when the body has none. Set `boss.no_eye_glow = true` right after `SpawnActor`, as Treyarch's wasps do: the glow comes half a second later. To move it instead, `self._eyeglow_tag_override` names another tag on the client (read in the script, not tried).
