package cli

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/game"
	"github.com/McReaper/t7_companion/internal/game/gametest"
	"github.com/McReaper/t7_companion/internal/gamelog"
)

// liveProcs are the open game's processes: gone once closed.
type liveProcs struct {
	started time.Time
	closed  bool
	dialogs []string
}

func (p *liveProcs) Running() []int {
	if p.closed {
		return nil
	}
	return []int{gametest.PID}
}
func (p *liveProcs) Started(int) (time.Time, bool) { return p.started, !p.started.IsZero() }
func (p *liveProcs) Dialogs(int) []string          { return p.dialogs }
func (p *liveProcs) Exit(int) (uint32, bool)       { return 0, p.closed }

const (
	initBegins = "------- Game Initialization -------"
	initEnds   = "-----------------------------------"
)

// openGameOn has the stand-in game open on the map zm_a, in a game root with
// usermaps/zm_a linked.
func openGameOn(t *testing.T) (*gametest.Window, *liveProcs, string) {
	t.Helper()
	root := gameFixture(t)
	w := &gametest.Window{T: t, Log: filepath.Join(root, gamelog.LogName)}
	p := &liveProcs{started: time.Now().Add(-time.Minute)}
	if err := os.Remove(w.Log); err != nil {
		t.Fatal(err)
	}
	w.Say("logfile opened", `D:\BO3\mods/zm_a`, "Loading fastfile 'zm_a'", initBegins, initEnds)
	put(t, root, "usermaps/zm_a/zone/zm_a.ff")
	find, procs, look, after, fatal, load, text := gameFind, gameProcs, gameLook, afterLoad, afterError, gameLoadMax, gameAfterMax
	t.Cleanup(func() {
		gameFind, gameProcs, gameLook, afterLoad, afterError, gameLoadMax, gameAfterMax = find, procs, look, after, fatal, load, text
	})
	gameFind = func() (game.Window, int) { return w, gametest.PID }
	gameProcs = func() gamelog.Game { return p }
	gameLook, afterLoad, afterError, gameLoadMax, gameAfterMax = 8*time.Millisecond, 50*time.Millisecond, 50*time.Millisecond, 10*time.Second, 10*time.Second
	return w, p, root
}

func put(t *testing.T, root, rel string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// the three tools, each asked for something it would do.
func liveTools() map[string]func() error {
	ctx := context.Background()
	return map[string]func() error{
		"game_view":    func() error { _, _, err := gameView(ctx, gameViewArgs{}); return err },
		"game_restart": func() error { _, err := gameRestart(ctx, gameRestartArgs{}); return err },
		"game_command": func() error { _, err := gameCommand(ctx, gameCommandArgs{Line: "viewpos"}); return err },
	}
}

func TestLiveToolsSayWhyTheyReachNoGame(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(t *testing.T, p *liveProcs)
		want string
	}{
		{"no game", func(*testing.T, *liveProcs) { gameFind = func() (game.Window, int) { return nil, 0 } }, "no game is open"},
		{"no window", func(*testing.T, *liveProcs) { gameFind = func() (game.Window, int) { return nil, gametest.PID } }, "shows no window of its own"},
		{"a dialog", func(_ *testing.T, p *liveProcs) {
			p.dialogs = []string{"the game opened a dialog, \"Erreur fatale\": \x15Vous devez lancer Steam [OK]"}
		}, `waits on the user: the game opened a dialog, "Erreur fatale": Vous devez lancer Steam [OK]`},
		{"closed meanwhile", func(_ *testing.T, p *liveProcs) { p.closed = true }, "has closed"},
		{"no game root", func(t *testing.T, _ *liveProcs) { t.Setenv("TA_GAME_PATH", "") }, "no game path"},
	} {
		for tool, call := range liveTools() {
			t.Run(c.name+"/"+tool, func(t *testing.T) {
				w, p, _ := openGameOn(t)
				c.set(t, p)
				if err := call(); err == nil || !strings.Contains(err.Error(), c.want) {
					t.Errorf("got %v, want %q", err, c.want)
				}
				if w.Keys != 0 || w.Typed != nil {
					t.Error("it typed in the game")
				}
			})
		}
	}
}

