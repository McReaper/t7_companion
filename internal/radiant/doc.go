// Package radiant drives a running Radiant through the T7RadiantBridge plugin
// (github.com/McReaper/t7_radiant_bridge, whose PROTOCOL.md this client
// speaks, protocol 1), and starts one on a map. Every map edit goes through
// Radiant, never through the .map file: the user's Radiant keeps the map in
// memory and would overwrite the file on its next save.
//
// # The connection
//
// Each Radiant with the plugin serves the pipe \\.\pipe\t7_radiant_bridge_<pid>.
// A Client is one connection to it: frames of a 4-byte little-endian length and
// a payload, a header line and a body; hello first, which refuses a plugin
// older than MinPlugin, the first with every command the client sends (the
// protocol's number changes only when a command changes meaning; a new command
// raises the plugin's version). Its requests run in Radiant's main thread one
// after the other, so replies come in request order; a reader goroutine hands
// each to its caller by id, and events to Events. A caller that gives up on a
// reply (its context ended) leaves the request running: closing the connection
// is what drops the requests still queued. While a modal dialog is open,
// everything but hello, state and menus fails with the code busy.
//
// # Machines
//
// A Machine is where the Radiants run: Local is this computer (Windows, the
// pipe opened for overlapped I/O so the reader and a writer don't serialise on
// one handle), and radianttest's Machine is a fake for tests, which run on any
// OS. Connect picks a Radiant by pid, or the only one running.
//
// # Opening a map
//
// Open finds the Radiant to use: the one with the map open already, else the
// only one running (or the one named by pid), which reloads the map — never
// over unsaved changes unless asked, a dialog, or an open prefab. Reload loads
// the map again where it is open, under the same rules, since Radiant keeps a
// prefab as it read it. A Radiant
// running without the bridge gets it first. With no Radiant running it starts
// bin/radiant_modtools.exe on the map from bin/, as the Launcher does, out of
// the caller's job so it outlives the MCP server, has the bridge loaded into
// it, and waits for the bridge and then for the map.
//
// # Loading the bridge
//
// t7kb ships the bridge's MTPlugins plugin beside its binary, in bridge/
// (load.go), and only MTPlugins' host loads it: t7kb loads nothing into
// Radiant itself, since a process writing into another's memory is what
// malware does, and antivirus treats it so.
//
//   - MTPlugins installed (its d3d9.dll proxy in bin/ with RadiantLoader.ini,
//     not turned off) loads its host into every Radiant as it starts: t7kb
//     copies the plugin into bin/plugins/T7RadiantBridge/ when the install's
//     differs, and has the host load it through its control window
//     (WM_COPYDATA, replies in RadiantPlugins.ctl), as MTPlugins' own tools do.
//   - Without it, Open starts no Radiant, and a running one can't get the
//     bridge until it is closed and started again: the error says where
//     MTPlugins is, and the t7kb:setup-or-update skill offers it.
//   - A Radiant still running the standalone bridge an earlier t7kb injected
//     is closed and opened again, unless MTPlugins' host runs in it too (the
//     standalone one then stepped aside): one host only ever runs in a
//     Radiant, or both would hook the same functions of it.
//
// MTPlugins' host resolves menu paths itself, splitting at every /, so an
// entry whose label holds one is listed with its menu but can't be run.
//
// The light stage's headless Radiant (-ledSilent) gets no bridge.
//
// # The console on disk
//
// MTPlugins 1.2.0 hooks the function Radiant prints with, which leaves the
// bridge (2.0.0) no console events, and writes each line to
// bin/plugins/RadiantPlugins.log as "[12:21:51.050 t192372] radiant: ERROR: …",
// the headless bake's too. A ConsoleLog tails it (console.go). What it minds:
//
//   - Every Radiant appends to the one file, and a line gives its thread, not
//     its process: the system says which Radiant a running thread is of, and the
//     lines MTPlugins writes as it starts in one ("host attached …, pid",
//     "main window … (tid …)") say it of an ended one.
//   - No line has a date, so what the file holds when a reader opens it is never
//     news: only what is added after is.
//   - MTPlugins cuts the head of a log grown past a few MB: the last bytes read
//     find the place again. The file is opened for each read, never held.
//   - A line repeated in a row is written once, then "(the last line N more
//     times)". Radiant prints the same error for 270 lights, twice each.
//
// Problems (problems.go) keeps the lines that begin with ERROR or WARNING and
// folds those that differ only by a number or a quoted name, for the watch, a
// bake in Radiant's view and the build's light stage alike. It passes on
// Radiant's own words and judges none; the few left out (noise) say nothing of
// the map.
package radiant
