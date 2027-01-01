package build

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/process"
)

// The stage runners start real processes. This test binary stands in for each
// mod tool and for the game: started with T7KB_FAKE_TOOL set, it does what the
// mode says instead of running the tests, and records its working directory,
// arguments and Steam variables in T7KB_FAKE_OUT.
func TestMain(m *testing.M) {
	mode := os.Getenv("T7KB_FAKE_TOOL")
	if mode == "" {
		os.Exit(m.Run())
	}
	if out := os.Getenv("T7KB_FAKE_OUT"); out != "" {
		wd, _ := os.Getwd()
		rec := fmt.Sprintf("cwd=%s\nargs=%s\nSteamAppId=%s\nSteamGameId=%s\n",
			wd, strings.Join(os.Args[1:], " "), os.Getenv("SteamAppId"), os.Getenv("SteamGameId"))
		_ = os.WriteFile(out, []byte(rec), 0o644)
	}
	logConsole()
	switch mode {
	case "ok": // a tool that logs a non-fatal error and still exits 0
		fmt.Println("compiling…\n^1ERROR: a lightmap is missing")
	case "fail":
		fmt.Println("noise\r\nSCRIPT ERROR: bad token\nmore noise")
		os.Exit(3)
	case "silent-fail":
		fmt.Println("something the patterns don't know")
		os.Exit(4)
	case "hang", "stay": // a tool past its timeout; a game that started
		time.Sleep(3 * time.Second)
	case "led": // radiant's light bake: it writes the .led, later
		time.Sleep(200 * time.Millisecond)
		_ = os.WriteFile(os.Getenv("T7KB_FAKE_LED"), []byte("led"), 0o644)
	case "detach": // radiant's launcher: it starts the process that bakes, and ends
		startWorker("led")
	case "leaves-one": // a tool whose child holds its output
		c := exec.Command(os.Args[0])
		c.Env = append(os.Environ(), "T7KB_FAKE_TOOL=hang")
		c.Stdout = os.Stdout
		_ = c.Start()
	case "stuck-worker": // a launcher that waits on a bake that never ends
		startWorker("stuck")
		time.Sleep(time.Minute)
	case "stuck":
		time.Sleep(time.Minute)
	case "quit": // a game Steam refused
		os.Exit(1)
	case "late": // a game that crashed while it loaded
		time.Sleep(600 * time.Millisecond)
		os.Exit(2)
	case "refuses": // a bake that says why it exports nothing
		fmt.Println("Error: Failed to export zm_test.map because Unable to process the zone file.")
		time.Sleep(600 * time.Millisecond)
		os.Exit(255)
	case "claims": // a bake of a map without lighting, that says it exported
		fmt.Println("LED Exported for zm_test.map")
		time.Sleep(600 * time.Millisecond)
		os.Exit(0)
	case "quit-later": // a game someone quit while it was watched
		time.Sleep(600 * time.Millisecond)
	}
	os.Exit(0)
}

// logConsole writes the stand-in's console to the log in T7KB_FAKE_LOG as
// MTPlugins does in a Radiant: what T7KB_FAKE_CONSOLE says, a line each.
func logConsole() {
	path, lines := os.Getenv("T7KB_FAKE_LOG"), os.Getenv("T7KB_FAKE_CONSOLE")
	if path == "" {
		return
	}
	pid := os.Getpid()
	out := fmt.Sprintf("[12:00:00.000 t%d] ==== RadiantPlugins host attached to Radiant, pid %d ====\n", pid, pid)
	for l := range strings.Lines(lines) {
		out += fmt.Sprintf("[12:00:01.000 t%d] radiant: %s\n", pid, strings.TrimSpace(l))
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		os.Exit(9)
	}
	_, _ = f.WriteString(out)
	_ = f.Close()
}

// startWorker starts this stand-in again, in another mode.
func startWorker(mode string) {
	c := exec.Command(os.Args[0])
	c.Env = append(os.Environ(), "T7KB_FAKE_TOOL="+mode, "T7KB_FAKE_OUT=")
	_ = c.Start()
}

