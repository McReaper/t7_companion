# Weapon tables, perk machines and the Pack-a-Punch

Referenced from `plugin/skills/scripting/SKILL.md`. Read that file first. This is for a weapon whose price is wrong, a perk that is bought and lost, a machine that is hidden, moved or given another look, and a charged shot. "Seen in game" means on a usermap, solo.

## Contents

- [The weapon table is loaded twice](#the-weapon-table-is-loaded-twice)
- [A perk bought and gone a second later: nobody powered its trigger](#a-perk-bought-and-gone-a-second-later-nobody-powered-its-trigger)
- [A perk of your own stops the game as it is drunk](#a-perk-of-your-own-stops-the-game-as-it-is-drunk)
- [Quick Revive in solo: its machine leaves, and it has its own power](#quick-revive-in-solo-its-machine-leaves-and-it-has-its-own-power)
- [A hidden machine still lights up with the power](#a-hidden-machine-still-lights-up-with-the-power)
- [Give the Pack-a-Punch another look through its hooks](#give-the-pack-a-punch-another-look-through-its-hooks)
- [A perk bottle of your own](#a-perk-bottle-of-your-own)
- [`chargeshotlevel` outlives the shot](#chargeshotlevel-outlives-the-shot)

## The weapon table is loaded twice

**Players see the client's copy.** The server loads whatever `level._zombie_custom_add_weapons` points at; the client's `zm_usermap.csc` hard-codes `load_weapon_spec_from_table("gamedata/weapons/zm/zm_levelcommon_weapons.csv", 1)` (`:93-96`) and reads no hook, and a second `include_weapon` call in your `.csc` only *adds*. The wallbuy's `Cost:` is filled client-side from the CSC table (`SetWeaponCosts`), the charge server-side from the GSC one — so a weapon only in your GSC table **shows Cost 0 and charges the real price**, and the box's client list diverges from what the server rolls. Fix the client side by overriding `zm_usermap.csc` to point at your table (the override steps are in `SKILL.md`; its line lives in `zm_levelcommon.csv`), and set the GSC pointer **before** `zm_usermap::main()`. (**Verified in the install**; the Cost 0 symptom is corroborated by several community reports. Setting `level.weapon_cost_client_filled = false` before the call makes the server fill the price instead — install-grounded, untested in game.)

## A perk bought and gone a second later: nobody powered its trigger

The points are spent, the bottle is drunk, the perk disappears, and nothing is logged. `vending_trigger_post_think` (`_zm_perks.gsc`) takes the perk back with `perk_pause` when the trigger's `power_on` isn't set, and `perk_machine_think` sets it only on the triggers whose `target` is the perk's `radiant_machine_name`, the second argument of `zm_perks::register_perk_host_migration_params`. So **the names the machine's setup function gives must be that one**: `use_trigger.target` and `perk_machine.targetname`.

Treyarch's `_zm_perk_electric_cherry.gsc` breaks this: it registers `vending_electriccherry`, and its setup function gives Stamin-Up's `vending_marathon`. After the perk's init, and before the machines spawn, give `level._custom_perks[ "specialty_electriccherry" ].perk_machine_set_kvps` a function of your own that sets `vending_electriccherry` (seen in game, before and after). The same file also gives the perk Widow's Wine's hint, `&"ZOMBIE_PERK_WIDOWSWINE"`, and a placeholder price: set its `.cost` and `.hint_string` too.

For another perk, compare the two names first: they sit in its `_zm_perk_<name>.gsc`.

## A perk of your own stops the game as it is drunk

`pair 'undefined' and '1' has unmatching types 'undefined' and 'int'`, from `give_perk`: it adds one to the player's stat `<perk>_drank`, which `_zm_stats.gsc` creates only for the perks it names, one line each. Create yours on connect (seen in game):

```gsc
self globallogic_score::initPersStat( "specialty_myperk_drank", false );
```

Grep your perk's `specialty_` name in `_zm_stats.gsc` first: `specialty_electriccherry` has its line there, `specialty_phdflopper` (`_zm_perks.gsh`) doesn't.

## Quick Revive in solo: its machine leaves, and it has its own power

- **After the third solo purchase, `revive_solo_fx` (`_zm_perk_quick_revive.gsc`) lifts the machine, calls `level.custom_vibrate_func( machine )` if it is set, waits for `movedone`, and the machine is then gone.** A thread of yours that waits for the same `movedone` wakes on a deleted entity, and its first `self.origin` stops the game with `type undefined is not a vector, param 2`. Let nothing wait on that machine, and don't keep `trigger.machine`: read it again each time. To have it go dark where it stands, move it under the floor from the hook, `machine MoveTo( machine.origin - ( 0, 0, 600 ), 0.5 );`, and the smoke plays down there too (seen in game).
- **A normal test never gets that far.** `level flag::set( "solo_revive" )` plays the departure at once: a state that comes late in a game is best forced by its flag.
- **It is powered from the start in solo.** `level.initial_quick_revive_power_off = true`, set before `start_zombie_round_logic`, makes it wait for `revive_on`. The power switch then doesn't send it: `standard_powered_items` has filed the machine as already powered, and `global_power` only calls what isn't. Send `level notify( "revive_on" )` yourself once the flag `power_on` is set (seen in game).

## A hidden machine still lights up with the power

`Hide()` on a perk machine, or a model kept under the map until a quest gives it, doesn't stop the light, the shake and the hum from starting where it stands: the power goes through `level.powered_items`. After `start_zombie_round_logic`, find the item whose `target` is the machine's trigger and take it out with `zm_power::remove_powered_item( item )`. When the machine comes out and the power is on, `level notify( alias + "_on" )`, the alias being the one the perk registers (seen in game).

A machine moved by script also needs its cut in the navmesh moved: **t7kb:zombies-ai**.

## Give the Pack-a-Punch another look through its hooks

Keep `_zm_pack_a_punch.gsc`, its price, its wait and its triggers, and replace only what is seen, from a system's init (seen in game with an animated model in place of the machine):

| Hook | What it gets |
|---|---|
| `level.pap_zbarrier_state_func` | every state in place of the stock animations, `self` the zbarrier: `initial`, `power_off`, `power_on`, `powered`, `take_gun`, `eject_gun`, `leaving`, `arriving`. The pieces are hidden just before |
| `zm_pap_util::set_move_in_func`, `set_move_out_func` | the moves of the weapon. The stock script waits for the first to return, and threads the second |
| `zm_pap_util::set_interaction_trigger_radius` | the size of the trigger, 40 at least |
| `level.pack_a_punch.custom_deny_func` | `self` the player who can't pay |
| `level.pack_a_punch.custom_power_think` | runs in place of the stock power logic, `self` the trigger: what keeps the machine shut until an event |

The trigger is notified `pap_taken`, `pap_timeout` or `pap_player_disconnected` when the weapon goes. With `custom_power_think`, the power still sends `Pack_A_Punch_on`, which makes the trigger usable: wait for it, then `TriggerEnable( false )` until your event.

Centre the weapon on your model by `GetMins()` and `GetMaxs()`, and try a pistol as well as a rifle: a place tuned on one hangs the other beside it.

## A perk bottle of your own

- **`FreezeControls( true )` before the bottle is in hand blocks the weapon switch**, and the perk is never given. Freeze once `GetCurrentWeapon()` is the bottle (seen in game).
- **`level._custom_perks[ perk ].perk_bottle_weapon` is read twice**, to give the bottle and to take it back (`perk_give_bottle_begin`, `perk_give_bottle_end`). If you change it for each buyer, keep the machine shut until the first one has drunk, or that bottle is never taken away (read in the script).

## `chargeshotlevel` outlives the shot

On a weapon with `fireType` `Charge Shot`, `self.chargeshotlevel` keeps its value after the shot, until the next charge begins. A script that reads it on the next press takes a tap for a full charge. Test `self AttackButtonPressed()` with it, and count a charge only once the level has read 1 since the press (measured in game).
