package cli

import (
	"strings"
	"testing"
)

func TestSayToWritesWhatALineIsAboutForThePluginAlone(t *testing.T) {
	for _, tc := range []struct{ set, want string }{
		{"", "zm_x: a <b> & c\nno map\n"},
		{"1", `{"about":["build:zm_x","zm_x"],"line":"zm_x: a <b> & c"}` + "\n" + `{"about":[],"line":"no map"}` + "\n"},
	} {
		t.Setenv(aboutVar, tc.set)
		var b strings.Builder
		say := sayTo(&b)
		say([]string{"build:ZM_X", "zm_x"}, "zm_x: a <b> & c")
		say(nil, "no map")
		if b.String() != tc.want {
			t.Errorf("%s=%q:\n got %q\nwant %q", aboutVar, tc.set, b.String(), tc.want)
		}
	}
}
