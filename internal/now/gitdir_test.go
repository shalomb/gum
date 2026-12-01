package now

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sameFile(t *testing.T, a, b string) {
	t.Helper()
	ra, _ := filepath.EvalSymlinks(a)
	rb, _ := filepath.EvalSymlinks(b)
	if ra != rb {
		t.Fatalf("paths differ: %s vs %s", a, b)
	}
}

func TestLocateRepoOrdinaryAndWorktree(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "proj")
	newRepo(t, repo)
	wt := filepath.Join(repo, ".worktrees", "topic")
	gitT(t, repo, "worktree", "add", "-q", "-b", "topic", wt)

	for _, p := range []string{repo, wt} {
		loc, err := LocateRepo(p)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		sameFile(t, loc.Root, repo)
		sameFile(t, loc.CommonDir, filepath.Join(repo, ".git"))
	}
}

func TestLocateRepoBare(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	newRepo(t, src)
	bare := filepath.Join(tmp, "x.git")
	gitT(t, tmp, "clone", "-q", "--bare", src, bare)
	wt := filepath.Join(bare, ".worktrees", "main")
	gitT(t, bare, "worktree", "add", "-q", wt, "main")

	for _, p := range []string{bare, wt} {
		loc, err := LocateRepo(p)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		sameFile(t, loc.Root, bare)
		sameFile(t, loc.CommonDir, bare)
	}
}

func TestLocateRepoNotARepo(t *testing.T) {
	if _, err := LocateRepo(t.TempDir()); err == nil {
		t.Fatal("want error for plain directory")
	}
	if _, err := LocateRepo(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("want error for missing path")
	}
}

func TestMetadataMtimeIsMaxOfSources(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "proj")
	newRepo(t, repo)
	wt := filepath.Join(repo, ".worktrees", "topic")
	gitT(t, repo, "worktree", "add", "-q", "-b", "topic", wt)
	common := filepath.Join(repo, ".git")

	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, p := range []string{"logs/HEAD", "index", "packed-refs", "refs/heads"} {
		_ = os.Chtimes(filepath.Join(common, p), old, old)
	}
	if idx, _ := filepath.Glob(filepath.Join(common, "worktrees", "*", "index")); len(idx) == 1 {
		_ = os.Chtimes(idx[0], old, old)
	}
	// Make the linked worktree's own HEAD log the newest source.
	entries, _ := filepath.Glob(filepath.Join(common, "worktrees", "*", "logs", "HEAD"))
	if len(entries) != 1 {
		t.Fatalf("expected one worktree HEAD log, got %v", entries)
	}
	want := time.Date(2024, 5, 5, 5, 5, 5, 0, time.UTC)
	if err := os.Chtimes(entries[0], want, want); err != nil {
		t.Fatal(err)
	}
	if got := MetadataMtime(common); !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if got := MetadataMtime(filepath.Join(tmp, "nothing")); !got.IsZero() {
		t.Fatalf("missing dir: got %v want zero", got)
	}
}
