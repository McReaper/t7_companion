package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGameExitSaysSteamRefusedIt(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{errors.New("exit status 1"), "the game exited right after starting (exit status 1) — is Steam running"},
		{nil, "the game exited right after starting — is Steam running"},
	} {
		if sr := gameExit(c.err); sr.OK || len(sr.Errors) != 1 || !strings.HasPrefix(sr.Errors[0], c.want) {
			t.Errorf("%v: %+v, want %q", c.err, sr, c.want)
		}
	}
}

func TestLinkLanguageIsTheAskedOneElseTheGamesElseEnglish(t *testing.T) {
	for _, c := range []struct {
		asked, localization, manifest, lang, note string
	}{
		{"german", "french" + "\r\n", "", "german", ""},
		{"", "french\r\n\r\nWIN_COULDNT_START_PROCESS\r\n", "", "french", "language french: the game's, from its localization.txt"},
		{"", "\ufeff\r\n French \r\n", "", "french", "language french: the game's, from its localization.txt"},
		{"", "WIN_COULDNT_START_PROCESS\r\n", "\t\t\"language\"\t\t\"German\"\r\n", "german", "language german: the game's, from its Steam's appmanifest_311210.acf"},
		{"", "", "\t\t\"language\"\t\t\"spanish\"\n", "spanish", "language spanish: the game's, from its Steam's appmanifest_311210.acf"},
		{"", "", "\"name\" \"x\"\n", "english", "language english: the game's install names none (localization.txt, Steam's manifest)"},
		{"", "", "", "english", "language english: the game's install names none (localization.txt, Steam's manifest)"},
	} {
		steamapps := t.TempDir()
		game := filepath.Join(steamapps, "common", "Call of Duty Black Ops III")
		if err := os.MkdirAll(game, 0o755); err != nil {
			t.Fatal(err)
		}
		if c.localization != "" {
			if err := os.WriteFile(filepath.Join(game, "localization.txt"), []byte(c.localization), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if c.manifest != "" {
			if err := os.WriteFile(filepath.Join(steamapps, "appmanifest_311210.acf"), []byte(c.manifest), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if lang, note := linkLanguage(c.asked, game); lang != c.lang || note != c.note {
			t.Errorf("asked %q, localization %q, manifest %q: %q %q", c.asked, c.localization, c.manifest, lang, note)
		}
	}
}