// fakeTool copies this test binary to dir/name, so it runs as that tool.
func fakeTool(t *testing.T, dir, name string) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, name)
	if err := os.WriteFile(exe, b, 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

// record is what the fake tool wrote to T7KB_FAKE_OUT.
func record(t *testing.T, path string) map[string]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the fake tool left no record: %v", err)
	}
	rec := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		k, v, _ := strings.Cut(line, "=")
		rec[k] = v
	}
	return rec
}

func sameDir(t *testing.T, a, b string) bool {
	t.Helper()
	ia, err1 := os.Stat(a)
	ib, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(ia, ib)
}

func TestRunStage(t *testing.T) {
	bin := t.TempDir()
	exe := fakeTool(t, bin, "linker_modtools.exe")
	out := filepath.Join(t.TempDir(), "rec")
	t.Setenv("T7KB_FAKE_OUT", out)

	t.Run("exit 0 keeps a logged error as a note, in the tool's own directory", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "ok")
		var echo bytes.Buffer
		sr := runStage(t.Context(), "link", bin, exe, time.Minute, true, &echo, "-language", "english", "/update")
		if !sr.OK || sr.Name != "link" || sr.Note != "ERROR: a lightmap is missing" || sr.Errors != nil {
			t.Errorf("%+v", sr)
		}
		rec := record(t, out)
		if rec["args"] != "-language english /update" {
			t.Errorf("args %q: exec passes them as they are, no shell to mangle /update", rec["args"])
		}
		if !sameDir(t, rec["cwd"], bin) {
			t.Errorf("cwd %q, want the tool's directory %q", rec["cwd"], bin)
		}
		if !strings.HasPrefix(echo.String(), "» linker_modtools.exe -language english /update\n") || !strings.Contains(echo.String(), "compiling…") {
			t.Errorf("verbose output:\n%s", echo.String())
		}
	})

	t.Run("quiet unless verbose", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "ok")
		var echo bytes.Buffer
		runStage(t.Context(), "link", bin, exe, time.Minute, false, &echo)
		if echo.Len() != 0 {
			t.Errorf("printed %q", echo.String())
		}
	})

	t.Run("a failure returns its error lines", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "fail")
		sr := runStage(t.Context(), "link", bin, exe, time.Minute, false, io.Discard)
		if sr.OK || len(sr.Errors) != 1 || sr.Errors[0] != "SCRIPT ERROR: bad token" {
			t.Errorf("%+v", sr)
		}
	})

	t.Run("an unknown failure returns the whole output", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "silent-fail")
		sr := runStage(t.Context(), "link", bin, exe, time.Minute, false, io.Discard)
		if sr.OK || len(sr.Errors) != 3 || sr.Errors[0] != "something the patterns don't know" ||
			!strings.Contains(sr.Errors[1], "4") || sr.Errors[2] != unknownFailure {
			t.Errorf("%+v", sr)
		}
	})

	t.Run("a timeout", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "hang")
		sr := runStage(t.Context(), "link", bin, exe, 300*time.Millisecond, false, io.Discard)
		if sr.OK || !sr.ended || len(sr.Errors) != 1 || sr.Errors[0] != "timed out after 300ms" {
			t.Errorf("%+v", sr)
		}
	})

	t.Run("a cancelled build ends the tool", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "stuck")
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(100*time.Millisecond, cancel)
		sr := runStage(ctx, "link", bin, exe, time.Minute, false, io.Discard)
		if sr.OK || !sr.ended || !slices.Equal(sr.Errors, []string{cancelled}) || sr.Seconds > 10 {
			t.Errorf("%+v", sr)
		}
	})

	t.Run("a tool that ended well, one it started still running", func(t *testing.T) {
		old := outputGrace
		t.Cleanup(func() { outputGrace = old })
		outputGrace = 200 * time.Millisecond
		t.Setenv("T7KB_FAKE_TOOL", "leaves-one")
		sr := runStage(t.Context(), "link", bin, exe, time.Minute, false, io.Discard)
		if !sr.OK || sr.ended || sr.Errors != nil {
			t.Errorf("%+v", sr)
		}
		time.Sleep(3 * time.Second) // it exits, so its directory can be removed
	})

	t.Run("a tool that isn't there", func(t *testing.T) {
		sr := runStage(t.Context(), "link", bin, filepath.Join(bin, "missing.exe"), time.Minute, false, io.Discard)
		if sr.OK || len(sr.Errors) != 2 || sr.Errors[1] != unknownFailure {
			t.Errorf("%+v", sr)
		}
	})
}

