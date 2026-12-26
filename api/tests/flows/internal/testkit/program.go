package testkit

import (
	"os/exec"
	"testing"
)

func Program(
	tb testing.TB,
	name string,
) string {
	tb.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		tb.Fatalf("program %s: %v", name, err)
	}
	return path
}
