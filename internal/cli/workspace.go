package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/McReaper/t7_companion/internal/gdt"
	"github.com/McReaper/t7_companion/internal/install"
)

var (
	wsMu    sync.Mutex
	wsCache = map[string]*gdt.Workspace{}
)

// workspace opens (and caches, for the long-lived MCP server) the mod-tools root.
func workspace(toolsPath string) (*gdt.Workspace, error) {
	root, err := install.Tools(toolsPath)
	if err != nil {
		return nil, err
	}
	root = filepath.Clean(root)
	key := strings.ToLower(root) // C:\x and c:/x are one install
	wsMu.Lock()
	defer wsMu.Unlock()
	if w, ok := wsCache[key]; ok {
		return w, nil
	}
	if _, err := os.Stat(root + "/deffiles"); err != nil {
		return nil, fmt.Errorf("%s has no deffiles/ — not a BO3 mod-tools root", root)
	}
	w, err := gdt.Open(root)
	if err != nil {
		return nil, err
	}
	wsCache[key] = w
	return w, nil
}

// releaseWorkspaces drops every cached workspace, and with it its index and
// xmodel caches (~250 MB on a full install), for the MCP server gone idle; the
// next call opens the root again from the caches on disk. A call already
// running keeps the workspace it holds.
func releaseWorkspaces() {
	wsMu.Lock()
	defer wsMu.Unlock()
	clear(wsCache)
}

// ---- operations shared by CLI and MCP
