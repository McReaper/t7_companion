package game

import "image"

// Window is the open game's window, which every tool goes through: nothing is
// loaded into the game, and the desktop's other windows are never read.
type Window interface {
	// PID is the game's process.
	PID() int
	// Front reports whether it is the window the user works in.
	Front() bool
	// Minimised reports whether it is, which leaves it nothing to draw.
	Minimised() bool
	// ConsoleKey presses the key above Tab, which opens and closes the console.
	ConsoleKey() error
	// Type types text in the console, then Enter.
	Type(text string) error
	// Picture copies what the game draws, its frame and title left out,
	// whatever covers it.
	Picture() (*image.RGBA, error)
}
