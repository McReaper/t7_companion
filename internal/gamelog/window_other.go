//go:build !windows

package gamelog

// processWindows: the game and its dialogs run only on Windows.
func processWindows(int) []window { return nil }
