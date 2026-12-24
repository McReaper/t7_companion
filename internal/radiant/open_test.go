package radiant_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/t7_companion/internal/radiant"
	"github.com/McReaper/t7_companion/internal/radiant/radianttest"
)

// install is a mod-tools root with Radiant and two maps.
func install(t *testing.T) (root, a, b string) {
	t.Helper()
	t.Cleanup(radiant.SetPollEvery(time.Millisecond))
	root = t.TempDir()
	for _, f := range []string{"bin/radiant_modtools.exe", "map_source/a.map", "map_source/zm/zm_b.map"} {
		writeFile(t, filepath.Join(root, f), "x")
	}
	return root, filepath.Join(root, "map_source", "a.map"), filepath.Join(root, "map_source", "zm", "zm_b.map")
}

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// bridge is the folder of the bridge t7kb ships beside its binary.
func bridge(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, radiant.PluginDLL(dir), "plugin")
	return dir
}

// host are the modules of a Radiant MTPlugins' host runs in, its exe first.
func host(root string) []string {
	return []string{filepath.Join(root, "bin", "radiant_modtools.exe"), filepath.Join(root, "bin", "plugins", "RadiantPlugins.dll")}
}

// enabled are the pids MTPlugins' host was told to enable the bridge in.
func enabled(m *radianttest.Machine) []string {
	var pids []string
	for _, c := range m.Controls() {
		if c[1] == "plugins enable T7RadiantBridge" {
			pids = append(pids, c[0])
		}
	}
	return pids
}

// withMTPlugins installs MTPlugins' loader in the root's bin/, its ini saying enabled.
func withMTPlugins(t *testing.T, root, enabled string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "bin", "d3d9.dll"), "proxy")
	writeFile(t, filepath.Join(root, "bin", "RadiantLoader.ini"), "[loader]\r\n; 0 = forward only\r\nenabled="+enabled+"\r\n")
}

func open(t *testing.T, m radiant.Machine, o radiant.OpenOptions) (radiant.Opened, error) {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return radiant.Open(c, m, o)
}

func reloads(f *radianttest.Fake) []string {
	var out []string
	for _, r := range f.Requests() {
		if strings.HasPrefix(r, "reload ") {
			out = append(out, r)
		}
	}
	return out
}

func TestOpenUsesTheRadiantThatHasTheMapOpen(t *testing.T) {
	root, a, b := install(t)
	other := radianttest.New(11, b)
	other.Modified = true
	has := radianttest.New(12, strings.ToUpper(a)) // Radiant's case, not ours
	got, err := open(t, radianttest.NewMachine(other, has), radiant.OpenOptions{Root: root, Map: a})
	if err != nil || got != (radiant.Opened{PID: 12, Map: strings.ToUpper(a), How: radiant.AlreadyOpen, Plugin: "1.2.0"}) {
		t.Errorf("open = %+v, %v", got, err)
	}
	if r := append(reloads(other), reloads(has)...); len(r) != 0 {
		t.Errorf("reloads = %q, want none", r)
	}
}

func TestOpenReloadsTheOnlyRadiant(t *testing.T) {
	root, a, b := install(t)
	f := radianttest.New(5, b)
	f.LoadAfter = 20 * time.Millisecond
	got, err := open(t, radianttest.NewMachine(f), radiant.OpenOptions{Root: root, Map: a})
	if err != nil || got.How != radiant.Reloaded || got.PID != 5 || got.Map != a {
		t.Errorf("open = %+v, %v", got, err)
	}
	if r := reloads(f); !slices.Equal(r, []string{"reload " + a}) {
		t.Errorf("reloads = %q", r)
	}
}

