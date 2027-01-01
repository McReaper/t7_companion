// Package gametest stands in for the open game: a window whose console echoes
// in a log as the engine does, so the tools that drive the game are tested
// without it, on any system.
package gametest

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"testing"
)

// PID is the stand-in's process.
const PID = 7

// Window is a game.Window over a log file.
type Window struct {
	T          testing.TB
	Log        string // the console_mp.log it writes
	Open       bool   // the console is open
	Deaf       bool   // it takes no line, as in a menu that holds the keyboard
	InFront    bool
	Iconic     bool
	PictureErr error
	Typed      []string                // every line but the probes
	Keys       int                     // how many times the console's key was pressed
	Answer     func(line string)       // what the game does with a line, after its echo
	Draw       func(n int) *image.RGBA // the n-th picture, from 1; gray without it
	taken      int
}

// Say adds lines to the log, as the engine writes them.
func (w *Window) Say(lines ...string) {
	w.T.Helper()
	f, err := os.OpenFile(w.Log, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		w.T.Fatal(err)
	}
	defer f.Close()
	for _, l := range lines {
		fmt.Fprintf(f, "[  12345][         ]  %s\r\n", l)
	}
}

func (w *Window) PID() int        { return PID }
func (w *Window) Front() bool     { return w.InFront }
func (w *Window) Minimised() bool { return w.Iconic }

func (w *Window) ConsoleKey() error {
	w.Keys++
	w.Open = !w.Open
	return nil
}

func (w *Window) Type(text string) error {
	if !w.Open || w.Deaf {
		return nil
	}
	w.Say("]" + text)
	if len(text) > 10 && text[:10] == "/t7kb_ping" {
		w.Say(`Unknown command "t7kb_ping"`)
		return nil
	}
	w.Typed = append(w.Typed, text)
	if w.Answer != nil {
		w.Answer(text)
	}
	return nil
}

func (w *Window) Picture() (*image.RGBA, error) {
	w.taken++
	if w.PictureErr != nil {
		return nil, w.PictureErr
	}
	if w.Draw != nil {
		return w.Draw(w.taken), nil
	}
	return Plain(64, 48, 100), nil
}

// Plain is a picture of one gray.
func Plain(w, h int, gray uint8) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, color.RGBA{gray, gray, gray, 255})
		}
	}
	return img
}
