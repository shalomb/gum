package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func setHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	return home
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestCacheDirIsNamedKenno(t *testing.T) {
	home := setHome(t)
	if got, want := CacheDir(), filepath.Join(home, ".cache", "kenno"); got != want {
		t.Errorf("CacheDir() = %q, want %q", got, want)
	}
}

func TestCacheDirHonoursXDG(t *testing.T) {
	setHome(t)
	xdg := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", xdg)
	if got, want := CacheDir(), filepath.Join(xdg, "kenno"); got != want {
		t.Errorf("CacheDir() = %q, want %q", got, want)
	}
}

func TestDatabasePathIsKennoDB(t *testing.T) {
	home := setHome(t)
	if got, want := DatabasePath(), filepath.Join(home, ".cache", "kenno", "kenno.db"); got != want {
		t.Errorf("DatabasePath() = %q, want %q", got, want)
	}
}

func TestAdoptLegacyCacheKeepsExistingIndex(t *testing.T) {
	home := setHome(t)
	legacy := filepath.Join(home, ".cache", "gum")
	write(t, filepath.Join(legacy, "gum.db"), "index")
	write(t, filepath.Join(legacy, "gum.db-wal"), "wal")
	write(t, filepath.Join(legacy, "projects.json"), "cache")

	if err := AdoptLegacyCache(); err != nil {
		t.Fatalf("AdoptLegacyCache: %v", err)
	}

	if got := read(t, DatabasePath()); got != "index" {
		t.Errorf("database content = %q, want the legacy index", got)
	}
	if got := read(t, DatabasePath()+"-wal"); got != "wal" {
		t.Errorf("wal content = %q, want the legacy wal", got)
	}
	if got := read(t, filepath.Join(CacheDir(), "projects.json")); got != "cache" {
		t.Errorf("cache file = %q, want legacy cache file", got)
	}
	// Old paths (cron jobs, scripts) still resolve to the same data.
	if got := read(t, filepath.Join(legacy, "projects.json")); got != "cache" {
		t.Errorf("legacy path no longer resolves: %q", got)
	}
}

func TestAdoptLegacyCacheNeverOverwritesKenno(t *testing.T) {
	home := setHome(t)
	write(t, filepath.Join(home, ".cache", "gum", "gum.db"), "old")
	write(t, DatabasePath(), "new")

	if err := AdoptLegacyCache(); err != nil {
		t.Fatalf("AdoptLegacyCache: %v", err)
	}
	if got := read(t, DatabasePath()); got != "new" {
		t.Errorf("kenno database overwritten: %q", got)
	}
	if got := read(t, filepath.Join(home, ".cache", "gum", "gum.db")); got != "old" {
		t.Errorf("legacy data lost: %q", got)
	}
}

func TestAdoptLegacyCacheWithNothingToAdopt(t *testing.T) {
	setHome(t)
	if err := AdoptLegacyCache(); err != nil {
		t.Fatalf("AdoptLegacyCache: %v", err)
	}
	if _, err := os.Stat(CacheDir()); !os.IsNotExist(err) {
		t.Errorf("CacheDir created with nothing to adopt: %v", err)
	}
}

func TestConfigFilePrefersKennoThenFallsBackToGum(t *testing.T) {
	home := setHome(t)
	legacy := filepath.Join(home, ".config", "gum", "config.yaml")
	write(t, legacy, "legacy")
	if got := ConfigFile(); got != legacy {
		t.Errorf("ConfigFile() = %q, want legacy %q while kenno config absent", got, legacy)
	}
	kenno := filepath.Join(home, ".config", "kenno", "config.yaml")
	write(t, kenno, "kenno")
	if got := ConfigFile(); got != kenno {
		t.Errorf("ConfigFile() = %q, want %q", got, kenno)
	}
}

// The kenno dir must only ever appear complete: a concurrent process that
// sees ~/.cache/kenno must also see kenno.db, never an empty dir.
func TestAdoptLegacyCacheRevealsKennoDirOnlyWithItsIndex(t *testing.T) {
	home := setHome(t)
	legacy := filepath.Join(home, ".cache", "gum")
	write(t, filepath.Join(legacy, "gum.db"), "index")

	var sawIncomplete bool
	rename = func(from, to string) error {
		if err := os.Rename(from, to); err != nil {
			return err
		}
		if _, err := os.Stat(CacheDir()); err == nil {
			if _, err := os.Stat(DatabasePath()); err != nil {
				sawIncomplete = true
			}
		}
		return nil
	}
	t.Cleanup(func() { rename = os.Rename })

	if err := AdoptLegacyCache(); err != nil {
		t.Fatalf("AdoptLegacyCache: %v", err)
	}
	if sawIncomplete {
		t.Error("kenno cache dir was visible before kenno.db was in it")
	}
}

// A process that loses the adoption race to another one must not fail.
func TestAdoptLegacyCacheLosingTheRaceIsNotAnError(t *testing.T) {
	home := setHome(t)
	legacy := filepath.Join(home, ".cache", "gum")
	write(t, filepath.Join(legacy, "gum.db"), "index")

	rename = func(from, to string) error {
		if from == legacy {
			// Another kenno process wins in between our checks and our move.
			rename = os.Rename
			if err := os.Rename(from, to); err != nil {
				return err
			}
		}
		return os.Rename(from, to)
	}
	t.Cleanup(func() { rename = os.Rename })

	if err := AdoptLegacyCache(); err != nil {
		t.Errorf("losing the race returned %v, want nil", err)
	}
	if got := read(t, DatabasePath()); got != "index" {
		t.Errorf("database = %q, want the legacy index", got)
	}
}

// An adoption interrupted after the directory moved (by an older kenno)
// finishes on the next run.
func TestAdoptLegacyCacheFinishesAnInterruptedAdoption(t *testing.T) {
	setHome(t)
	write(t, filepath.Join(CacheDir(), "gum.db"), "index")

	if err := AdoptLegacyCache(); err != nil {
		t.Fatalf("AdoptLegacyCache: %v", err)
	}
	if got := read(t, DatabasePath()); got != "index" {
		t.Errorf("database = %q, want the stranded gum.db", got)
	}
}

// kenno.db must be renamed last: once it exists, its WAL is already beside it,
// so an interruption can never strand uncommitted WAL frames as gum.db-wal.
func TestAdoptLegacyCacheRenamesTheIndexAfterItsWAL(t *testing.T) {
	home := setHome(t)
	legacy := filepath.Join(home, ".cache", "gum")
	write(t, filepath.Join(legacy, "gum.db"), "index")
	write(t, filepath.Join(legacy, "gum.db-wal"), "wal")

	rename = func(from, to string) error {
		if filepath.Base(to) == "kenno.db" {
			if _, err := os.Stat(filepath.Join(filepath.Dir(from), "gum.db-wal")); err == nil {
				t.Error("kenno.db created while its WAL was still gum.db-wal")
			}
		}
		return os.Rename(from, to)
	}
	t.Cleanup(func() { rename = os.Rename })

	if err := AdoptLegacyCache(); err != nil {
		t.Fatalf("AdoptLegacyCache: %v", err)
	}
}
