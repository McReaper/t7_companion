// Package atomicfile replaces a file whole: a reader, in this process or
// another, sees the old file or the new one, never part of either.
package atomicfile

import (
	"os"
	"path/filepath"
	"time"
)

// Write replaces path with data through a temp file of its own beside it, so
// two processes writing one path at once never write into the same temp file.
// Windows refuses the rename while another process holds path open (a reader,
// an antivirus scan): it tries again for a second.
func Write(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Chmod(0o644) // CreateTemp makes it 0600
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

func rename(from, to string) error {
	for i := 0; ; i++ {
		err := os.Rename(from, to)
		if err == nil || i == 20 {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}
