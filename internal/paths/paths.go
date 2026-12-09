// Package paths resolves where kenno keeps its cache, index and config,
// and adopts data left by its former name, gum.
package paths

import (
	"errors"
	"os"
	"path/filepath"
)

const (
	name       = "kenno"
	legacyName = "gum"
)

func xdg(env, fallback string) string {
	if dir := os.Getenv(env); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), fallback)
}

// CacheDir is $XDG_CACHE_HOME/kenno (default ~/.cache/kenno).
func CacheDir() string { return filepath.Join(xdg("XDG_CACHE_HOME", ".cache"), name) }

// DatabasePath is the SQLite index inside CacheDir.
func DatabasePath() string { return filepath.Join(CacheDir(), name+".db") }

func legacyCacheDir() string { return filepath.Join(xdg("XDG_CACHE_HOME", ".cache"), legacyName) }

// ConfigFile is $XDG_CONFIG_HOME/kenno/config.yaml; while that is absent,
// a config left at the legacy gum path is used instead.
func ConfigFile() string {
	base := xdg("XDG_CONFIG_HOME", ".config")
	current := filepath.Join(base, name, "config.yaml")
	if _, err := os.Stat(current); err == nil {
		return current
	}
	legacy := filepath.Join(base, legacyName, "config.yaml")
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return current
}

// AdoptLegacyCache moves a gum cache to the kenno location once and leaves
// a gum -> kenno symlink, so old paths in cron jobs and scripts still resolve.
//
// It is safe to run concurrently and to rerun after an interruption: the
// index is renamed to kenno.db inside the gum dir first, so the kenno dir
// only ever appears, atomically, with its index; a process that loses the
// race finishes quietly. It never overwrites or deletes data.
func AdoptLegacyCache() error {
	current, legacy := CacheDir(), legacyCacheDir()
	if _, err := os.Lstat(current); err == nil {
		return renameIndex(current)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	info, err := os.Lstat(legacy)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return nil
	}
	if err := renameIndex(legacy); err != nil {
		return err
	}
	if err := rename(legacy, current); err != nil {
		if _, statErr := os.Stat(current); statErr == nil {
			return renameIndex(current) // another process adopted it first
		}
		return err
	}
	if err := os.Symlink(name, legacy); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

// renameIndex renames gum.db and its WAL and SHM files to kenno.db* in dir,
// unless a kenno.db is already there. The main file goes last, so kenno.db
// existing means its WAL and SHM are already beside it.
func renameIndex(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, name+".db")); err == nil {
		return nil
	}
	for _, suffix := range []string{"-wal", "-shm", ""} {
		from := filepath.Join(dir, legacyName+".db"+suffix)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if err := rename(from, filepath.Join(dir, name+".db"+suffix)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// rename is os.Rename; tests replace it to interleave a concurrent process.
var rename = os.Rename
