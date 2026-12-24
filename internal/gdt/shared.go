package gdt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The workspaces Shared opened, by root in lower case: C:\x and c:/x are one
// install.
var (
	sharedMu sync.Mutex
	shared   = map[string]*Workspace{}
)

// Shared is the install's workspace, opened by the first call for its root and
// kept for the next ones: its index and its xmodels take seconds to read.
func Shared(root string) (*Workspace, error) {
	root = filepath.Clean(root)
	key := strings.ToLower(root)
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if w, ok := shared[key]; ok {
		return w, nil
	}
	if _, err := os.Stat(filepath.Join(root, "deffiles")); err != nil {
		return nil, fmt.Errorf("%s has no deffiles/ — not a BO3 mod-tools root", root)
	}
	w, err := Open(root)
	if err != nil {
		return nil, err
	}
	shared[key] = w
	return w, nil
}

// Release drops every workspace Shared keeps, and with each its index and
// xmodel caches (~250 MB on a full install), for the MCP server gone idle; the
// next call opens the root again from the caches on disk. A call already
// running keeps the workspace it holds.
func Release() {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	clear(shared)
}