// Radiant keeps a prefab as it read it: only a load of the map shows what a
// script wrote since.
func TestOpenReloadsTheMapAlreadyOpenWhenAsked(t *testing.T) {
	root, a, b := install(t)
	other, has := radianttest.New(11, b), radianttest.New(12, a)
	has.LoadAfter, has.Modified = 20*time.Millisecond, true
	m := radianttest.NewMachine(other, has)
	if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Reload: true}); err == nil || !strings.Contains(err.Error(), "unsaved changes") {
		t.Errorf("over unsaved changes: err = %v", err)
	}
	busy := func() error { return errors.New("a light bake runs") }
	if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Reload: true, Discard: true, Busy: busy}); err == nil || err.Error() != "a light bake runs" {
		t.Errorf("while a bake runs: err = %v", err)
	}
	if r := reloads(has); len(r) != 0 {
		t.Fatalf("refused, yet reloaded: %q", r)
	}
	got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Reload: true, Discard: true})
	if err != nil || got != (radiant.Opened{PID: 12, Map: a, How: radiant.Reloaded, Plugin: "1.2.0"}) {
		t.Errorf("open = %+v, %v", got, err)
	}
	has.Update(func(f *radianttest.Fake) {
		if f.Modified || f.Dialog != "" {
			t.Errorf("answered before the load ended: %q, modified %v", f.Dialog, f.Modified)
		}
	})
	if r := append(reloads(other), reloads(has)...); !slices.Equal(r, []string{"reload " + a}) {
		t.Errorf("reloads = %q, want the one of the Radiant that has it", r)
	}
}

// While a bake runs, no Radiant is started, and no map loaded in one that
// runs, with the bridge or without; one that has the map open is only named.
func TestOpenWaitsForABake(t *testing.T) {
	root, a, b := install(t)
	busy := func() error { return errors.New("a light bake of zm_b is running") }
	with, bare := radianttest.New(5, b), radianttest.New(6, "")
	without := radianttest.NewMachine()
	without.Run(&radianttest.Started{Fake: bare, Unloaded: true})
	for name, m := range map[string]*radianttest.Machine{"none runs": radianttest.NewMachine(), "one to reload": radianttest.NewMachine(with), "one without the bridge": without} {
		if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Busy: busy}); err == nil || err.Error() != "a light bake of zm_b is running" {
			t.Errorf("%s: err = %v", name, err)
		}
		if s := m.Starts(); len(s) != 0 {
			t.Errorf("%s: started %q", name, s)
		}
	}
	if r := append(reloads(with), reloads(bare)...); len(r) != 0 {
		t.Errorf("reloads = %q, want none", r)
	}
	if got, err := open(t, radianttest.NewMachine(with), radiant.OpenOptions{Root: root, Map: b, Busy: busy}); err != nil || got.How != radiant.AlreadyOpen {
		t.Errorf("a map already open: %+v, %v", got, err)
	}
}

func TestOpenKeepsUnsavedWorkUnlessToldToDropIt(t *testing.T) {
	root, a, b := install(t)
	f := radianttest.New(5, b)
	f.Modified = true
	m := radianttest.NewMachine(f)
	_, err := open(t, m, radiant.OpenOptions{Root: root, Map: a})
	if err == nil || !strings.Contains(err.Error(), "unsaved changes to "+b) || !strings.Contains(err.Error(), "discard") {
		t.Errorf("err = %v", err)
	}
	if r := reloads(f); len(r) != 0 {
		t.Errorf("reloaded over unsaved work: %q", r)
	}
	got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Discard: true})
	if err != nil || got.How != radiant.Reloaded {
		t.Errorf("open with discard = %+v, %v", got, err)
	}
}

