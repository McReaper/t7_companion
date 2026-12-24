package cli

import (
	"github.com/McReaper/t7_companion/internal/gdt"
	"github.com/McReaper/t7_companion/internal/install"
)

// workspace is the GDT workspace of the mod tools asked for.
func workspace(toolsPath string) (*gdt.Workspace, error) {
	root, err := install.Tools(toolsPath)
	if err != nil {
		return nil, err
	}
	return gdt.Shared(root)
}
