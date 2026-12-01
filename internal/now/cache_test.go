package now

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// A warm repo whose metadata mtime has not moved is served from the cache
// without running git; a hot repo is always rescanned (unstaged edits do not
// touch .git metadata, so its dirtiness must be read live).
func TestScanCacheReusesUnchangedWarmRepo(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	opts := scanOpts()
	opts.Now = time.Now().Add(72 * time.Hour) // warm
	opts.Cache = NewCache()

	first := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if len(first.Repos) != 1 || first.Repos[0].Tier != TierWarm {
		t.Fatalf("want one warm repo, got %+v", first.Repos)
	}
	if opts.Cache.Hits != 0 {
		t.Fatalf("first scan hit the cache")
	}

	second := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.Hits != 1 {
		t.Fatalf("second scan of unchanged warm repo: hits=%d, want 1", opts.Cache.Hits)
	}
	if len(second.Repos) != 1 || len(second.Repos[0].Branches) != len(first.Repos[0].Branches) {
		t.Fatalf("cached repo differs: %+v", second.Repos)
	}

	// A commit moves the metadata mtime: rescan.
	time.Sleep(1100 * time.Millisecond) // mtimes are compared at 1s resolution
	commitFile(t, proj, "later.txt", 1, "feat: later")
	Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.Hits != 1 {
		t.Fatalf("changed repo served from cache: hits=%d", opts.Cache.Hits)
	}
}

func TestScanCacheAlwaysRescansHotRepo(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	opts := scanOpts() // now: hot
	opts.Cache = NewCache()
	Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.Hits != 0 {
		t.Fatalf("hot repo served from cache: hits=%d", opts.Cache.Hits)
	}
}

func TestCacheRoundTripsThroughFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	c := NewCache()
	c.put("/r", cacheEntry{Mtime: time.Unix(100, 0).UTC(), Keep: false})
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCache(path)
	if err != nil {
		t.Fatal(err)
	}
	if e, ok := got.get("/r"); !ok || !e.Mtime.Equal(time.Unix(100, 0)) || e.Keep {
		t.Fatalf("round trip: %+v %v", e, ok)
	}
	if _, err := LoadCache(filepath.Join(t.TempDir(), "missing.json")); err != nil {
		t.Fatalf("missing cache file must be an empty cache, got %v", err)
	}
}