func TestOpenLeavesADialogOrAPrefabToTheUser(t *testing.T) {
	root, a, b := install(t)
	for name, set := range map[string]func(*radianttest.Fake){
		`the dialog "Find"`: func(f *radianttest.Fake) { f.Dialog = "Find" },
		"inside a prefab":   func(f *radianttest.Fake) { f.PrefabDepth = 1 },
	} {
		f := radianttest.New(5, b)
		set(f)
		_, err := open(t, radianttest.NewMachine(f), radiant.OpenOptions{Root: root, Map: a, Discard: true})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestOpenAmongSeveralRadiantsNeedsAPid(t *testing.T) {
	root, a, b := install(t)
	one, two := radianttest.New(21, b), radianttest.New(22, "")
	m := radianttest.NewMachine(one, two)
	_, err := open(t, m, radiant.OpenOptions{Root: root, Map: a})
	if err == nil || !strings.Contains(err.Error(), "pid 21: "+b) || !strings.Contains(err.Error(), "pid 22: no map") {
		t.Errorf("err = %v, want both Radiants named", err)
	}
	got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, PID: 22})
	if err != nil || got.PID != 22 || got.How != radiant.Reloaded || len(reloads(one)) != 0 {
		t.Errorf("open in pid 22 = %+v, %v", got, err)
	}
	if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: b, PID: 23}); err == nil || !strings.Contains(err.Error(), "no Radiant with pid 23") {
		t.Errorf("unknown pid: err = %v", err)
	}
}

func TestOpenAMapThatIsNotThere(t *testing.T) {
	root, _, _ := install(t)
	_, err := open(t, radianttest.NewMachine(), radiant.OpenOptions{Root: root, Map: filepath.Join(root, "map_source", "nope.map")})
	if err == nil || !strings.Contains(err.Error(), "no map at") {
		t.Errorf("err = %v", err)
	}
}

// starting makes the Radiant a Start starts: its bridge listens once loaded,
// after a while, and it then loads the map it was started on; mods are the
// modules it lists besides its exe.
func starting(listen, load time.Duration, mods ...string) func(int, string, string, []string) *radianttest.Started {
	return func(pid int, exe, _ string, args []string) *radianttest.Started {
		f := radianttest.New(pid, "")
		time.AfterFunc(load, func() { f.Update(func(f *radianttest.Fake) { f.Map = args[0] }) })
		return &radianttest.Started{Fake: f, ListenAfter: listen, Unloaded: true, Modules: append([]string{exe}, mods...)}
	}
}

// Without MTPlugins no Radiant is started: it would never get the bridge.
// Nothing is written into the install.
func TestOpenWithoutMTPluginsStartsNoRadiant(t *testing.T) {
	root, a, _ := install(t)
	m := radianttest.NewMachine()
	m.OnStart = starting(0, 0)
	_, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: bridge(t)})
	if err == nil || !strings.Contains(err.Error(), "the map tools need MTPlugins") || !strings.Contains(err.Error(), radiant.MTPluginsURL) {
		t.Errorf("err = %v, want it to say to install MTPlugins, and where from", err)
	}
	if s := m.Starts(); len(s) != 0 {
		t.Errorf("starts = %q, want none", s)
	}
	if _, err := os.Stat(filepath.Join(root, "bin", "plugins")); err == nil {
		t.Error("nothing is written into the install")
	}
}

func TestOpenStartsRadiantOnTheMapThroughMTPlugins(t *testing.T) {
	root, a, _ := install(t)
	withMTPlugins(t, root, "1")
	m := radianttest.NewMachine()
	m.OnStart = starting(20*time.Millisecond, 40*time.Millisecond, host(root)[1])
	got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: bridge(t)})
	if err != nil || got.How != radiant.Launched || got.Map != a || got.PID == 0 {
		t.Errorf("open = %+v, %v", got, err)
	}
	bin := filepath.Join(root, "bin")
	if s := m.Starts(); len(s) != 1 || !slices.Equal(s[0], []string{filepath.Join(bin, "radiant_modtools.exe"), bin, a}) {
		t.Errorf("starts = %q, want Radiant from bin/ on the map", s)
	}
	if e := enabled(m); len(e) != 1 {
		t.Errorf("MTPlugins' host enables the bridge once: %q", e)
	}
}

