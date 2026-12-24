package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A script goes by the exit code: an edit refused for what it holds, or a
// check that finds an error, exits with 1 with its whole report on stdout.
func TestGDTExitCodeFollowsTheVerdict(t *testing.T) {
	root := fakeToolsRoot(t)
	one := `[{"asset":"ok","type":"material","set":{"materialType":"lit"}}]`
	bad := `[{"asset":"ok","type":"material","set":{"materialType":"lit"}},{"asset":"bad","type":"material","set":{"materialType":"lit","noCastShadow":"maybe","gloss":"x"}}]`
	edit := []string{"gdt", "edit", "--file", "source_data/exit.gdt"}
	oneBad := append(edit[:4:4], "--asset", "bad", "--type", "material", "--set", "noCastShadow=maybe")
	for _, tc := range []struct {
		name    string
		args    []string
		stdin   string
		code    int
		stderr  string
		written any
	}{
		{"a dry run with nothing wrong", append(edit[:4:4], "--batch", "-"), one, 0, "", false},
		{"a dry run with errors", append(edit[:4:4], "--batch", "-"), bad, 1, `error: not written: 2 errors (see "issues")`, false},
		{"a batch refused", append(edit[:4:4], "--batch", "-", "--write"), bad, 1, `error: not written: 2 errors (see "issues")`, false},
		{"one asset refused", append(oneBad, "--write"), "", 1, `error: not written: 1 error (see "issues")`, false},
		{"a batch written", append(edit[:4:4], "--batch", "-", "--write"), one, 0, "", true},
		{"a check with errors, summarised", []string{"gdt", "check", "source_data/test.gdt"}, "", 1, `error: 30 errors (see "issues")`, nil},
		{"a check of an asset with an error", []string{"gdt", "check", "source_data/test.gdt", "--asset", "m00"}, "", 1, `error: 1 error (see "issues")`, nil},
		{"a check with warnings alone", []string{"gdt", "check", "source_data/exit.gdt"}, "", 0, "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errs bytes.Buffer
			_, code := execute(append(tc.args, "--tools-path", root), strings.NewReader(tc.stdin), &out, &errs)
			if code != tc.code || strings.TrimSpace(errs.String()) != tc.stderr {
				t.Fatalf("exit %d, stderr %q", code, errs.String())
			}
			var m map[string]any
			if err := json.Unmarshal(out.Bytes(), &m); err != nil {
				t.Fatalf("the report isn't whole on stdout: %v\n%s", err, out.String())
			}
			if m["written"] != tc.written {
				t.Errorf("written = %v, want %v", m["written"], tc.written)
			}
			if _, err := os.Stat(filepath.Join(root, "source_data", "exit.gdt")); tc.written == false && err == nil {
				t.Error("the GDT was written")
			}
		})
	}
}