func TestTypingToolsLeaveAGameBeingPlayedOrLoading(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(w *gametest.Window, p *liveProcs)
		want string
	}{
		{"in front", func(w *gametest.Window, _ *liveProcs) { w.InFront = true }, "pass in_front"},
		{"loading", func(w *gametest.Window, _ *liveProcs) { w.Say("]/devmap zm_a") }, "is loading a map"},
		{"no log of its own", func(_ *gametest.Window, p *liveProcs) { p.started = time.Now().Add(time.Minute) }, "+set logfile 2"},
	} {
		for _, tool := range []string{"game_restart", "game_command"} {
			w, p, _ := openGameOn(t)
			c.set(w, p)
			if err := liveTools()[tool](); err == nil || !strings.Contains(err.Error(), c.want) || w.Keys != 0 {
				t.Errorf("%s, %s: %v, want %q", tool, c.name, err, c.want)
			}
		}
	}
}

func TestGameRestartAnswersOnceLoadedWithItsErrors(t *testing.T) {
	w, _, _ := openGameOn(t)
	w.Answer = func(string) {
		w.Say("Loading fastfile 'zm_a'", initBegins, `Error: Could not find fx "fx/stock".`, "******* script error *******",
			"Error: cannot cast undefined to bool", "******* Call stack *******", "Error: ********************", initEnds)
	}
	out, err := gameRestart(context.Background(), gameRestartArgs{})
	if err != nil || !out.Loaded || out.Stopped != "" || out.Map != "zm_a" || out.Linked == "" || out.ModNotTaken != "" {
		t.Fatalf("%+v %v", out, err)
	}
	if len(out.ScriptErrors) == 0 || !strings.Contains(out.StockLookups, "1 fx") || out.Lines == "" {
		t.Errorf("what went wrong in the load: %+v", out)
	}
	if !slices.Equal(w.Typed, []string{"/devmap zm_a"}) {
		t.Errorf("typed %q", w.Typed)
	}
}

func TestGameRestartSaysAModLinkedSinceTheGameStarted(t *testing.T) {
	w, p, root := openGameOn(t)
	w.Answer = func(string) { w.Say("Loading fastfile 'zm_zod'", initBegins, initEnds) }
	ff := put(t, root, "mods/zm_a/zone/zm_mod.ff")
	out, err := gameRestart(context.Background(), gameRestartArgs{Map: "zm_zod"})
	if err != nil || !out.Loaded || !strings.HasPrefix(out.ModNotTaken, "mods/zm_a was linked at ") || out.Linked != "" {
		t.Errorf("linked since: %+v %v", out, err)
	}
	old := p.started.Add(-time.Minute)
	if err := os.Chtimes(ff, old, old); err != nil {
		t.Fatal(err)
	}
	if out, err = gameRestart(context.Background(), gameRestartArgs{Map: "zm_zod"}); err != nil || out.ModNotTaken != "" {
		t.Errorf("linked before: %+v %v", out, err)
	}
}

func TestGameRestartSaysWhatStoppedTheLoad(t *testing.T) {
	for _, c := range []struct {
		name string
		does func(w *gametest.Window, p *liveProcs)
		want string
	}{
		{"no such map", func(w *gametest.Window, _ *liveProcs) { w.Say(`Error: Can't find map "zm_a".`) }, "Can't find map"},
		{"a fatal error", func(w *gametest.Window, _ *liveProcs) { w.Say("Com_ERROR: Clientfield Mismatch") }, "Clientfield Mismatch"},
		{"its dialog says more", func(w *gametest.Window, p *liveProcs) {
			w.Say("Com_ERROR: no asset")
			p.dialogs = []string{"a dialog: no asset 'x'"}
		}, "a dialog: no asset 'x'"},
		{"a crash", func(_ *gametest.Window, p *liveProcs) { p.closed = true }, "has closed"},
		{"too long", func(*gametest.Window, *liveProcs) { gameLoadMax = 30 * time.Millisecond }, "still loading after"},
	} {
		w, p, _ := openGameOn(t)
		w.Answer = func(string) { c.does(w, p) }
		out, err := gameRestart(context.Background(), gameRestartArgs{})
		if err != nil || out.Loaded || !strings.Contains(out.Stopped, c.want) {
			t.Errorf("%s: %+v %v", c.name, out, err)
		}
	}
}