func TestRunGame(t *testing.T) {
	oldStartup, oldPoll, oldDialogs := gameStartup, gamePoll, gameDialogs
	t.Cleanup(func() { gameStartup, gamePoll, gameDialogs = oldStartup, oldPoll, oldDialogs })
	gameStartup, gamePoll = time.Second, 20*time.Millisecond
	var asked []int
	gameDialogs = func(pid int) []string { asked = append(asked, pid); return nil }

	game := t.TempDir()
	fakeTool(t, game, "BlackOps3.exe")
	out := filepath.Join(t.TempDir(), "rec")
	t.Setenv("T7KB_FAKE_OUT", out)
	t.Setenv("SteamAppId", "1") // Steam set something else: the game's own id wins

	t.Run("a game still up and showing no dialog after its start launched", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "stay")
		sr := runGame(t.Context(), game, []string{"+set", "fs_game", "zm_test", "+devmap", "zm_test"})
		if !sr.OK || sr.Name != "run" || sr.Note != "launched BlackOps3.exe: it stayed up its first 1s" || sr.Errors != nil || sr.Seconds < 1 || sr.Seconds > 2 {
			t.Errorf("%+v", sr)
		}
		if len(asked) < 10 || asked[0] == os.Getpid() || asked[0] != asked[len(asked)-1] {
			t.Errorf("looked for the game's windows %d times, in %v: every %s, in the game's process", len(asked), asked, gamePoll)
		}
		rec := record(t, out)
		if rec["args"] != "+set fs_game zm_test +devmap zm_test" || rec["SteamAppId"] != bo3AppID || rec["SteamGameId"] != bo3AppID {
			t.Errorf("%v", rec)
		}
		if !sameDir(t, rec["cwd"], game) {
			t.Errorf("cwd %q, want the game's directory %q", rec["cwd"], game)
		}
		time.Sleep(3 * time.Second) // the fake game exits, so its directory can be removed
	})

	t.Run("a dialog fails the stage at once, and says what it says", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "stay")
		polls := 0
		want := []string{`the game opened a dialog, "Erreur fatale": ERROR: Could not find zone 'fr_zm_test' [OK]`}
		gameDialogs = func(int) []string {
			if polls++; polls < 3 {
				return nil
			}
			return want
		}
		sr := runGame(t.Context(), game, nil)
		if sr.OK || sr.Name != "run" || !slices.Equal(sr.Errors, want) || polls != 3 || sr.Seconds > 0.5 {
			t.Errorf("%+v after %d looks", sr, polls)
		}
		gameDialogs = func(int) []string { return nil }
		time.Sleep(3 * time.Second) // the fake game exits, so its directory can be removed
	})

	t.Run("a game that exits at once failed", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "quit")
		sr := runGame(t.Context(), game, nil)
		if sr.OK || len(sr.Errors) != 1 || !strings.HasPrefix(sr.Errors[0], "the game exited right after starting (exit status 1)") ||
			!strings.Contains(sr.Errors[0], "is Steam running and signed in?") {
			t.Errorf("%+v", sr)
		}
	})

	t.Run("a cancelled build ends the game it started", func(t *testing.T) {
		t.Setenv("T7KB_FAKE_TOOL", "stuck")
		ctx, cancel := context.WithCancel(t.Context())
		pid := 0
		gameStartup = 10 * time.Second // the cancel ends it, not this
		gameDialogs = func(p int) []string { pid = p; cancel(); return nil }
		sr := runGame(ctx, game, nil)
		if sr.OK || !slices.Equal(sr.Errors, []string{cancelled}) || sr.Seconds > 5 {
			t.Errorf("%+v", sr)
		}
		for range 100 {
			if !process.Alive(pid, time.Now()) {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Errorf("the game (pid %d) still runs", pid)
	})

	t.Run("no game there", func(t *testing.T) {
		sr := runGame(t.Context(), t.TempDir(), nil)
		if sr.OK || len(sr.Errors) != 1 || !strings.HasPrefix(sr.Errors[0], "could not launch game: ") {
			t.Errorf("%+v", sr)
		}
	})
}
