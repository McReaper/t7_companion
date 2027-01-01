// Package build drives the Black Ops 3 mod-tools build pipeline headlessly —
// gdtdb, cod2map64, radiant_modtools' light bake, linker_modtools, then
// optionally the game — so an agent builds a map or mod without the GUI
// Launcher and gets back a compact per-stage Report instead of the hundreds of
// lines each tool prints. It backs the build MCP tool and `t7kb build`
// (internal/cli/build_mcp.go, build_cmd.go), which must behave identically. It
// is a thin orchestrator: build logic belongs to the mod tools, and this
// package only runs them the way the Launcher does. Run is one of t7kb's three
// side-effecting entry points, with gdt_edit and create: it executes the
// Windows mod tools, and writes what they write.
//
// # Running the tools
//
// Each tool runs with its own directory as working directory, like the
// Launcher: cod2map can't load default_navmesh_settings.json from anywhere
// else and then silently skips the navmesh, and gdtdb ties the asset paths it
// records to its cwd, so a different one makes a Launcher-built gdt.db flag
// every asset as a phantom duplicate. Arguments go through exec, never a
// shell: git-bash/MSYS mangles /update and +medium and misreports native exit
// codes. cod2map exits 0 even when it wrote nothing, so the compile stage
// trusts the .d3dbsp's mtime, and on what it logs as a problem, so its
// verdict is its output and the .errlog beside the map (compilelog.go). The light bake (radiant_modtools -ledSilent)
// detaches and gives no usable exit code: the stage polls for its .led, and
// fails once no radiant_modtools process started since the bake is left to
// write it (light.go).
//
// A tool states a failed assertion in a message box and waits on its answer,
// for ever when nobody is there. So each stage looks at its tool's windows
// while it runs, ends a tool that shows a box, and fails with the box's text
// and the last lines printed before it, which name the asset the tool was at
// (dialog.go). The text is read from the window: the tool also puts it on the
// clipboard, which is the user's.
//
// # The link's verdict
//
// The linker exits non-zero on warnings too, so its exit code is not the
// verdict: every errorlog the link wrote is (zone_source/*/assetinfo, one per
// language pass; linklog.go). An error (^1) fails the stage; warnings (^3) are
// listed, and a link with only warnings built its fastfile. The linker writes a
// zone's neutral errorlog last, after its language pass, so a link that crashed
// wrote none; a mod's zones link one after the other, each judged on its own
// logs, never the zone's before. After a link that
// built, the stage lists what the linker looked up and found in no GDT, read
// from the zone's .deps (zone.MissingLookups): it links on without it and logs
// nothing. A mod links each of core_mod, mp_mod, cp_mod and zm_mod present, in
// that order, as the Launcher does. With FreshXpak the link sets the target's
// .xpak files aside so the linker writes them from scratch (it only ever
// appends), then keeps the new ones, or puts the old ones back after a failed
// link (xpak.go); every link first settles what one that never finished left
// aside, or it would upload with zone/. Its language, unless asked for, is the game's own, read from
// its install (language.go: localization.txt's first line, which the game
// reads at startup, else Steam's manifest), else english: the game loads a
// map's <language>_<map>.ff in its own language and stops on a fatal error
// without it.
//
// # The run stage
//
// It starts BlackOps3.exe with the Launcher's own arguments (gameArgs) and
// Steam's app id in its environment (gameEnv), each saying why, and counts the
// game launched once it stays up 8 s: a game that can't attach to Steam exits
// at once. Where the executable imports Steam's library, the stage first looks
// for a live steam.exe with someone signed in, and without one fails and starts
// nothing (steam.go); the Microsoft Store's edition doesn't import it. Its dvars are Options.Dvars over, with LauncherDvars, the ones
// saved in the Launcher's Dvars dialog (the Windows registry,
// dvars_windows.go), then Options.Modvars, the ones the map's own script reads
// (dvars.go says why they are apart). Meanwhile it watches the game (game.go):
// the game shows its fatal errors, and asks its questions (safe mode after a
// crash), in a message box, and waits on it, so a dialog of its process fails
// the stage with what it says, and the last lines of the console the game
// opens beside a fatal error. internal/gamelog reads the dialogs, and its
// Watcher has what the game does after its start, the load included: a run
// ends long before. The game keeps running whatever the stage says.
//
// The game says the rest in console_mp.log, written only with the logfile
// dvar, so the stage sets logfile 2 unless the run sets logfile itself and
// names the log it wrote in its note. Reading it is internal/gamelog's, which
// the game_log tool serves: what a run's log holds comes as the game plays,
// long after the watch, so it is read when someone asks.
//
// # In the background
//
// A build takes minutes to half an hour, longer than an agent should wait on
// one call, so build starts it by default (Start) in a detached t7kb process
// (Resume) and answers at once; wait runs it in the call (RunTracked). Either
// way it keeps a State, one JSON file per install and target in the user's
// cache folder, rewritten whole at each stage: the stages planned, the one
// running, the report of those ended, done; and the plan (stageplan.go): each
// stage's settings, its process while it runs, and what it took the last time
// it ended well with those settings, which the next build's state takes over.
// Three processes read it, none
// sharing the others' memory: the build's own, the MCP server answering
// status, and the watch. It outlives the build, so its verdict stays readable,
// and it holds the target: a build of a target whose state is neither done
// nor lost is refused, under a lock file beside the state, so two sessions
// starting a target at once can't both have it. Start writes it as starting
// (pid 0) and the spawned process writes its own pid at once; a state whose
// process ended, or still without a pid after startGrace, is lost, and its
// target free again: a process of that pid that started after the build could
// is another program's. A state that can't be parsed counts as none. Cancel
// asks through a file beside the state, which the build's process looks for:
// it ends the tool it runs itself, so what a stage settles after a failure
// (the .xpak files set aside) is settled, and no pid read from a file is ever
// ended.
//
// # Watching builds
//
// A RecordWatcher (t7kb watch, which the t7kb plugin runs) says each
// build the mod tools run, from the Launcher, t7kb or a hand, from the records
// their tools write: no build reports to it. A link writes, per pass, its
// zone's .deps under <usermaps|mods>/<name>/zone_source/*/assetinfo, and an
// errorlog beside it when it has errors or warnings; a link that stops before
// it finishes (a fatal error, a crash, a stop) leaves that .deps as
// .deps.partial and writes no errorlog, its error only in the output of what
// ran it, the Launcher's console; a compile writes the .errlog beside the
// map when it places problems, a .lin when the map leaks (and still compiles
// on), and its .d3dbsp under share/raw/maps last, an ents-only compile too,
// so a compile whose .d3dbsp is older than its records stopped before it
// finished; one that stops before writing a record, as on a clean map, says
// nothing. A tool stopped on a message box never quits, so its box is said
// as it opens, and the tool is left to the mapper who started it; a Radiant's
// only for a failed assertion, as its other boxes are questions to the mapper
// (dialog.go). A build is said once its tool's process has quit and its records
// have stayed as they are for Settle (a mod links its zones one linker after
// the other), from the verdicts the stages use: a compile's leak and placed
// problems, and that it stopped, and nothing for a compile with none; a
// link's errors, or that it stopped, each time.
// A link that built is said each time, so an agent waiting on a build hears
// it is done; as each line wakes the agent, it names only what its target's
// last link didn't have (the warnings and the assets it named that are in no
// GDT), counts the rest, and says it built again after a link that broke.
// After a usermap's link that built,
// whoever ran it, it says once per bake when the map's .led is more than 2 s
// older than its .d3dbsp: the game lights the map from the last bake, so what
// a compile since brought in (a light, an emissive, a probe) shows as that
// bake left it. The last link before the watch is
// read from disk at its start: the errorlogs and .deps.partial written since
// the newest .deps under all/assetinfo, as every link runs that
// language-neutral pass first and a language pass only an earlier link ran
// keeps its records; its lookups in no GDT are left unknown, so the first
// link names them. Records older than the watch are not news otherwise. A build
// t7kb ran is said once more as it ends, from its State: its stages, or the
// stage that failed and its first errors, or, when its process ended first,
// that it stopped; its link is the last one all the same. Each of its stages
// is said as it starts too. A line on it is about "build:<target>" first, then
// the target: the plugin hands it to the session that started the build, which
// waits for it, though another works on that target since.
package build
