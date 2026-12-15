package cli

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ensureDB makes sure the resolved t7kb.db exists. If it's missing but a
// sibling `t7kb.db.zip` is present, it unpacks it once (so the user just drops
// the downloaded zip next to the binary — no manual decompress step). The
// extract is atomic: it writes a .tmp and renames, so a crash mid-unpack never
// leaves a half-written db that looks valid. Several servers may unpack at once,
// as sessions restarted together after an update do: see unpackDB.
func ensureDB(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	zipPath := path + ".zip"
	if _, err := os.Stat(zipPath); err != nil {
		return fmt.Errorf("database not found: %s (and no %s to unpack beside it)",
			path, filepath.Base(zipPath))
	}
	fmt.Fprintf(os.Stderr, "unpacking %s (one-time)…\n", filepath.Base(zipPath))
	if err := unpackDB(zipPath, path); err != nil {
		return fmt.Errorf("unpack %s: %w", filepath.Base(zipPath), err)
	}
	return nil
}

// unpackDB extracts the t7kb.db entry from zipPath to dst, through a .tmp of its
// own: the first process done puts its copy in place, and the others, whose
// rename Windows refuses once a server has dst open, use that one.
// shortcut: each writes a whole copy (~3.3 GB) meanwhile, take a lock file if
// that fills disks.
func unpackDB(zipPath, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	entry := pickDBEntry(zr.File, filepath.Base(dst))
	if entry == nil {
		return fmt.Errorf("no database entry found in %s", filepath.Base(zipPath))
	}
	rc, err := entry.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := out.Name()
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		if _, statErr := os.Stat(dst); statErr != nil {
			return err
		}
	}
	// What a crash mid-unpack left goes; an unpack still running loses nothing
	// it needs, now that dst is there.
	left, _ := filepath.Glob(dst + "*.tmp")
	for _, p := range left {
		os.Remove(p)
	}
	return nil
}

// pickDBEntry returns the archive entry matching wantName, else the first file.
func pickDBEntry(files []*zip.File, wantName string) *zip.File {
	for _, f := range files {
		if filepath.Base(f.Name) == wantName {
			return f
		}
	}
	if len(files) > 0 {
		return files[0]
	}
	return nil
}
