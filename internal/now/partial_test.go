package now

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A blob-less partial clone must be scanned without contacting its promisor
// remote: --shortstat would lazily fetch blobs (slow, network, credentials).
// Commits are still listed, ranked without line counts.
func TestScanPartialCloneNeverFetches(t *testing.T) {
	tmp := t.TempDir()
	origin := filepath.Join(tmp, "origin")
	newRepo(t, origin)
	gitT(t, origin, "config", "uploadpack.allowFilter", "true")
	gitT(t, origin, "checkout", "-q", "-b", "topic")
	commitFile(t, origin, "a.go", 40, "feat(core): add a")
	commitFile(t, origin, "b.go", 5, "fix(core): fix b")
	gitT(t, origin, "checkout", "-q", "main")

	clone := filepath.Join(tmp, "clone")
	gitT(t, tmp, "clone", "-q", "--filter=blob:none", "file://"+origin, clone)
	gitT(t, clone, "branch", "-q", "topic", "origin/topic")
	if err := os.Rename(origin, origin+".gone"); err != nil { // any lazy fetch now fails
		t.Fatal(err)
	}

	snap := Scan(context.Background(), []RepoInput{{Path: clone}}, scanOpts())
	r := repoByName(t, snap, "clone")
	var topic *Branch
	for i := range r.Branches {
		if r.Branches[i].Name == "topic" {
			topic = &r.Branches[i]
		}
	}
	if topic == nil {
		t.Fatalf("topic branch missing: %+v", r.Branches)
	}
	if len(topic.Significant) != 2 {
		t.Fatalf("want 2 significant commits from a partial clone, got %+v", topic.Significant)
	}
}
