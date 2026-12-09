package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/shalomb/kenno/internal/now"
	"github.com/shalomb/kenno/internal/paths"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(now.CleanEnv(os.Environ()), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestNowScanJSONForExplicitRepo(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "demo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "f"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "f")
	runGit(t, repo, "-c", "commit.gpgsign=false", "commit", "-q", "-m", "feat: first")
	runGit(t, repo, "branch", "side")

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"now", "scan", "--json", "--repo", repo})
	defer rootCmd.SetArgs(nil)
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}

	var snap now.Snapshot
	if err := json.Unmarshal(out.Bytes(), &snap); err != nil {
		t.Fatalf("stdout is not snapshot JSON: %v\n%s", err, out.String())
	}
	if snap.Version != 1 || len(snap.Repos) != 1 || snap.Repos[0].Name != "demo" || snap.Repos[0].Tier != now.TierHot {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
}

func TestNowScanRejectsUnorderedThresholds(t *testing.T) {
	rootCmd.SetArgs([]string{"now", "scan", "--json", "--hot", "100h", "--warm", "10h", "--repo", t.TempDir()})
	defer rootCmd.SetArgs(nil)
	rootCmd.SetOut(&bytes.Buffer{})
	rootCmd.SetErr(&bytes.Buffer{})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("want error when hot > warm")
	}
}

// The scan cache lives with the rest of kenno's cache (BR-002), not in the
// OS default cache dir, so legacy adoption and XDG overrides apply to it too.
func TestNowScanCacheLivesInKennoCacheDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if got, want := defaultNowCachePath(), filepath.Join(paths.CacheDir(), "now-scan.json"); got != want {
		t.Errorf("defaultNowCachePath() = %q, want %q", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	if got, want := defaultNowCachePath(), filepath.Join(os.Getenv("HOME"), ".cache", "kenno", "now-scan.json"); got != want {
		t.Errorf("without XDG: defaultNowCachePath() = %q, want %q", got, want)
	}
}
