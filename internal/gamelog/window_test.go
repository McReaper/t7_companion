package gamelog

import (
	"slices"
	"strings"
	"testing"
)

// The windows a French game showed on a map linked in English only, as read
// from it: the game's own window, the fatal error's dialog, and the console it
// opens beside it.
func zoneErrorWindows() []window {
	console := strings.Join([]string{
		"Command line: +set developer 2 +set logfile 2 +set fs_game zm_x +devmap zm_x",
		`Error: Waited 737 msec for missing asset "debug_sphere_exterior".`,
		"Starting up server with abort_on_error TRUE",
		`Error: couldn't exec mod.cfg`,
		`Error: Could not find material "specialty_giant_instakill_zombies".`,
		`Error: Could not find material "specialty_giant_doublepoints_zombies".`,
		`Error: Could not find material "specialty_giant_firesale_zombies".`,
		`Error: Could not find material "t7_hud_zm_powerup_giant_deathmachine".`,
		"", "",
		"ERROR: Could not find zone 'fr_zm_x'",
		"", "",
	}, "\r\n")
	return []window{
		{Class: "CoDBlackOps", Title: "Call of Duty®  - ship - Reapy"},
		{Class: dialogClass, Title: "Erreur fatale", Controls: []control{{"Button", "OK"}, {"Static", "ERROR: Could not find zone 'fr_zm_x'\n"}}},
		{Class: consoleClass, Title: "CoD Black Ops III Console", Controls: []control{{"Edit", console}}},
	}
}

func TestDialogErrorsSayTheDialogThenTheConsolesLastLines(t *testing.T) {
	got := dialogErrors(zoneErrorWindows())
	want := []string{
		`the game opened a dialog, "Erreur fatale": ERROR: Could not find zone 'fr_zm_x' [OK]`,
		`console: Error: couldn't exec mod.cfg`,
		`console: Error: Could not find material "specialty_giant_instakill_zombies".`,
		`console: Error: Could not find material "specialty_giant_doublepoints_zombies".`,
		`console: Error: Could not find material "specialty_giant_firesale_zombies".`,
		`console: Error: Could not find material "t7_hud_zm_powerup_giant_deathmachine".`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestDialogErrorsReadEveryDialog(t *testing.T) {
	for name, c := range map[string]struct {
		ws   []window
		want []string
	}{
		"no dialog, the console alone": {zoneErrorWindows()[2:], nil},
		"no window":                    {nil, nil},
		"a question, its lines and buttons joined, no console": {
			[]window{{Class: dialogClass, Title: "Mode Sans échec", Controls: []control{
				{"Static", "Votre jeu ne s'est pas éteint correctement.\r\n\r\nRemarque : le mode Sans échec  modifiera vos paramètres."},
				{"Button", "&Oui"}, {"Button", "&Non"}, {"Static", ""}}}},
			[]string{`the game opened a dialog, "Mode Sans échec": Votre jeu ne s'est pas éteint correctement. Remarque : le mode Sans échec modifiera vos paramètres. [Oui] [Non]`},
		},
		"a dialog with no text": {
			[]window{{Class: dialogClass, Title: "Erreur"}},
			[]string{`the game opened a dialog, "Erreur":`},
		},
		"a console of fewer lines than the tail, one of them the dialog's": {
			[]window{
				{Class: consoleClass, Controls: []control{{"Edit", "loading\nERROR: bad\n"}}},
				{Class: dialogClass, Title: "Erreur fatale", Controls: []control{{"Static", "ERROR: bad"}}},
			},
			[]string{`the game opened a dialog, "Erreur fatale": ERROR: bad`, "console: loading"},
		},
	} {
		if got := dialogErrors(c.ws); !slices.Equal(got, c.want) {
			t.Errorf("%s:\n%q\nwant\n%q", name, got, c.want)
		}
	}
}

// The box of a failed check of linker_modtools, as read from it.
func TestToolDialogsSayWhatAToolStoppedOn(t *testing.T) {
	box := window{Class: dialogClass, Title: "SANITY CHECK FAILURE... (this text is on the clipboard)", Controls: []control{
		{"Button", "&Abort"}, {"Button", "&Retry"}, {"Button", "&Ignore"},
		{"Static", "\nsurfaceTypeName '<error>' not in surfaceTypeParms array\nC:\\bo3\\bin\\linker_modtools.exe\nq:\\t7\\pc\\code\\src\\techsetdef\\techsetdef.cpp:2352\n"}}}
	got := toolDialogs([]window{{Class: "Qt5QWindowToolSaveBits", Title: "Light Export"}, box})
	want := `"SANITY CHECK FAILURE...": surfaceTypeName '<error>' not in surfaceTypeParms array q:\t7\pc\code\src\techsetdef\techsetdef.cpp:2352`
	if len(got) != 1 || got[0].String() != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if got := toolDialogs([]window{{Class: "Qt5QWindowToolSaveBits"}}); got != nil {
		t.Errorf("a window that is no message box: %q", got)
	}
}
