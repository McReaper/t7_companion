Detail for **t7kb:debugging** (`plugin/skills/debugging/SKILL.md`) — pictures of the running game at the cameras you choose, so that you check in game what Radiant can't show. Read the parent skill first.

Contents:

- [What only the game shows](#what-only-the-game-shows)
- [The camera script: it follows a dvar, with no link per picture](#the-camera-script-it-follows-a-dvar-with-no-link-per-picture)
- [The capture: the game's window, never the screen](#the-capture-the-games-window-never-the-screen)
- [Typing in the game's console without its focus](#typing-in-the-games-console-without-its-focus)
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

// level thread view_live::main();  after zm_usermap::main(). Then, in the console or by window messages:
//   /modvar t7kb_view 0 -448 60 0 45        x y z pitch yaw
function main()
{
	ModVar( "t7kb_view", "" );      // ModVar, not SetDvar: the console can't change a dvar SetDvar made
	ModVar( "t7kb_ping", "" );
	level flag::wait_till( "initial_blackscreen_passed" );
	SetDvar( "ai_disableSpawn", "1" );
	player = GetPlayers()[0];
	player EnableInvulnerability();
	player FreezeControls( true );
	player Hide();
	player SetClientUIVisibilityFlag( "hud_visible", 0 );
	view = GetDvarString( "t7kb_view", "" );
	ping = GetDvarString( "t7kb_ping", "" );
	IPrintLnBold( "T7KBVIEW ready" );
	while ( true )
	{
		now = GetDvarString( "t7kb_ping", "" );
		if ( now != ping )
		{
			ping = now;
			IPrintLnBold( "T7KBVIEW ping " + now );      // the console is open. On screen for about 5 s
		}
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

Then, for each picture, `/modvar t7kb_view <x> <y> <z> <pitch> <yaw>` in the console, and a capture: about 2 s. Where the mapper took a screenshot, `viewpos` in the console gives those numbers. In game a positive pitch looks down: turn the sign of a `map_view` camera's, where it looks up.

## The capture: the game's window, never the screen

```powershell
# One picture every -Every seconds, as <OutDir>\<seconds>.jpg, until -TimeoutSec. The game must run windowed or in a
# borderless window (players\config.ini FullScreenMode 0 or 2): an exclusive fullscreen comes out black.
param([Parameter(Mandatory = $true)][string]$OutDir, [int]$TimeoutSec = 120, [double]$Every = 1.0)
Add-Type -AssemblyName System.Drawing
Add-Type -Namespace Cap -Name Win -MemberDefinition @'
[DllImport("user32.dll")] public static extern bool GetWindowRect(System.IntPtr h, out RECT r);
[DllImport("user32.dll")] public static extern bool PrintWindow(System.IntPtr h, System.IntPtr dc, uint flags);
public struct RECT { public int Left, Top, Right, Bottom; }
'@
New-Item -ItemType Directory -Force $OutDir | Out-Null
$started = Get-Date
while (((Get-Date) - $started).TotalSeconds -lt $TimeoutSec) {
    $game = Get-Process BlackOps3 -ErrorAction SilentlyContinue |
        Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
    if ($game) {
        $r = New-Object Cap.Win+RECT
        [Cap.Win]::GetWindowRect($game.MainWindowHandle, [ref]$r) | Out-Null
        $bmp = New-Object System.Drawing.Bitmap ($r.Right - $r.Left), ($r.Bottom - $r.Top)
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        $dc = $g.GetHdc()
        $ok = [Cap.Win]::PrintWindow($game.MainWindowHandle, $dc, 2)    # 2: PW_RENDERFULLCONTENT
        $g.ReleaseHdc($dc)
        if ($ok) { $bmp.Save((Join-Path $OutDir ("{0:0000.00}.jpg" -f ((Get-Date) - $started).TotalSeconds)), [System.Drawing.Imaging.ImageFormat]::Jpeg) }
        $g.Dispose(); $bmp.Dispose()
    }
    Start-Sleep -Milliseconds ([int]($Every * 1000))
}
```

The game must run windowed or borderless: `FullScreenMode` 0 or 2 in `players/config.ini`, which `+set` doesn't change. **Never fall back to a copy of the screen**: another application's notification ends up in the picture.

## Typing in the game's console without its focus

`SendMessageTimeout` to the window of class `CoDBlackOps` (from PowerShell, `FindWindow( 'CoDBlackOps', [NullString]::Value )`: with `$null` it finds nothing), once `T7KBVIEW ready` is in the log: typed into while it loaded the map, the game crashed once.

1. `WM_KEYDOWN` and `WM_KEYUP` with the scan code `0x29` in `lParam`, the key above Tab (`VK_OEM_7` on a French keyboard, `VK_OEM_3` on a US one).
2. `WM_CHAR` for each character. **The line starts with `/`**, or nothing runs.
3. `WM_KEYDOWN` and `WM_KEYUP` of Enter.

**The key toggles the console, and a reload closes it**, so ask for its state: send `/modvar t7kb_ping <number>`, which the script prints. If the number isn't in `console_mp.log` after 1.5 s, press the key and ask again. Only the running map answers: after a game over, back in the menu, no ping comes back.

## Giving the focus back after a launch

The game takes the focus when it starts, even with `SW_SHOWNOACTIVATE`. Watch the foreground window from the launch on, and when it is the game's:

1. `ShowWindow( game, SW_MINIMIZE )`: Windows activates the window that had the focus (`SW_SHOWMINNOACTIVE` doesn't do it).
2. Once the game isn't in front any more, `ShowWindow( game, SW_SHOWNOACTIVATE )`, then `SetWindowPos` with `HWND_BOTTOM` and `SWP_NOACTIVATE`.

It goes on drawing at the back, where the capture and the console work. A reload doesn't take the focus again.

## What spoils a picture

- **A `CameraSetPosition` before `CameraActivate( true )` is ignored**: call it again after, as the script does.
- **The camera moves, the player doesn't**: what depends on where the player stands (a cloud, a zone, a streamed area) stays where they were. `SetOrigin` them under the camera, on a floor found with `BulletTrace`, only when its `fraction` is between 0 and 1, or they fall out of the map.
- **Zombies walk in**: `ai_disableSpawn` stops new ones; `Kill()` those of `GetAITeamArray( "axis" )`.
- **An `IPrintLnBold` stays on screen for about 5 s**, and `hud_visible` doesn't hide it: ping once, wait, then take every picture. `cg_draw2D 0` hides nothing.
- **The open console is in the picture**: close it before each capture.
- **An effect takes a few seconds to settle.** For a fast one, `timescale 0.25`.
