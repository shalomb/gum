package now

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// kenno can run inside a git hook or `git rebase --exec`, where git exports
// GIT_DIR and friends. Scans must still look at the repository they were
// pointed at, not the caller's.
func TestGitRunIgnoresInheritedRepoLocation(t *testing.T) {
	target := t.TempDir()
	gitT(t, target, "init", "-q", "-b", "main")
	caller := t.TempDir()
	gitT(t, caller, "init", "-q", "-b", "main")

	t.Setenv("GIT_DIR", filepath.Join(caller, ".git"))
	t.Setenv("GIT_WORK_TREE", caller)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(caller, ".git", "index"))

	out, err := Git{}.Run(context.Background(), target, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got, _ := filepath.EvalSymlinks(strings.TrimSpace(out))
	want, _ := filepath.EvalSymlinks(target)
	if got != want {
		t.Errorf("git ran in %q, want the scanned repo %q", got, want)
	}
}
