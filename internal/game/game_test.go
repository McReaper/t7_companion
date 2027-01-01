package game

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/game/gametest"
	"github.com/McReaper/t7_companion/internal/gamelog"
)

// console is a stand-in's console, with short waits.
func console(t *testing.T) (*gametest.Window, Console) {
	t.Helper()
	e, p, q, a := echoWait, logPoll, quiet, answerMax
	t.Cleanup(func() { echoWait, logPoll, quiet, answerMax = e, p, q, a })
	echoWait, logPoll, quiet, answerMax = 60*time.Millisecond, time.Millisecond, 40*time.Millisecond, 400*time.Millisecond
	w := &gametest.Window{T: t, Log: filepath.Join(t.TempDir(), gamelog.LogName)}
	w.Say("logfile opened", "a line from before")
	f, err := gamelog.Follow(w.Log)
	if err != nil {
		t.Fatal(err)
	}
	return w, Console{Window: w, Log: f}
}

func texts(lines []gamelog.Line) []string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Text)
	}
	return out
}

func TestRunTypesALineInTheConsoleWhetherOrNotItWasOpen(t *testing.T) {
	for _, open := range []bool{false, true} {
		w, c := console(t)
		w.Open = open
		w.Answer = func(string) { w.Say(`"timescale" is: "1^7"`) }
		got, err := c.Run(context.Background(), "/timescale")
		if err != nil || !slices.Equal(texts(got), []string{`"timescale" is: "1^7"`}) || !slices.Equal(w.Typed, []string{"/timescale"}) {
			t.Errorf("open %v: %v %v, typed %q", open, texts(got), err, w.Typed)
		}
		if w.Open {
			t.Errorf("open %v: the console is left open, and would be in the next picture", open)
		}
	}
}

func TestRunStopsListeningToALogThatRepeatsItself(t *testing.T) {
	w, c := console(t)
	answerMax = 10 * time.Second
	stop := make(chan struct{})
	w.Answer = func(string) {
		go func() {
			for {
				select {
				case <-stop:
					return
				case <-time.After(2 * time.Millisecond):
					w.Say("spawn prevented")
				}
			}
		}()
	}
	start := time.Now()
	got, err := c.Run(context.Background(), "/noisy")
	close(stop)
	if err != nil || len(got) == 0 || time.Since(start) > 5*time.Second {
		t.Errorf("%d lines in %s, %v", len(got), time.Since(start), err)
	}
	time.Sleep(20 * time.Millisecond) // its last line, before the folder goes
}

func TestAConsoleThatTakesNothingIsLeftAsItWas(t *testing.T) {
	w, c := console(t)
	w.Deaf = true
	if _, err := c.Run(context.Background(), "/quit"); !errors.Is(err, errConsole) {
		t.Errorf("got %v", err)
	}
	if w.Open || w.Keys != probes || w.Typed != nil {
		t.Errorf("open %v after %d presses, typed %q", w.Open, w.Keys, w.Typed)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Run(ctx, "/quit"); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	if err := os.Remove(w.Log); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Load(context.Background(), "/devmap a"); err == nil {
		t.Error("no log to read the echo in")
	}
}

func TestLine(t *testing.T) {
	for in, want := range map[string]string{"viewpos": "/viewpos", " /timescale 0.2 ": "/timescale 0.2", `\cg_fov`: "/cg_fov"} {
		if got, err := Line(in); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", " / ", "a\nquit"} {
		if got, err := Line(in); err == nil {
			t.Errorf("%q gave %q", in, got)
		}
	}
}

func TestTakeReplacesOrLeavesOutTheSpoiledPictures(t *testing.T) {
	w, _ := console(t)
	w.Draw = func(n int) *image.RGBA { // with a witness each: 1 and 2 are picture 1's, 3 and 4 picture 2's
		if n == 3 {
			return gametest.Plain(64, 48, 116)
		}
		return gametest.Plain(64, 48, 100)
	}
	s, err := Take(context.Background(), w, 3, 30*time.Millisecond, 64)
	if err != nil || len(s.Shots) != 3 || !slices.Equal(s.Replaced, []int{2}) || s.Dropped != nil {
		t.Fatalf("with time for a witness: %d shots, replaced %v, dropped %v, %v", len(s.Shots), s.Replaced, s.Dropped, err)
	}
	if got := s.Shots[1].Image.Pix[0]; got != 100 || s.Shots[2].At < 60*time.Millisecond {
		t.Errorf("picture 2 is its witness: %d; picture 3 came at %s", got, s.Shots[2].At)
	}
	w, _ = console(t)
	w.Draw = func(n int) *image.RGBA {
		if n == 3 {
			return gametest.Plain(64, 48, 116)
		}
		return gametest.Plain(64, 48, 100)
	}
	s, err = Take(context.Background(), w, 5, 0, 64)
	if err != nil || len(s.Shots) != 4 || !slices.Equal(s.Dropped, []int{3}) {
		t.Errorf("as fast as they come: %d shots, dropped %v, %v", len(s.Shots), s.Dropped, err)
	}
}

func TestTakeKeepsWhatTheGameChanged(t *testing.T) {
	w, _ := console(t)
	w.Draw = func(n int) *image.RGBA { return gametest.Plain(64, 48, uint8(n*40)) } // a flash
	s, err := Take(context.Background(), w, 4, 0, 64)
	if err != nil || len(s.Shots) != 4 {
		t.Errorf("%d shots, %v", len(s.Shots), err)
	}
	w.Draw = func(n int) *image.RGBA { return gametest.Plain(64+16*n, 48, 100) } // resized meanwhile
	if s, err = Take(context.Background(), w, 2, 0, 64); err != nil || len(s.Shots) != 2 {
		t.Errorf("resized: %d shots, %v", len(s.Shots), err)
	}
	w.PictureErr = errors.New("closed")
	if _, err := Take(context.Background(), w, 1, 0, 64); err == nil {
		t.Error("the window closed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Take(ctx, w, 1, 0, 64); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
}

func TestSideAndBlack(t *testing.T) {
	if Side(1, 1000) != 1000 || Side(4, 1000) != 500 || Side(5, 900) != 300 {
		t.Error("the side of a picture on its sheet")
	}
	if !Black(gametest.Plain(8, 8, 1)) || Black(gametest.Plain(8, 8, 9)) {
		t.Error("black")
	}
}

func TestFindSaysNoGame(t *testing.T) {
	if w, pid := Find(); pid == 0 && w != nil {
		t.Error("a window without a game")
	}
}
