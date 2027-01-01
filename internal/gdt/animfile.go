package gdt

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/McReaper/t7_companion/internal/format/xanimbin"
)

// AnimFile reads the file an xanim's effective fields name, and returns its path
// relative to the root, "" when they name none.
func (w *Workspace) AnimFile(fields []Field) (string, *xanimbin.Anim, error) {
	var file string
	for _, f := range fields {
		if f.Key == "filename" {
			file = strings.ReplaceAll(Unquote(f.Value), `\`, "/")
		}
	}
	if file == "" {
		return "", nil, errors.New("the asset names no file")
	}
	rel := fileFields["xanim"]["filename"] + "/" + file
	b, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(rel)))
	if errors.Is(err, fs.ErrNotExist) {
		err = errors.New("the file isn't there")
	}
	if err != nil {
		return rel, nil, err
	}
	a, err := xanimbin.Read(b)
	return rel, a, err
}
