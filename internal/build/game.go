package build

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/gamelog"
)

// bo3AppID is Black Ops III's Steam app id.
const bo3AppID = "311210"

// How the run stage watches the game it starts, as variables so tests can
// wait less. It counts as launched once it stays up gameStartup: without Steam
// attached it shows "you must launch Steam" and exits at once. Meanwhile it
// looks every gamePoll for a dialog of the game's: the game shows a fatal
// error in one and asks its questions in one (safe mode after a crash), and
// waits on it either way. What the game does next is the watcher's
// (gamelog.Watcher, t7kb watch).
var (
	gameStartup = 8 * time.Second
	gamePoll    = time.Second
)

// gameDialogs are what a process's dialogs say; a variable so tests can open one.
var gameDialogs = gamelog.DialogErrors

// runGame starts the game and watches its start: the stage fails if it exits or
// opens a dialog before gameStartup passes. The game keeps running either way,
// unless the build is cancelled meanwhile.
func runGame(ctx context.Context, game string, args []string) StageResult {
	start := time.Now()
	exe := filepath.Join(game, "BlackOps3.exe")
	if why := steamRefusal(exe); why != "" {
		return StageResult{Name: "run", Errors: []string{why}}
	}
	c := exec.Command(exe, args...)
	c.Dir = game
	c.Env = gameEnv(os.Environ())
	if err := c.Start(); err != nil {
		return StageResult{Name: "run", OK: false, Errors: []string{"could not launch game: " + err.Error()}}
	}
	runsIn(ctx, c.Process.Pid)
	exited := make(chan error, 1)
	go func() { exited <- c.Wait() }()
	sr := watchGame(ctx, c.Process.Pid, exited)
	if ctx.Err() != nil && !sr.OK {
		_ = c.Process.Kill()
	}
	sr.Name, sr.Seconds = "run", round1(time.Since(start).Seconds())
	return sr
}

// watchGame waits on the started game until it opens a dialog, exits, or
// gameStartup passes.
func watchGame(ctx context.Context, pid int, exited <-chan error) StageResult {
	tick := time.NewTicker(gamePoll)
	defer tick.Stop()
	deadline := time.After(gameStartup)
	for {
		select {
		case err := <-exited:
			return gameExit(err)
		case <-ctx.Done():
			return StageResult{Errors: []string{cancelled}}
		case <-deadline:
			return StageResult{OK: true, Note: fmt.Sprintf("launched BlackOps3.exe: it stayed up its first %s", gameStartup)}
		case <-tick.C:
			if errs := gameDialogs(pid); errs != nil {
				return StageResult{Errors: errs}
			}
		}
	}
}

// gameExit says why the game ended at once: Steam refused it.
func gameExit(err error) StageResult {
	how := ""
	if err != nil {
		how = " (" + err.Error() + ")"
	}
	return StageResult{Errors: []string{"the game exited right after starting" + how + " — is Steam running and signed in? A game it shows \"you must launch Steam\" in closes at once"}}
}

// gameArgs are the Launcher's own run arguments (captured from the stock
// modlauncher.exe starting the game): fs_game is the map's name for a usermap
// too — without it the game never mounts usermaps/<map>/ and +devmap leaves it
// on the main menu. A mod is mounted with fs_game and loaded from the menu, so it
// gets no +devmap.
func gameArgs(name string, isMod bool) []string {
	args := []string{"+set", "fs_game", name}
	if !isMod {
		args = append(args, "+devmap", name)
	}
	return args
}

// gameEnv is the environment the game starts with: Steam starts the mod tools
// Launcher with SteamAppId/SteamGameId set and the game inherits them; started
// from anywhere else, BlackOps3.exe can't attach to the running Steam client and
// refuses with "you must launch Steam to play the game" (verified on a real
// install: the same command runs once SteamAppId=311210 is set).
func gameEnv(env []string) []string {
	out := make([]string, 0, len(env)+2)
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if !strings.EqualFold(k, "SteamAppId") && !strings.EqualFold(k, "SteamGameId") {
			out = append(out, kv)
		}
	}
	return append(out, "SteamAppId="+bo3AppID, "SteamGameId="+bo3AppID)
}
