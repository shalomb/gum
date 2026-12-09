package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

var (
	kennoBinOnce sync.Once
	kennoBinPath string
	kennoBinErr  error
)

// buildKenno compiles the kenno binary once per test run into a temp dir so
// black-box CLI tests never depend on a stale binary in the repo root.
func buildKenno(t *testing.T) string {
	t.Helper()
	kennoBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "kenno-test-bin-")
		if err != nil {
			kennoBinErr = err
			return
		}
		kennoBinPath = filepath.Join(dir, "kenno")
		out, err := exec.Command("go", "build", "-o", kennoBinPath, "..").CombinedOutput()
		if err != nil {
			kennoBinErr = err
			t.Logf("go build output:\n%s", out)
		}
	})
	if kennoBinErr != nil {
		t.Fatalf("failed to build kenno binary: %v", kennoBinErr)
	}
	return kennoBinPath
}