func TestOpenLoadsThePluginThroughMTPlugins(t *testing.T) {
	for name, tc := range map[string]struct {
		installed, loaded string        // the plugin in bin/plugins, "" for none; its module listed when loaded
		controlAfter      time.Duration // when the host's control window opens
		want              []string
	}{
		"none installed":    {want: []string{"plugins list", "plugins rescan", "plugins enable T7RadiantBridge"}},
		"ours, loaded":      {installed: "plugin", loaded: "yes", want: []string{"plugins list", "plugins enable T7RadiantBridge"}},
		"another, loaded":   {installed: "older", loaded: "yes", want: []string{"plugins list", "plugins disable T7RadiantBridge", "plugins rescan", "plugins enable T7RadiantBridge"}},
		"another, unloaded": {installed: "older", want: []string{"plugins list", "plugins rescan", "plugins enable T7RadiantBridge"}},
		// the host loads seconds before it takes commands: nothing is sent, or copied, until it does
		"the control window opens late": {installed: "older", loaded: "yes", controlAfter: 30 * time.Millisecond,
			want: []string{"plugins list", "plugins disable T7RadiantBridge", "plugins rescan", "plugins enable T7RadiantBridge"}},
	} {
		t.Run(name, func(t *testing.T) {
			root, a, _ := install(t)
			withMTPlugins(t, root, "1")
			dst := filepath.Join(root, "bin", "plugins", "T7RadiantBridge", "T7RadiantBridge.dll")
			if tc.installed != "" {
				writeFile(t, dst, tc.installed)
			}
			mods := []string{filepath.Join(root, "bin", "plugins", "RadiantPlugins.dll")}
			if tc.loaded != "" {
				mods = append(mods, dst)
			}
			m := radianttest.NewMachine()
			start := starting(0, 0, mods...)
			m.OnStart = func(pid int, exe, dir string, args []string) *radianttest.Started {
				s := start(pid, exe, dir, args)
				s.ControlAfter = tc.controlAfter
				return s
			}
			got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: bridge(t)})
			if err != nil || got.How != radiant.Launched {
				t.Fatalf("open = %+v, %v", got, err)
			}
			var cmds []string
			for _, c := range m.Controls() {
				cmds = append(cmds, c[1])
			}
			if !slices.Equal(cmds, tc.want) {
				t.Errorf("MTPlugins' host loads the plugin: %q", cmds)
			}
			if b, _ := os.ReadFile(dst); string(b) != "plugin" {
				t.Errorf("the install's plugin is t7kb's: %q", b)
			}
		})
	}
}

func TestOpenLoadsTheBridgeIntoARadiantRunningWithoutIt(t *testing.T) {
	root, a, b := install(t)
	withMTPlugins(t, root, "1")
	dir := bridge(t)
	f := radianttest.New(21, b)
	m := radianttest.NewMachine()
	m.Run(&radianttest.Started{Fake: f, Unloaded: true, Modules: host(root)})
	got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir})
	if err != nil || got.How != radiant.Reloaded || got.PID != 21 || len(reloads(f)) != 1 {
		t.Errorf("open = %+v, %v; reloads %q", got, err, reloads(f))
	}
	if e := enabled(m); !slices.Equal(e, []string{"21"}) {
		t.Errorf("enabled in %q", e)
	}

	m = radianttest.NewMachine()
	m.Run(&radianttest.Started{Fake: radianttest.New(31, a), Unloaded: true, Modules: host(root)})
	if got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir}); err != nil || got.How != radiant.AlreadyOpen {
		t.Errorf("one with the map open already: %+v, %v", got, err)
	}

	m = radianttest.NewMachine()
	m.Run(&radianttest.Started{Fake: radianttest.New(41, b), Unloaded: true, Modules: host(root)})
	m.Run(&radianttest.Started{Fake: radianttest.New(42, b), Unloaded: true, Modules: host(root)})
	if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir}); err == nil || !strings.Contains(err.Error(), "2 Radiants run without the bridge (pids [41 42])") {
		t.Errorf("several: %v", err)
	}
	if got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir, PID: 42}); err != nil || got.PID != 42 {
		t.Errorf("the pid picks one: %+v, %v", got, err)
	}
	if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir, PID: 77}); err == nil || !strings.Contains(err.Error(), "no Radiant with pid 77 runs") {
		t.Errorf("an unknown pid: %v", err)
	}

	// beside one running the bridge, the pid names the one without it
	m = radianttest.NewMachine(radianttest.New(51, b))
	m.Run(&radianttest.Started{Fake: radianttest.New(52, b), Unloaded: true, Modules: host(root)})
	if got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir, PID: 52}); err != nil || got.PID != 52 {
		t.Errorf("the pid of the one without the bridge: %+v, %v", got, err)
	}
	if e := enabled(m); !slices.Equal(e, []string{"52"}) {
		t.Errorf("enabled in %q, want only 52", e)
	}
}

