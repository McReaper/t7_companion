package zone

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
	_ "time/tzdata" // the zones, on a machine that has none
)

// The linker's stamp of a file moves by an hour with the season of the link.
// Neither season may make an untouched file look changed, nor hide a change.
func TestChangedAcrossDaylightSaving(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	local := time.Local
	time.Local = paris
	defer func() { time.Local = local }()

	summer, winter := time.Date(2025, 7, 1, 12, 0, 0, 0, paris), time.Date(2025, 12, 1, 12, 0, 0, 0, paris)
	for _, c := range []struct {
		name          string
		saved, link   time.Time
		stamped, edit time.Duration
	}{
		{"saved in summer, linked in winter", summer, winter, -time.Hour, time.Second},
		{"saved in winter, linked in summer", winter, summer, time.Hour, time.Second},
		{"both in winter", winter, winter.Add(24 * time.Hour), 0, time.Second},
	} {
		dir := t.TempDir()
		src, deps := filepath.Join(dir, "a.gsc"), filepath.Join(dir, "zm_x.deps")
		for f, text := range map[string]string{src: "", deps: fmt.Sprintf("version,1,2\n\tfile,%s,%d,\n", src, c.saved.Add(c.stamped).Unix())} {
			if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for saved, want := range map[time.Time][]string{c.saved: nil, c.saved.Add(c.edit): {src}} {
			if err := os.Chtimes(src, saved, saved); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(deps, c.link, c.link); err != nil {
				t.Fatal(err)
			}
			if got, err := Changed(dir, "zm_x"); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("%s, file of %s: %v, %v, want %v", c.name, saved, got, err, want)
			}
		}
	}
}
