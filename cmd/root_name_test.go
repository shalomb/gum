package cmd

import (
	"regexp"
	"testing"
)

// BR-002: the tool answers to kenno, never to gum (which agents confuse
// with charmbracelet/gum).
func TestRootCommandIsNamedKenno(t *testing.T) {
	if rootCmd.Use != "kenno" {
		t.Errorf("rootCmd.Use = %q, want kenno", rootCmd.Use)
	}
	gum := regexp.MustCompile(`\bgum\b`)
	for _, c := range append(rootCmd.Commands(), rootCmd) {
		for field, text := range map[string]string{"Short": c.Short, "Long": c.Long, "Example": c.Example} {
			if gum.MatchString(text) {
				t.Errorf("%s.%s still says gum: %q", c.Name(), field, text)
			}
		}
	}
}
