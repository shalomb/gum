package now

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Cache remembers each repo's last scan keyed by its git metadata mtime, so
// a repo whose metadata has not moved costs a stat instead of git calls.
// Hot repos bypass it: unstaged edits never touch .git metadata.
type Cache struct {
	mu      sync.Mutex
	Entries map[string]cacheEntry `json:"entries"`
	Hits    int                   `json:"-"`
}

type cacheEntry struct {
	Mtime time.Time `json:"mtime"`
	Keep  bool      `json:"keep"`
	Repo  *Repo     `json:"repo,omitempty"`
}

func NewCache() *Cache { return &Cache{Entries: map[string]cacheEntry{}} }

func (c *Cache) get(path string) (cacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.Entries[path]
	return e, ok
}

func (c *Cache) put(path string, e cacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Entries[path] = e
}

func (c *Cache) hit() {
	c.mu.Lock()
	c.Hits++
	c.mu.Unlock()
}

// LoadCache reads a cache file; a missing file is an empty cache.
func LoadCache(path string) (*Cache, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return NewCache(), nil
	}
	if err != nil {
		return nil, err
	}
	c := NewCache()
	if err := json.Unmarshal(raw, c); err != nil {
		return NewCache(), nil // a corrupt cache only costs a full scan
	}
	if c.Entries == nil {
		c.Entries = map[string]cacheEntry{}
	}
	return c, nil
}

// Save writes the cache atomically.
func (c *Cache) Save(path string) error {
	c.mu.Lock()
	raw, err := json.Marshal(c)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
