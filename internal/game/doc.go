// Package game reaches the game the user has open from outside: it copies its
// window's picture and types in its console. It backs game_view, game_restart
// and game_command (internal/cli/game_live.go). Starting the game is
// internal/build's; what its log says, internal/gamelog's. Nothing is loaded
// into the game's process, no file of the map is written, and nothing judges a
// picture: a tool gives the agent what the game shows and says.
//
// # The window
//
// Everything goes through one Window, which tests stand in for (gametest's fake window): the window of
// class CoDBlackOps of a BlackOps3.exe that still has a thread (a game that
// crashed can stay listed without one). PrintWindow with
// PW_RENDERFULLCONTENT copies what it draws whatever covers it, but not in
// exclusive fullscreen, which comes out black, nor minimised. Never fall back to
// a copy of the screen: what covers the game would be in the picture.
//
// # Pictures taken halfway through a frame
//
// PrintWindow sometimes copies the window before the frame is done: all of the
// picture, or the 16-pixel tiles the graphics card had finished, comes out some 16
// levels brighter, as much in red, green and blue. Only the pictures taken around it
// tell (series.go), so a picture with time to spare before the next gets a witness,
// taken at once.
//
// # The console
//
// It takes window messages without the focus, its key by scan code 0x29. The
// key toggles, and a map load closes the console, so nothing says whether it
// is open; but the log echoes each line it takes, as `]/line`. A line that does
// nothing is typed until its echo comes, the key pressed between two tries
// (console.go), and the console is closed again after the line, or it would be in
// the next picture. All of it needs the log: a game started without logfile can be
// pictured, not typed to.
package game
