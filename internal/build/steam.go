package build

import (
	"debug/pe"
	"path/filepath"
	"strings"
)

// steamAPI is the library the Steam edition of the game imports, and the
// Microsoft Store's doesn't (read in both executables).
const steamAPI = "steam_api64.dll"

// steam is what this computer says of its Steam client.
type steam struct {
	runs     bool // a steam.exe runs
	signedIn bool // it has a user, or doesn't say
}

// steamNow reads the Steam client's state; a variable so tests can stand in.
var steamNow = readSteam

// steamRefusal says why the game at exe would stop on Steam's "you must launch
// Steam" dialog, "" when it wouldn't or nothing says: no steam.exe runs, or the
// one that does waits at its sign-in window. Only an executable that imports
// Steam's library is held to it.
func steamRefusal(exe string) string {
	if !importsSteam(exe) {
		return ""
	}
	switch s := steamNow(); {
	case !s.runs:
		return "Steam isn't running, and this copy of the game stops without it: nothing was started. Ask the user to open Steam and sign in, then run again"
	case !s.signedIn:
		return "Steam is open but nobody is signed in (it waits at its sign-in window, or is still starting), and this copy of the game stops without it: " +
			"nothing was started. Ask the user to sign in, then run again"
	}
	return ""
}

// importsSteam reports whether the executable imports Steam's library; false
// for one that can't be read, which starting it then judges.
func importsSteam(exe string) bool {
	f, err := pe.Open(filepath.Clean(exe))
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	symbols, _ := f.ImportedSymbols() // each as name:library
	for _, s := range symbols {
		if _, lib, _ := strings.Cut(s, ":"); strings.EqualFold(lib, steamAPI) {
			return true
		}
	}
	return false
}
