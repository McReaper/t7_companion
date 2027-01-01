//go:build !windows

package game

// Find: the game runs on Windows only.
func Find() (Window, int) { return nil, 0 }
