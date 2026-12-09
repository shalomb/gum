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

// AdoptLegacyCache moves a gum cache to the kenno location once, renames the
// index to kenno.db, and leaves a gum -> kenno symlink so old paths in cron
// jobs and scripts still resolve. It never overwrites or deletes data: if a
// kenno cache already exists, nothing happens.
func AdoptLegacyCache() error {
	current, legacy := CacheDir(), legacyCacheDir()
	if _, err := os.Lstat(current); err == nil || !errors.Is(err, os.ErrNotExist) {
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
	if err := os.Rename(legacy, current); err != nil {
		return err
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		from := filepath.Join(current, legacyName+".db"+suffix)
		if _, err := os.Stat(from); err == nil {
			if err := os.Rename(from, filepath.Join(current, name+".db"+suffix)); err != nil {
				return err
			}
		}
	}
	return os.Symlink(name, legacy)
}
