Detail for **t7kb:debugging** (`plugin/skills/debugging/SKILL.md`) — pictures of the running game at the cameras you choose, so that you check in game what Radiant can't show. Read the parent skill first.

Contents:

- [What only the game shows](#what-only-the-game-shows)
- [The camera script: it follows a dvar, with no link per picture](#the-camera-script-it-follows-a-dvar-with-no-link-per-picture)
- [The pictures](#the-pictures)
- [Filming an animation in slow motion](#filming-an-animation-in-slow-motion)
- [Giving the focus back after a launch](#giving-the-focus-back-after-a-launch)
- [What spoils a picture](#what-spoils-a-picture)

Everything here was linked and run on the Steam version, the game behind other windows.

## What only the game shows

`t7kb:map_view` pictures Radiant's 3D view, which draws LOD0 only, no occlusion culling and another shader in place of a custom one. Use the game for low LODs, a room that goes flat grey (Umbra, **t7kb:mapping**), custom shaders, water depth, particle clouds, and an effect's real speed and brightness.

Ask before you **start** the game, once a session. When it is already open, ask only if its window is in front: the mapper is playing.

## The camera script: it follows a dvar, with no link per picture

Save it as `usermaps/<map>/scripts/zm/view_live.gsc`. In the map's `.gsc`: `#using scripts\zm\view_live;`, and `level thread view_live::main();` after `zm_usermap::main()`. In its `.zone`: `scriptparsetree,scripts/zm/view_live.gsc`. Then one link, no compile and no bake. Take the three lines out before you hand a build over: on a usermap a devblock would never run, so nothing else switches it off.

```c
#using scripts\shared\flag_shared;

#insert scripts\shared\shared.gsh;

#namespace view_live;

// level thread view_live::main();  after zm_usermap::main(). Then, with t7kb:game_command or in the console:
//   /modvar t7kb_view 0 -448 60 0 45        x y z pitch yaw
function main()
{
	ModVar( "t7kb_view", "" );      // ModVar, not SetDvar: the console can't change a dvar SetDvar made
	level flag::wait_till( "initial_blackscreen_passed" );
	SetDvar( "ai_disableSpawn", "1" );
	player = GetPlayers()[0];
	player EnableInvulnerability();
	player FreezeControls( true );
	player Hide();
	player SetClientUIVisibilityFlag( "hud_visible", 0 );
	view = GetDvarString( "t7kb_view", "" );
	IPrintLnBold( "T7KBVIEW ready" );
	while ( true )
	{
		now = GetDvarString( "t7kb_view", "" );
		if ( now != view )
		{
			view = now;
			at = StrTok( now, " " );
			if ( at.size == 5 )
			{
				eye = ( Float( at[0] ), Float( at[1] ), Float( at[2] ) );
				angles = ( Float( at[3] ), Float( at[4] ), 0 );
				player CameraSetPosition( eye, angles );
				player CameraActivate( true );
				WAIT_SERVER_FRAME;
				player CameraSetPosition( eye, angles );
				// no message here: it would be in the picture
			}
		}
		wait 0.1;
	}
}
```

Then, for each picture, `t7kb:game_command` with `modvar t7kb_view <x> <y> <z> <pitch> <yaw>`, and `t7kb:game_view`. Where the mapper took a screenshot, `viewpos` gives those numbers. In game a positive pitch looks down: turn the sign of a `map_view` camera's, where it looks up.

## The pictures

`t7kb:game_view` copies the game's window alone, behind the others too, and gives one sheet: `count` pictures, `every` so many seconds, from now or from the moment a line of the log holds `after`. The game must run windowed or borderless, `FullScreenMode` 0 or 2 in `players/config.ini`, which `+set` doesn't change: an exclusive fullscreen comes out black.

Right after `t7kb:game_restart` the picture is black too: the map has loaded, and its opening fade takes 5 to 8 s more. Wait for the script's own line, `after` `T7KBVIEW ready`.

Without t7kb: `PrintWindow` with `PW_RENDERFULLCONTENT` on the window of class `CoDBlackOps`. **Never copy the screen**: another application's notification ends up in the picture.

## Filming an animation in slow motion

1. Have the script play it in a loop in front of the camera, and print a line of its own at each start: `IPrintLn( "T7KBVIEW anim" );`. Link, then `t7kb:game_restart`.
2. `t7kb:game_command` with `timescale 0.2`: everything runs five times slower, `wait` included.
3. `t7kb:game_view` with `after` `T7KBVIEW anim`, `count` 12, `every` 0.5: a picture per tenth of a second of the animation. Each caption's time is the real one: times 0.2 for the animation's.
4. Too coarse at the moment that matters: a lower `timescale`, or a smaller `every`.
5. `timescale 1` when done.

## Giving the focus back after a launch

The game can take the focus when it starts, even with `SW_SHOWNOACTIVATE`. Watch the foreground window from the launch on, and when it is the game's:

1. `ShowWindow( game, SW_MINIMIZE )`: Windows activates the window that had the focus (`SW_SHOWMINNOACTIVE` doesn't do it).
2. Once the game isn't in front any more, `ShowWindow( game, SW_SHOWNOACTIVATE )`, then `SetWindowPos` with `HWND_BOTTOM` and `SWP_NOACTIVATE`.

It goes on drawing at the back, where `t7kb:game_view` and `t7kb:game_command` work. A reload doesn't take the focus again.

## What spoils a picture

- **A `CameraSetPosition` before `CameraActivate( true )` is ignored**: call it again after, as the script does.
- **The camera moves, the player doesn't**: what depends on where the player stands (a cloud, a zone, a streamed area) stays where they were. `SetOrigin` them under the camera, on a floor found with `BulletTrace`, only when its `fraction` is between 0 and 1, or they fall out of the map.
- **Zombies walk in**: `ai_disableSpawn` stops new ones; `Kill()` those of `GetAITeamArray( "axis" )`.
- **An `IPrintLnBold` stays on screen for about 5 s**, and `hud_visible` doesn't hide it: wait, then take every picture. `cg_draw2D 0` hides nothing.
- **The open console is in the picture.** `t7kb:game_command` closes it after its line.
- **An effect takes a few seconds to settle.** For a fast one, `timescale 0.25`.
