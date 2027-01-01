package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/McReaper/t7_companion/internal/game"
	"github.com/McReaper/t7_companion/internal/gamelog"
	"github.com/McReaper/t7_companion/internal/level/picture"
)

// What game_view takes at most: more pictures on one sheet are too small to
// read, and a call that lasts longer outlives a client's patience.
const (
	gameMaxCount = 30
	gameMaxFilm  = 5 * time.Minute
	gameEvery    = 1.0 // seconds between two pictures, unless asked
)

// gameViewArgs are what game_view takes, and when.
type gameViewArgs struct {
	ToolsPath string
	Count     int
	Every     float64 // seconds
	After     string
}

// gameShotOut is one picture of the sheet: the number written on it, and when
// it was taken.
type gameShotOut struct {
	N  int     `json:"n"`
	At float64 `json:"at"`
}

// gameViewOut is a game_view answer, beside its sheet.
type gameViewOut struct {
	W        int           `json:"w"`
	H        int           `json:"h"`
	Pictures []gameShotOut `json:"pictures"`
	After    *gamelog.Line `json:"after,omitempty"` // the log's line that started it
	Notes    []string      `json:"notes,omitempty"`
}

// gameView takes pictures of the open game's window: its answer and the JPEG.
func gameView(ctx context.Context, a gameViewArgs) (*gameViewOut, []byte, error) {
	if a.Count == 0 {
		a.Count = 1
	}
	if a.Count < 1 || a.Count > gameMaxCount {
		return nil, nil, fmt.Errorf("count %d: from 1 to %d", a.Count, gameMaxCount)
	}
	every := time.Duration(a.Every * float64(time.Second))
	if every < 0 || every > gameMaxFilm || every*time.Duration(a.Count-1) > gameMaxFilm {
		return nil, nil, fmt.Errorf("%d pictures %g s apart: at most %s in all", a.Count, a.Every, gameMaxFilm)
	}
	g, err := openedGame(a.ToolsPath)
	if err != nil {
		return nil, nil, err
	}
	out := &gameViewOut{}
	if a.After != "" {
		if out.After, err = g.waitText(ctx, a.After); err != nil {
			return nil, nil, err
		}
	}
	if g.window.Minimised() {
		return nil, nil, errors.New("the game's window is minimised, so the game draws nothing: ask the user to restore it, behind other windows if they like")
	}
	series, err := game.Take(ctx, g.window, a.Count, every, game.Side(a.Count, maxViewSize))
	if err != nil {
		return nil, nil, err
	}
	if err := g.stopped(g.window.PID()); err != nil {
		return nil, nil, err
	}
	return out, sheetOf(series, out), nil
}

// sheetOf lays a series on one sheet and says what is on it.
func sheetOf(s game.Series, out *gameViewOut) []byte {
	var tiles []picture.Tile
	dark := true
	for _, shot := range s.Shots {
		at := shot.At.Seconds()
		tiles = append(tiles, picture.Tile{Image: shot.Image, Caption: fmt.Sprintf("%d %.2fs", shot.N, at)})
		out.Pictures = append(out.Pictures, gameShotOut{shot.N, float64(int(at*100+0.5)) / 100})
		dark = dark && game.Black(shot.Image)
	}
	if len(s.Replaced) > 0 {
		out.Notes = append(out.Notes, "taken halfway through a frame, and replaced by one taken right after: "+numbers(s.Replaced))
	}
	if len(s.Dropped) > 0 {
		out.Notes = append(out.Notes, "taken halfway through a frame, and left out: "+numbers(s.Dropped))
	}
	if dark {
		out.Notes = append(out.Notes, "all black: a black screen of the game's, or exclusive fullscreen, which can't be copied (FullScreenMode 1 in players/config.ini: 0 and 2 can)")
	}
	sheet := picture.Sheet(tiles, maxViewSize)
	out.W, out.H = sheet.Rect.Dx(), sheet.Rect.Dy()
	jpg, _ := picture.JPEG(sheet) // it fails only past 65,535 pixels a side
	return jpg
}

func numbers(ns []int) string {
	s := make([]string, len(ns))
	for i, n := range ns {
		s[i] = fmt.Sprint(n)
	}
	return strings.Join(s, ", ")
}

// waitText waits until the log gains a line that holds text, whatever its
// case: the one that did.
func (g *openGame) waitText(ctx context.Context, text string) (*gamelog.Line, error) {
	file, _, err := g.log()
	if err != nil {
		return nil, err
	}
	f, err := gamelog.Follow(file.Path)
	if err != nil {
		return nil, err
	}
	var seen []gamelog.Line
	for until := time.Now().Add(gameAfterMax); ; {
		ls, err := f.Next()
		if err != nil {
			return nil, err
		}
		for _, l := range ls {
			if strings.Contains(strings.ToLower(l.Text), strings.ToLower(text)) && !strings.HasPrefix(l.Text, "]") { // not the echo of a line that holds it
				return &l, nil
			}
		}
		seen = append(seen, ls...)
		if err := g.stopped(g.window.PID()); err != nil {
			return nil, err
		}
		if time.Now().After(until) {
			return nil, fmt.Errorf("no line of the log said %q in %s, so no picture was taken%s", text, gameAfterMax, brokenIn(seen))
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(gameLook / 8):
		}
	}
}

// brokenIn says the script errors among lines, which may be why a script said
// nothing.
func brokenIn(lines []gamelog.Line) string {
	s := gamelog.Sort(gamelog.Launch{Lines: lines}, "", nil)
	if len(s.Script) == 0 {
		return ""
	}
	return fmt.Sprintf("; meanwhile, line %d: %s", s.Script[0].N, s.Script[0].Text)
}
