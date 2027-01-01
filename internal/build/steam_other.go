//go:build !windows

package build

// readSteam: the game runs on Windows only.
func readSteam() steam { return steam{runs: true, signedIn: true} }
