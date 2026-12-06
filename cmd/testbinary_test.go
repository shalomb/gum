package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

var (
	gumBinOnce sync.Once
	gumBinPath string
	gumBinErr  error
)

// buildGum compiles the gum binary once per test run into a temp dir so
// black-box CLI tests never depend on a stale binary in the repo root.
func buildGum(t *testing.T) string {
	t.Helper()
	gumBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "gum-test-bin-")
		if err != nil {
			gumBinErr = err
			return
		}
		gumBinPath = filepath.Join(dir, "gum")
		out, err := exec.Command("go", "build", "-o", gumBinPath, "..").CombinedOutput()
		if err != nil {
			gumBinErr = err
			t.Logf("go build output:\n%s", out)
		}
	})
	if gumBinErr != nil {
		t.Fatalf("failed to build gum binary: %v", gumBinErr)
	}
	return gumBinPath
}