func TestGameRestartRefusesAMapTheGameCantLoad(t *testing.T) {
	w, _, root := openGameOn(t)
	put(t, root, "usermaps/zm_b/zone/zm_b.ff")
	for name, want := range map[string]string{"zm_b": "reaches no file of usermaps/zm_b", "a b": "no map's name"} {
		if _, err := gameRestart(context.Background(), gameRestartArgs{Map: name}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	w.Say("Loading fastfile 'core_frontend'")
	if _, err := gameRestart(context.Background(), gameRestartArgs{Map: "zm_zod"}); err == nil || !strings.Contains(err.Error(), "in its menu") {
		t.Errorf("in the menu: %v", err)
	}
	if w.Keys != 0 {
		t.Error("it typed in the game")
	}
	ctx, cancel := context.WithCancel(context.Background())
	w, _, _ = openGameOn(t)
	w.Answer = func(string) { cancel() }
	if _, err := gameRestart(ctx, gameRestartArgs{}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
}

func TestGameCommandGivesWhatTheLogSays(t *testing.T) {
	w, p, _ := openGameOn(t)
	w.Answer = func(string) {
		w.Say("first", "", "again", "again", "again")
		for range gameMaxSaid {
			w.Say("a", "b")
		}
	}
	out, err := gameCommand(context.Background(), gameCommandArgs{Line: "viewpos"})
	if err != nil || out.Typed != "/viewpos" || len(out.Said) != gameMaxSaid || out.More != 42 {
		t.Fatalf("%+v %v", out, err)
	}
	if out.Said[0].Text != "first" || out.Said[1].Times != 3 {
		t.Errorf("a repeated line is counted: %+v", out.Said[:2])
	}
	w.Answer = func(string) { p.closed = true }
	if out, err = gameCommand(context.Background(), gameCommandArgs{Line: "quit"}); err != nil || !strings.Contains(out.Stopped, "has closed") {
		t.Errorf("quit: %+v %v", out, err)
	}
	if _, err := gameCommand(context.Background(), gameCommandArgs{Line: " "}); err == nil {
		t.Error("an empty line")
	}
}

func TestGameViewTakesItsPicturesAndSaysWhatIsWrongWithThem(t *testing.T) {
	w, _, _ := openGameOn(t)
	out, jpg, err := gameView(context.Background(), gameViewArgs{Count: 4, Every: 0.03})
	if err != nil || len(out.Pictures) != 4 || out.Pictures[3].N != 4 || out.Pictures[3].At < 0.09 || out.Notes != nil || len(jpg) == 0 || out.W != 132 {
		t.Fatalf("%+v, %d bytes, %v", out, len(jpg), err)
	}
	if w.Keys != 0 {
		t.Error("it typed in the game")
	}
	shot := 0
	w.Draw = func(int) *image.RGBA {
		if shot++; shot == 3 {
			return gametest.Plain(64, 48, 116)
		}
		return gametest.Plain(64, 48, 100)
	}
	if out, _, err = gameView(context.Background(), gameViewArgs{Count: 5}); err != nil || len(out.Pictures) != 4 || len(out.Notes) != 1 || !strings.HasSuffix(out.Notes[0], "left out: 3") {
		t.Errorf("left out: %+v %v", out, err)
	}
	shot = 0
	if out, _, err = gameView(context.Background(), gameViewArgs{Count: 3, Every: 0.03}); err != nil || len(out.Pictures) != 3 || len(out.Notes) != 1 || !strings.HasSuffix(out.Notes[0], "right after: 2") {
		t.Errorf("replaced: %+v %v", out, err)
	}
	w.Draw = func(int) *image.RGBA { return gametest.Plain(64, 48, 0) }
	if out, _, err = gameView(context.Background(), gameViewArgs{}); err != nil || len(out.Notes) != 1 || !strings.HasPrefix(out.Notes[0], "all black") {
		t.Errorf("black: %+v %v", out, err)
	}
}

func TestGameViewErrors(t *testing.T) {
	w, _, _ := openGameOn(t)
	ctx := context.Background()
	for _, c := range []struct {
		a    gameViewArgs
		want string
	}{
		{gameViewArgs{Count: 31}, "from 1 to 30"}, {gameViewArgs{Count: -1}, "from 1 to 30"},
		{gameViewArgs{Count: 30, Every: 60}, "at most 5m0s"}, {gameViewArgs{Every: -1}, "at most 5m0s"},
	} {
		if _, _, err := gameView(ctx, c.a); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c.a, err)
		}
	}
	w.Iconic = true
	if _, _, err := gameView(ctx, gameViewArgs{}); err == nil || !strings.Contains(err.Error(), "minimised") {
		t.Errorf("minimised: %v", err)
	}
	w.Iconic, w.PictureErr = false, errors.New("closed")
	if _, _, err := gameView(ctx, gameViewArgs{}); err == nil {
		t.Error("no picture")
	}
}

func TestGameViewStartsOnALineOfTheLog(t *testing.T) {
	w, p, _ := openGameOn(t)
	later := func(do func()) {
		go func() { time.Sleep(40 * time.Millisecond); do() }()
	}
	w.Say("spin begins, before")
	later(func() { w.Say("]/modvar x spin", "noise", "My SPIN begins") })
	out, _, err := gameView(context.Background(), gameViewArgs{After: "spin begins"})
	if err != nil || out.After == nil || out.After.Text != "My SPIN begins" {
		t.Fatalf("%+v %v", out, err)
	}
	gameAfterMax = 120 * time.Millisecond
	later(func() {
		w.Say("******* script error *******", "Error: cannot cast", "******* Call stack *******", "Error: ********************")
	})
	if _, _, err = gameView(context.Background(), gameViewArgs{After: "never"}); err == nil || !strings.Contains(err.Error(), `said "never" in 120ms`) || !strings.Contains(err.Error(), "; meanwhile, line ") {
		t.Errorf("never said: %v", err)
	}
	if _, _, err = gameView(context.Background(), gameViewArgs{After: "never"}); err == nil || strings.Contains(err.Error(), "meanwhile") {
		t.Errorf("never said, and no error: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err = gameView(ctx, gameViewArgs{After: "never"}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	p.closed = true
	if _, _, err = gameView(context.Background(), gameViewArgs{After: "never"}); err == nil {
		t.Error("the game has closed")
	}
}

func TestLiveToolsOverMCPAndTheCommandLine(t *testing.T) {
	w, _, _ := openGameOn(t)
	w.Answer = func(line string) {
		if strings.HasPrefix(line, "/devmap") {
			w.Say("Loading fastfile 'zm_a'", initBegins, initEnds)
		}
	}
	ctx := context.Background()
	res, err := gameViewTool().Handler(ctx, mcpRequest("game_view", map[string]any{"count": 2, "every": 0}))
	if err != nil || res.IsError || len(res.Content) != 2 {
		t.Fatalf("game_view: %v %s", err, resultText(res))
	}
	if res, _ = gameViewTool().Handler(ctx, mcpRequest("game_view", map[string]any{"count": 99})); !res.IsError {
		t.Error("game_view took 99 pictures")
	}
	if res, err = gameRestartTool().Handler(ctx, mcpRequest("game_restart", nil)); err != nil || !strings.Contains(resultText(res), `"loaded":true`) {
		t.Errorf("game_restart: %v %s", err, resultText(res))
	}
	if res, err = gameCommandTool().Handler(ctx, mcpRequest("game_command", map[string]any{"line": "viewpos"})); err != nil || !strings.Contains(resultText(res), `"typed":"/viewpos"`) {
		t.Errorf("game_command: %v %s", err, resultText(res))
	}
	sheet := filepath.Join(t.TempDir(), "sheet.jpg")
	for _, args := range [][]string{{"view", "--out", sheet}, {"restart", "zm_a"}, {"command", "timescale", "0.2"}} {
		cmd := newGameCmd()
		var b strings.Builder
		cmd.SetOut(&b)
		cmd.SetErr(&b)
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil || !strings.Contains(b.String(), "{") {
			t.Errorf("%v: %v %s", args, err, b.String())
		}
	}
	if fi, err := os.Stat(sheet); err != nil || fi.Size() == 0 {
		t.Errorf("the sheet: %v", err)
	}
	if w.Typed[len(w.Typed)-1] != "/timescale 0.2" {
		t.Errorf("typed %q", w.Typed)
	}
	for _, args := range [][]string{{"view", "--count", "99"}, {"view", "--out", filepath.Join(sheet, "no", "x.jpg")}} {
		cmd := newGameCmd()
		cmd.SetErr(&strings.Builder{})
		cmd.SetArgs(args)
		if cmd.Execute() == nil {
			t.Errorf("%v worked", args)
		}
	}
}
