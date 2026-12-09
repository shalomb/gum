package now

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RepoLocation identifies a repository independent of which of its worktrees
// was given.
type RepoLocation struct {
	Root      string // directory to run git in (main checkout, or the bare repo)
	CommonDir string // the shared git directory holding refs, logs and packed-refs
}

// LocateRepo resolves path to its repository. path may be a main checkout, a
// linked worktree, a bare repository or a submodule checkout.
func LocateRepo(path string) (RepoLocation, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return RepoLocation{}, err
	}
	dotGit := filepath.Join(abs, ".git")
	info, err := os.Stat(dotGit)
	switch {
	case err == nil && info.IsDir():
		return RepoLocation{Root: abs, CommonDir: dotGit}, nil
	case err == nil:
		return locateFromGitFile(abs, dotGit)
	}
	if isBareRepo(abs) {
		return RepoLocation{Root: abs, CommonDir: abs}, nil
	}
	return RepoLocation{}, fmt.Errorf("%s is not a git repository", path)
}

func isBareRepo(dir string) bool {
	for _, name := range []string{"HEAD", "objects", "refs"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return false
		}
	}
	return true
}

// locateFromGitFile handles a ".git" file ("gitdir: ...") of a linked worktree
// or submodule.
func locateFromGitFile(root, dotGitFile string) (RepoLocation, error) {
	data, err := os.ReadFile(dotGitFile)
	if err != nil {
		return RepoLocation{}, err
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
	if !ok {
		return RepoLocation{}, fmt.Errorf("%s: no gitdir line", dotGitFile)
	}
	gitdir = strings.TrimSpace(gitdir)
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(root, gitdir)
	}
	commonRel, err := os.ReadFile(filepath.Join(gitdir, "commondir"))
	if err != nil {
		// Submodule: the gitdir is the repository.
		return RepoLocation{Root: root, CommonDir: filepath.Clean(gitdir)}, nil
	}
	common := strings.TrimSpace(string(commonRel))
	if !filepath.IsAbs(common) {
		common = filepath.Join(gitdir, common)
	}
	common = filepath.Clean(common)
	if filepath.Base(common) == ".git" {
		return RepoLocation{Root: filepath.Dir(common), CommonDir: common}, nil
	}
	return RepoLocation{Root: common, CommonDir: common}, nil
}

// MetadataMtime returns the newest mtime of the git metadata that changes when
// someone works in the repository: the HEAD reflog, index, packed-refs, the
// stash reflog and every loose ref under refs/ (branches, remote-tracking
// refs, stash) of the common dir, plus the HEAD reflog and index of each
// linked worktree. It is zero when none of them exist.
func MetadataMtime(commonDir string) time.Time {
	paths := []string{
		filepath.Join(commonDir, "logs", "HEAD"),
		filepath.Join(commonDir, "index"),
		filepath.Join(commonDir, "packed-refs"),
		filepath.Join(commonDir, "logs", "refs", "stash"),
	}
	// Every loose ref and ref dir: nested branches, remote-tracking refs
	// (fetch, push) and refs/stash all change what a scan reports.
	_ = filepath.WalkDir(filepath.Join(commonDir, "refs"), func(p string, _ fs.DirEntry, err error) error {
		if err == nil {
			paths = append(paths, p)
		}
		return nil
	})
	if linked, err := os.ReadDir(filepath.Join(commonDir, "worktrees")); err == nil {
		for _, e := range linked {
			dir := filepath.Join(commonDir, "worktrees", e.Name())
			paths = append(paths, filepath.Join(dir, "logs", "HEAD"), filepath.Join(dir, "index"))
		}
	}
	var newest time.Time
	for _, p := range paths {
		if info, err := os.Stat(p); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	return newest
}
