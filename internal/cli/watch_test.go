package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/radiant"
	"github.com/McReaper/t7_companion/internal/radiant/radianttest"
)

func TestWatchSaysTheGameTheBuildsAndRadiantUntilStopped(t *testing.T) {
	game := gameFixture(t)
	radiant := radianttest.New(7, `C:\bo3\map_source\zm\zm_test.map`)
	onMachine(t, radiant)
	oldEvery, oldSettle, oldQuiet := watchEvery, watchSettle, watchQuiet
	t.Cleanup(func() { watchEvery, watchSettle, watchQuiet = oldEvery, oldSettle, oldQuiet })
	watchEvery, watchSettle, watchQuiet = 10*time.Millisecond, 0, 0
	ctx, cancel := context.WithCancel(context.Background())
	var b safeBuffer
	done := make(chan error, 1)
	go func() { done <- watch(ctx, game, &b, fakeProcs{}, func(string) bool { return false }) }()
	time.Sleep(50 * time.Millisecond)
	f, err := os.OpenFile(filepath.Join(game, "console_mp.log"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("******* script error *******\nError: a new one\nError: ****************\n")
	f.Close()
	// The watch reads the log, then Radiant, then the builds, in turn: a link
	// written before it has said the error could come out first.
	for i := 0; i < 200 && !strings.Contains(b.String(), "script error"); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	deps := filepath.Join(game, "usermaps", "zm_test", "zone_source", "all", "assetinfo", "zm_test.deps")
	if err := os.MkdirAll(filepath.Dir(deps), 0o755); err != nil {
		t.Fatal(err)
	}
	// Written and dated aside, then renamed: the watch sees one record, dated past
	// its start whatever the file system's clock. A link that went fine says
	// nothing, so this one linked without an image.
	if err := os.WriteFile(deps+".tmp", []byte("version,1,1\nxmodel,m\n\tgdt,image,img_a,\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(time.Second)
	if err := os.Chtimes(deps+".tmp", at, at); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(deps+".tmp", deps); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && !strings.Contains(b.String(), "link of"); i++ { // the watch follows the Radiant by then
		time.Sleep(10 * time.Millisecond)
	}
	radiant.Event("console", "ERROR: Can't find xmodel 'x' in gdtDB")
	want := "script error: a new one, console_mp.log line 50\nlink of usermaps/zm_test ok, but 1 asset(s) it named are in no GDT and it linked on without them: image img_a\nRadiant (pid 7) printed 1 error(s): Can't find xmodel 'x' in gdtDB\n"
	for i := 0; i < 200 && b.String() != want; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil || b.String() != want {
		t.Errorf("a line for the game's error, the link and Radiant's error, none for what was there: %v\n got %q\nwant %q", err, b.String(), want)
	}
	t.Setenv("TA_GAME_PATH", "")
	if err := watch(context.Background(), "", &b, fakeProcs{}, nil); err == nil || !strings.Contains(err.Error(), "no game path") {
		t.Errorf("no game root: %v", err)
	}
	cmd := newWatchCmd()
	cmd.SetArgs([]string{"--tools-path", game})
	cmd.SetOut(&b)
	c, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer stop()
	if err := cmd.ExecuteContext(c); err != nil {
		t.Errorf("the command stops with its context: %v", err)
	}
}

func TestWatchReadsTheLogOfRadiantsConsole(t *testing.T) {
	game := gameFixture(t)
	onMachine(t, radianttest.New(7, `C:\bo3\map_source\zm\zm_a.map`))
	oldEvery, oldQuiet := watchEvery, watchQuiet
	t.Cleanup(func() { watchEvery, watchQuiet = oldEvery, oldQuiet })
	watchEvery, watchQuiet = 10*time.Millisecond, 0
	log := radiant.ConsolePath(game)
	if err := os.MkdirAll(filepath.Dir(log), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var b safeBuffer
	done := make(chan error, 1)
	go func() { done <- watch(ctx, game, &b, fakeProcs{}, func(string) bool { return false }) }()
	time.Sleep(50 * time.Millisecond)
	line := "[12:00:00.000 t70] ==== RadiantPlugins host attached to Radiant, pid 7 ====\n[12:00:00.000 t70] radiant: ERROR: no shadow at 1 2 3\n"
	if err := os.WriteFile(log, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	want := "Radiant (pid 7) printed 1 error(s): no shadow at 1 2 3; all in bin/plugins/RadiantPlugins.log\n"
	for i := 0; i < 200 && b.String() != want; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil || b.String() != want {
		t.Errorf("%v\n got %q\nwant %q", err, b.String(), want)
	}
}
