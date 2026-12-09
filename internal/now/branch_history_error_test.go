package now

import (
	"context"
	"path/filepath"
	"testing"
)

// A git failure (timeout, missing object) must not be reported as "merged"
// or written to the branch cache, where it would persist across runs.
func TestReadBranchHistoryReportsFailureInsteadOfMerged(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "r")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/x")
	commitFile(t, repo, "x.txt", 3, "feat: x")

	b := Branch{Name: "feat/x"}
	err := readBranchHistory(context.Background(), Git{}, repo, "no-such-base", "main", false, &b)
	if err == nil {
		t.Fatal("readBranchHistory with an unreadable base returned nil error")
	}
	if b.Merged {
		t.Error("branch reported as merged although ahead/behind could not be read")
	}
}

func TestReadBranchHistorySucceedsForAReadableBranch(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "r")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/x")
	commitFile(t, repo, "x.txt", 3, "feat: x")

	b := Branch{Name: "feat/x"}
	if err := readBranchHistory(context.Background(), Git{}, repo, "main", "main", false, &b); err != nil {
		t.Fatalf("readBranchHistory: %v", err)
	}
	if b.Ahead != 1 || b.Merged {
		t.Errorf("got ahead=%d merged=%v, want ahead=1 merged=false", b.Ahead, b.Merged)
	}
}
