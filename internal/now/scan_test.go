package now

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func scanOpts() Options {
	return Options{Thresholds: DefaultThresholds, Now: time.Now(), GitTimeout: 20 * time.Second}
}

func repoByName(t *testing.T, s Snapshot, name string) Repo {
	t.Helper()
	for _, r := range s.Repos {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("repo %q not in snapshot (have %d repos)", name, len(s.Repos))
	return Repo{}
}

func branchByName(t *testing.T, r Repo, name string) Branch {
	t.Helper()
	for _, b := range r.Branches {
		if b.Name == name {
			return b
		}
	}
	t.Fatalf("branch %q not in repo %s", name, r.Name)
	return Branch{}
}

// buildFixture creates a "proj" repo with an origin, a feature branch with
// conventional commits (one unpushed), a dirty worktree, a stash, and an orphan
// pi-subagents branch whose worktree directory was deleted.
func buildFixture(t *testing.T, tmp string) (proj string) {
	t.Helper()
	remote := filepath.Join(tmp, "origin.git")
	gitT(t, tmp, "init", "-q", "--bare", "-b", "main", remote)
	proj = filepath.Join(tmp, "proj")
	newRepo(t, proj)
	gitT(t, proj, "remote", "add", "origin", remote)
	gitT(t, proj, "push", "-q", "-u", "origin", "main")
	gitT(t, proj, "remote", "set-head", "origin", "main")

	gitT(t, proj, "checkout", "-q", "-b", "feat/topic")
	commitFile(t, proj, "a.txt", 30, "feat(now): add scanner")
	commitFile(t, proj, "b.txt", 5, "fix(parser): handle empty")
	commitFile(t, proj, "c.txt", 2, "chore: tidy")
	gitT(t, proj, "push", "-q", "-u", "origin", "feat/topic")
	commitFile(t, proj, "d.txt", 10, "feat(api)!: drop v1")
	gitT(t, proj, "checkout", "-q", "main")

	wt := filepath.Join(proj, ".worktrees", "topic")
	gitT(t, proj, "worktree", "add", "-q", wt, "feat/topic")
	if err := os.WriteFile(filepath.Join(wt, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitT(t, wt, "stash", "-q")
	if err := os.WriteFile(filepath.Join(wt, "a.txt"), []byte("changed again\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	gone := filepath.Join(proj, ".worktrees", "agent")
	gitT(t, proj, "worktree", "add", "-q", "-b", "pi-subagents/job1", gone)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	return proj
}

func TestScanSnapshot(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)

	// A repo with only its default branch must be omitted.
	plain := filepath.Join(tmp, "plain")
	newRepo(t, plain)

	snap := Scan(context.Background(), []RepoInput{{Path: proj}, {Path: plain}}, scanOpts())
	if snap.Version != 1 || snap.GeneratedAt.IsZero() {
		t.Fatalf("bad header: %+v", snap)
	}
	if len(snap.Repos) != 1 {
		t.Fatalf("want only proj, got %d repos: %+v", len(snap.Repos), snap.Repos)
	}
	r := repoByName(t, snap, "proj")
	if !r.Scanned || r.Tier != TierHot || r.DefaultBranch != "main" || r.MetadataMtime.IsZero() {
		t.Fatalf("repo header: %+v", r)
	}
	if r.Remote == "" {
		t.Fatalf("remote not set")
	}

	main := branchByName(t, r, "main")
	if main.Ahead != 0 || main.Behind != 0 || main.Merged || main.Orphan || main.Stashes != 0 || main.Base != "main" {
		t.Fatalf("main: %+v", main)
	}
	if main.Worktree == nil || main.Worktree.Dirty {
		t.Fatalf("main worktree: %+v", main.Worktree)
	}
	if main.Upstream == nil || *main.Upstream != "origin/main" {
		t.Fatalf("main upstream: %v", main.Upstream)
	}

	topic := branchByName(t, r, "feat/topic")
	if topic.Ahead != 4 || topic.Behind != 0 || topic.Unpushed != 1 || topic.Merged || topic.Base != "main" {
		t.Fatalf("topic counts: %+v", topic)
	}
	if topic.Upstream == nil || *topic.Upstream != "origin/feat/topic" {
		t.Fatalf("topic upstream: %v", topic.Upstream)
	}
	if topic.LastSubject != "feat(api)!: drop v1" || len(topic.Head) < 7 || topic.LastCommitAt.IsZero() {
		t.Fatalf("topic last commit: %+v", topic)
	}
	if topic.Worktree == nil || !topic.Worktree.Dirty || filepath.Base(topic.Worktree.Path) != "topic" {
		t.Fatalf("topic worktree: %+v", topic.Worktree)
	}
	if topic.Stashes != 1 || topic.Orphan {
		t.Fatalf("topic stashes/orphan: %+v", topic)
	}
	var sig []string
	for _, c := range topic.Significant {
		sig = append(sig, c.Subject)
	}
	wantSig := []string{"feat(now): add scanner", "feat(api)!: drop v1", "fix(parser): handle empty"}
	if len(sig) != len(wantSig) {
		t.Fatalf("significant: %v", sig)
	}
	for i := range wantSig {
		if sig[i] != wantSig[i] {
			t.Fatalf("significant[%d]: got %q want %q (%v)", i, sig[i], wantSig[i], sig)
		}
	}
	if c := topic.Significant[0]; c.Type != "feat" || c.Scope != "now" || c.Lines != 30 || c.Breaking || len(c.SHA) < 7 {
		t.Fatalf("top commit: %+v", c)
	}
	if c := topic.Significant[1]; !c.Breaking || c.Scope != "api" {
		t.Fatalf("breaking commit: %+v", c)
	}
	if topic.Scopes["now"] != 1 || topic.Scopes["api"] != 1 || topic.Scopes["parser"] != 1 || len(topic.Scopes) != 3 {
		t.Fatalf("scopes: %v", topic.Scopes)
	}

	agent := branchByName(t, r, "pi-subagents/job1")
	if !agent.Orphan || agent.Worktree == nil || agent.Merged != true || agent.Upstream != nil {
		t.Fatalf("agent: %+v", agent)
	}
}

func TestScanJSONContract(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	snap := Scan(context.Background(), []RepoInput{{Path: proj}}, scanOpts())
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version     int    `json:"version"`
		GeneratedAt string `json:"generated_at"`
		Repos       []map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Version != 1 {
		t.Fatalf("version %d", doc.Version)
	}
	if _, err := time.Parse(time.RFC3339, doc.GeneratedAt); err != nil {
		t.Fatalf("generated_at: %v", err)
	}
	for _, key := range []string{"path", "name", "remote", "default_branch", "tier", "metadata_mtime", "scanned", "branches"} {
		if _, ok := doc.Repos[0][key]; !ok {
			t.Fatalf("repo key %q missing", key)
		}
	}
	var branches []map[string]json.RawMessage
	if err := json.Unmarshal(doc.Repos[0]["branches"], &branches); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"name", "head", "upstream", "ahead", "behind", "unpushed", "base", "merged",
		"last_commit_at", "last_subject", "worktree", "significant", "scopes", "stashes", "orphan"} {
		if _, ok := branches[0][key]; !ok {
			t.Fatalf("branch key %q missing", key)
		}
	}
	for _, b := range branches {
		if w := string(b["worktree"]); w != "null" {
			var wt map[string]any
			_ = json.Unmarshal(b["worktree"], &wt)
			if _, ok := wt["untracked"].(bool); !ok {
				t.Fatalf("worktree.untracked must be a boolean (contract v1): %s", w)
			}
		}
		if string(b["significant"]) == "null" || string(b["scopes"]) == "null" {
			t.Fatalf("significant/scopes must not be null: %s", b["name"])
		}
	}
}

func TestScanColdRepoIsStatOnly(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	opts := scanOpts()
	opts.Now = time.Now().Add(5000 * time.Hour)

	if snap := Scan(context.Background(), []RepoInput{{Path: proj}}, opts); len(snap.Repos) != 0 {
		t.Fatalf("cold repo listed without AllTiers: %+v", snap.Repos)
	}
	opts.AllTiers = true
	snap := Scan(context.Background(), []RepoInput{{Path: proj, Remote: "git@example.com:o/proj.git"}}, opts)
	if len(snap.Repos) != 1 {
		t.Fatalf("want cold stub, got %d repos", len(snap.Repos))
	}
	r := snap.Repos[0]
	if r.Tier != TierCold || r.Scanned || r.Branches == nil || len(r.Branches) != 0 || r.Remote != "git@example.com:o/proj.git" {
		t.Fatalf("cold stub: %+v", r)
	}
	raw, _ := json.Marshal(r)
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	if string(m["branches"]) != "[]" {
		t.Fatalf("branches JSON: %s", m["branches"])
	}
}

func TestScanBareRepoWithWorktrees(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	newRepo(t, src)
	gitT(t, src, "checkout", "-q", "-b", "topic")
	commitFile(t, src, "x.txt", 3, "fix: bare topic")
	gitT(t, src, "checkout", "-q", "main")
	bare := filepath.Join(tmp, "bare.git")
	gitT(t, tmp, "clone", "-q", "--bare", src, bare)
	wt := filepath.Join(bare, ".worktrees", "topic")
	gitT(t, bare, "worktree", "add", "-q", wt, "topic")

	// Both the bare repo and one of its worktrees resolve to one repo.
	snap := Scan(context.Background(), []RepoInput{{Path: wt}, {Path: bare}}, scanOpts())
	if len(snap.Repos) != 1 {
		t.Fatalf("want 1 repo, got %d", len(snap.Repos))
	}
	r := snap.Repos[0]
	if r.Name != "bare" || r.DefaultBranch != "main" {
		t.Fatalf("repo: %+v", r)
	}
	topic := branchByName(t, r, "topic")
	if topic.Ahead != 1 || topic.Worktree == nil || topic.Worktree.Dirty {
		t.Fatalf("topic: %+v", topic)
	}
	if len(topic.Significant) != 1 || topic.Significant[0].Type != "fix" {
		t.Fatalf("significant: %+v", topic.Significant)
	}
}

func TestScanSkipsNonRepos(t *testing.T) {
	var warnings []string
	opts := scanOpts()
	opts.Warnf = func(format string, args ...any) { warnings = append(warnings, format) }
	snap := Scan(context.Background(), []RepoInput{{Path: t.TempDir()}}, opts)
	if len(snap.Repos) != 0 || len(warnings) != 1 {
		t.Fatalf("repos=%d warnings=%v", len(snap.Repos), warnings)
	}
}

func TestScanOmitsDefaultOnlyButKeepsCleanReposWithExtraBranch(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "withbranch")
	newRepo(t, repo)
	gitT(t, repo, "branch", "side")
	snap := Scan(context.Background(), []RepoInput{{Path: repo}}, scanOpts())
	if len(snap.Repos) != 1 {
		t.Fatalf("want repo kept, got %d", len(snap.Repos))
	}
	side := branchByName(t, snap.Repos[0], "side")
	if !side.Merged || side.Ahead != 0 {
		t.Fatalf("side: %+v", side)
	}
}

func TestScanDirtyDefaultBranchKeepsRepo(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "dirty")
	newRepo(t, repo)
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap := Scan(context.Background(), []RepoInput{{Path: repo}}, scanOpts())
	if len(snap.Repos) != 1 {
		t.Fatalf("dirty repo must be kept, got %d", len(snap.Repos))
	}
}
