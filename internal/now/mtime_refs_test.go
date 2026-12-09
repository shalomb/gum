package now

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// ageGitDir backdates every file and dir under common, so any change made
// afterwards must move MetadataMtime forward.
func ageGitDir(t *testing.T, common string) time.Time {
	t.Helper()
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	err := filepath.WalkDir(common, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(p, old, old)
	})
	if err != nil {
		t.Fatal(err)
	}
	return MetadataMtime(common)
}

// The scan cache reuses a repo while MetadataMtime is unchanged, so every
// change that alters what `now scan` reports must move it.
func TestMetadataMtimeSeesChangesTheScanReports(t *testing.T) {
	cases := map[string]func(t *testing.T, repo string){
		"nested branch moves": func(t *testing.T, repo string) {
			gitT(t, repo, "update-ref", "refs/heads/feat/nested", "HEAD")
		},
		"remote-tracking ref moves (fetch or push)": func(t *testing.T, repo string) {
			gitT(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
		},
		"stash pushed": func(t *testing.T, repo string) {
			commitFile(t, repo, "x.txt", 1, "feat: x")
			if err := os.WriteFile(filepath.Join(repo, "x.txt"), []byte("changed\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			gitT(t, repo, "stash", "push", "-q")
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), "r")
			newRepo(t, repo)
			common := filepath.Join(repo, ".git")
			before := ageGitDir(t, common)
			change(t, repo)
			if after := MetadataMtime(common); !after.After(before) {
				t.Errorf("MetadataMtime did not move (before %v, after %v)", before, after)
			}
		})
	}
}

func TestMetadataMtimeSeesAnExistingNestedBranchMove(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "r")
	newRepo(t, repo)
	gitT(t, repo, "update-ref", "refs/heads/feat/nested", "HEAD")
	commitFile(t, repo, "y.txt", 1, "feat: y")
	common := filepath.Join(repo, ".git")
	before := ageGitDir(t, common)
	gitT(t, repo, "update-ref", "refs/heads/feat/nested", "HEAD")
	if after := MetadataMtime(common); !after.After(before) {
		t.Errorf("MetadataMtime did not move (before %v, after %v)", before, after)
	}
}

func TestMetadataMtimeSeesAStashDrop(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "r")
	newRepo(t, repo)
	commitFile(t, repo, "x.txt", 1, "feat: x")
	if err := os.WriteFile(filepath.Join(repo, "x.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "stash", "push", "-q")
	common := filepath.Join(repo, ".git")
	before := ageGitDir(t, common)
	gitT(t, repo, "stash", "drop", "-q")
	if after := MetadataMtime(common); !after.After(before) {
		t.Errorf("MetadataMtime did not move after stash drop (before %v, after %v)", before, after)
	}
}
