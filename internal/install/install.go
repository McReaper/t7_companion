// Package install says where things are on a BO3 install: the mod tools, the
// game, and what belongs to a map or a mod. Every rule about it is here, and
// nowhere else: the environment that names the roots, the folders a map and a
// mod are under, which of the two a name is.
//
// The two roots are one folder on a standard install, the mod tools going into
// the game's. It checks neither: what a root must hold depends on what is asked
// of it (its GDTs, its linker), so whoever asks checks it.
package install

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	errTools = errors.New("no mod-tools path: pass tools_path / --tools-path or set TA_TOOLS_PATH")
	errGame  = errors.New("no game path: pass tools_path / --tools-path or set TA_TOOLS_PATH (or TA_GAME_PATH)")
)

// Tools is the mod tools' root: the path asked for, else $TA_TOOLS_PATH.
func Tools(path string) (string, error) {
	if root := first(path, os.Getenv("TA_TOOLS_PATH")); root != "" {
		return root, nil
	}
	return "", errTools
}

// Game is the game's root: the path asked for, else $TA_GAME_PATH, else the mod
// tools' own, asked for or not.
func Game(path, tools string) (string, error) {
	if root := first(path, os.Getenv("TA_GAME_PATH"), tools, os.Getenv("TA_TOOLS_PATH")); root != "" {
		return root, nil
	}
	return "", errGame
}

// first is the first path that isn't empty, with no separator at its end.
func first(paths ...string) string {
	for _, p := range paths {
		if p = strings.TrimRight(p, `\/`); p != "" {
			return p
		}
	}
	return ""
}

// Of is the mod tools' root a file is in: the nearest folder above it that
// holds deffiles, else $TA_TOOLS_PATH, "" for none.
func Of(file string) string {
	if file != "" {
		for d := filepath.Dir(file); ; d = filepath.Dir(d) {
			if isDir(filepath.Join(d, "deffiles")) {
				return d
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	root, _ := Tools("")
	return root
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
