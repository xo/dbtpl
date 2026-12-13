package main

import (
	"os/exec"
	"testing"
)

// TestReadmeIsGenerated checks that the list of databases in README.md is
// what gen.go writes, so that a change of a driver or a profile does not
// leave it behind.
func TestReadmeIsGenerated(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs go run")
	}
	out, err := exec.CommandContext(t.Context(), "go", "run", "gen.go", "-check").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
