package testkit

import (
	"os"
	"testing"
)

func ShortDir(
	tb testing.TB,
) string {
	tb.Helper()
	dir, err := os.MkdirTemp("/tmp", "f")
	if err != nil {
		tb.Fatalf("short dir: %v", err)
	}
	tb.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			tb.Errorf("short dir: remove %s: %v", dir, err)
		}
	})
	return dir
}