// A Radiant that runs without MTPlugins' host can't get the bridge: MTPlugins
// loads as Radiant starts, so it has to be closed once MTPlugins is installed.
func TestOpenSaysToRestartARadiantRunningWithoutMTPlugins(t *testing.T) {
	root, a, b := install(t)
	m := radianttest.NewMachine()
	m.Run(&radianttest.Started{Fake: radianttest.New(61, b), Unloaded: true, Modules: []string{"radiant_modtools.exe"}})
	_, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: bridge(t)})
	if err == nil || !strings.Contains(err.Error(), "the map tools need MTPlugins") || !strings.Contains(err.Error(), "close the Radiant of pid 61") {
		t.Errorf("err = %v", err)
	}
	if c := m.Controls(); c != nil {
		t.Errorf("controls %q, want none", c)
	}
}

func TestOpenSaysWhyRadiantCouldNotStart(t *testing.T) {
	for name, tc := range map[string]struct {
		noBridge, noExe bool
		mtplugins       string // MTPlugins' loader: enabled=… ("" for 1), "none" or "proxy" (another program's d3d9.dll)
		onStart         func(int, string, string, []string) *radianttest.Started
		want            string
	}{
		"no MTPlugins":          {mtplugins: "none", onStart: starting(0, 0), want: "the map tools need MTPlugins, which loads"},
		"another d3d9.dll":      {mtplugins: "proxy", onStart: starting(0, 0), want: "is another program's (no RadiantLoader.ini beside it)"},
		"MTPlugins turned off":  {mtplugins: "0", onStart: starting(0, 0), want: "which is turned off (enabled=0"},
		"no plugin beside t7kb": {noBridge: true, onStart: starting(0, 0, "RadiantPlugins.dll"), want: "Radiant bridge isn't beside it"},
		"no Radiant":            {noExe: true, want: "no Radiant at"},
		"exits":                 {want: "exited before its bridge answered"},
		"MTPlugins' host late":  {onStart: starting(0, 0), want: "its host never answered in Radiant"},
		"map never opens":       {onStart: starting(0, time.Hour, "RadiantPlugins.dll"), want: `the map Radiant has open is still ""`},
		"the bridge never loads": {onStart: func(_ int, exe, _ string, _ []string) *radianttest.Started {
			return &radianttest.Started{Fake: radianttest.New(0, ""), Silent: true, Modules: []string{exe, "RadiantPlugins.dll"}}
		}, want: "its bridge never answered"},
	} {
		t.Run(name, func(t *testing.T) {
			root, a, _ := install(t)
			if tc.noExe {
				os.Remove(filepath.Join(root, "bin", "radiant_modtools.exe"))
			}
			switch tc.mtplugins {
			case "none":
			case "proxy":
				writeFile(t, filepath.Join(root, "bin", "d3d9.dll"), "another")
			case "":
				withMTPlugins(t, root, "1")
			default:
				withMTPlugins(t, root, tc.mtplugins)
			}
			dir := bridge(t)
			if tc.noBridge {
				dir = t.TempDir()
			}
			m := radianttest.NewMachine()
			m.OnStart = tc.onStart
			c, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			_, err := radiant.Open(c, m, radiant.OpenOptions{Root: root, Map: a, Bridge: dir})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

// A Radiant still running the bridge an earlier t7kb injected is closed and
// opened again: its own host would clash with MTPlugins'. One that runs
// MTPlugins' host too had it step aside, and gets the plugin.
func TestOpenSaysToRestartARadiantRunningAnOldBridge(t *testing.T) {
	root, a, b := install(t)
	withMTPlugins(t, root, "1")
	old := filepath.Join("t7kb", "T7RadiantBridge-1.2.2.dll")
	m := radianttest.NewMachine()
	m.Run(&radianttest.Started{Fake: radianttest.New(71, b), Unloaded: true, Modules: []string{"radiant_modtools.exe", old}})
	if _, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: bridge(t)}); err == nil ||
		!strings.Contains(err.Error(), "runs the bridge T7RadiantBridge-1.2.2.dll, which doesn't answer: close Radiant") {
		t.Errorf("err = %v", err)
	}
	m = radianttest.NewMachine()
	m.Run(&radianttest.Started{Fake: radianttest.New(72, b), Unloaded: true, Modules: append(host(root), old)})
	if got, err := open(t, m, radiant.OpenOptions{Root: root, Map: a, Bridge: bridge(t)}); err != nil || got.PID != 72 {
		t.Errorf("beside MTPlugins' host: %+v, %v", got, err)
	}
}

func TestOpenNamesTheDialogThatHoldsUpTheLoad(t *testing.T) {
	root, a, b := install(t)
	f := radianttest.New(5, b)
	f.Handle("reload", func(f *radianttest.Fake, _ string, _ []byte) radianttest.Reply {
		f.Dialog = "Map has errors"
		return radianttest.OK("", nil)
	})
	c, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := radiant.Open(c, radianttest.NewMachine(f), radiant.OpenOptions{Root: root, Map: a})
	if err == nil || !strings.Contains(err.Error(), `the dialog "Map has errors" is open over the load`) {
		t.Errorf("err = %v", err)
	}
}

func TestOpenPassesOnARefusedReload(t *testing.T) {
	root, a, b := install(t)
	f := radianttest.New(5, b)
	f.Handle("reload", func(*radianttest.Fake, string, []byte) radianttest.Reply {
		return radianttest.Err("busy", "a mouse button is held")
	})
	if _, err := open(t, radianttest.NewMachine(f), radiant.OpenOptions{Root: root, Map: a}); !radiant.IsCode(err, "busy") {
		t.Errorf("err = %v", err)
	}
}

func TestConnectFindsTheOnlyRadiantOrSaysThereIsNone(t *testing.T) {
	if _, err := radiant.Connect(ctx(t), radianttest.NewMachine(), 0); err != radiant.ErrNoRadiant {
		t.Errorf("no Radiant: err = %v", err)
	}
	c, err := radiant.Connect(ctx(t), radianttest.NewMachine(radianttest.New(8, "")), 0)
	if err != nil || c.Hello.PID != 8 {
		t.Fatalf("one Radiant: %v", err)
	}
	c.Close()
	if _, err := radiant.Connect(ctx(t), radianttest.NewMachine(radianttest.New(8, "")), 9); err == nil || !strings.Contains(err.Error(), "pid 9") {
		t.Errorf("wrong pid: err = %v", err)
	}
}

func TestListSkipsARadiantThatWillNotTalk(t *testing.T) {
	mute := radianttest.New(3, "")
	mute.Handle("hello", func(*radianttest.Fake, string, []byte) radianttest.Reply { return radianttest.Err("version", "2") })
	busy := radianttest.New(4, "")
	busy.Handle("state", func(*radianttest.Fake, string, []byte) radianttest.Reply { return radianttest.Err("busy", "x") })
	ok := radianttest.New(5, `C:\a.map`)
	insts, err := radiant.List(ctx(t), radianttest.NewMachine(mute, busy, ok))
	if err != nil || len(insts) != 1 || insts[0].PID != 5 || insts[0].State.Map != `C:\a.map` {
		t.Errorf("list = %+v, %v", insts, err)
	}
}
