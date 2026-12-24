package gdt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSharedKeepsOneWorkspacePerInstallUntilReleased(t *testing.T) {
	t.Cleanup(Release)
	root := t.TempDir()
	if _, err := Shared(root); err == nil || !strings.Contains(err.Error(), "no deffiles/") {
		t.Fatalf("a folder that is no install: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "deffiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Shared(root); err == nil || !strings.Contains(err.Error(), "techsetdefs_stable") {
		t.Fatalf("an install with no techsets: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "share", "raw", "techsetdefs_stable"), 0o755); err != nil {
		t.Fatal(err)
	}
	w, err := Shared(root) // the failed calls kept nothing
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := Shared(root + string(filepath.Separator)); again != w {
		t.Error("the second call opened the install again")
	}
	Release()
	if again, _ := Shared(root); again == w {
		t.Error("the workspace outlived the release")
	}
}
