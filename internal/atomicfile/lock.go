package atomicfile

import "os"

// Lock waits until no other holder has the lock file at path, in this process
// or another, then holds it until unlock. The system frees it when its process
// ends, however it ends: a crash leaves the empty file, which locks nothing.
func Lock(path string) (unlock func(), err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() { unlockFile(f); _ = f.Close() }, nil
}
