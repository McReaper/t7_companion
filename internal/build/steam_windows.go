package build

import (
	"golang.org/x/sys/windows/registry"

	"github.com/McReaper/t7_companion/internal/process"
)

// readSteam looks for a live steam.exe first: once Steam has closed, the
// registry still holds the pid and the user of its last run. While it runs,
// ActiveUser is 0 until someone is signed in (both seen on a real install).
func readSteam() steam {
	if !process.Runs("steam.exe") {
		return steam{}
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam\ActiveProcess`, registry.QUERY_VALUE)
	if err != nil {
		return steam{runs: true, signedIn: true}
	}
	defer func() { _ = k.Close() }() // a read-only key
	user, _, err := k.GetIntegerValue("ActiveUser")
	return steam{runs: true, signedIn: err != nil || user != 0}
}
