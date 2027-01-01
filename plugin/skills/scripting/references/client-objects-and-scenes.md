# Objects the client draws, and scenes that lay the player down

Referenced from `plugin/skills/scripting/SKILL.md`. Read that file first. Each trap here gives no error. All were seen in game on a usermap, solo, unless a line says otherwise.

## A server model sits up to half a unit off on the client

The position of a server `script_model` reaches the client rounded to whole units; its angles don't (measured in CSC on eight placed models: `43.39` read `43`, `6.57` read `7`). A bottle sinks into its table, and a glowing shell laid over a map model goes behind it. Place a `script_struct`, and have the client make the model at `struct.origin`, exact on both sides: that is how Treyarch's `_zm_weapons.csc` hangs its wall weapons. What the server must still say goes by clientfields, on a `tag_origin` if the object travels.

## Hand an object from the server to the client on one signal

Two `wait`s of the same length, one in GSC and one in CSC, don't end together. Set a clientfield when the server's part is done, and let the client start from its callback. A client model takes a frame or two to appear: hide the server's 0.15 s after the signal, the two being in the same place.

## A player's clientfield set with a teleport never arrives

Set on the same frame as `SetOrigin` or a respawn, a `toplayer` field doesn't reach the client. Put the state in a `world` field, which belongs to no entity, or set the player's a few frames later.

## A speed worked out between two frames changes with the frame rate

A sound or an effect triggered by an acceleration, taken from one client frame to the next, stops coming at another frame rate or under `timescale`. Read `self GetVelocity()` every 50 ms of `GetServerTime( localClientNum )` instead.

## `RotatePitch` turns a model that stands at 90 of pitch the wrong way

A lever or a door from another tool often has angles such as `90 -90 0`. At 90 of pitch, yaw and roll are the same turn, and the engine doesn't keep the split Radiant shows, so the part turns flat against the wall. Turn a hinge with plain angles instead:

```gsc
hinge = util::spawn_model( "tag_origin", lever.origin, VectorToAngles( AnglesToUp( lever.angles ) ) );
lever LinkTo( hinge );
hinge RotatePitch( 120, 0.6 );
```

Take as forward the axis the part should swing along. A test that only checks the flag the lever sets doesn't see this: look at the part moving, from the side.

## A player whose camera is on the floor is out of the map, and dies for it

Held on a tag with `PlayerLinkToAbsolute`, the player's origin is some 60 units under the eyes. A scene that lays them on the floor puts that origin under the map, and `player_out_of_playable_area_monitor` (`_zm.gsc`) checks it every few seconds: it calls `DisableInvulnerability()`, then does `self.health + 1000` of damage (read in the script). For the length of the scene, give `level.player_out_of_playable_area_monitor_callback` a function that returns `false` for that player: the monitor asks it before it acts.

## `PlayerLinkToAbsolute` shows the tag's roll the other way round

A tag rolled 65° to the right is seen rolled 65° to the left; pitch and yaw are right. Under ten degrees nobody notices. Negate the roll in the anim.
