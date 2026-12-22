package usage_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature/internal/usage"
)

func TestDictatedRejectsAModuleWithoutAName(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "go.mod"), "go 1.26\n")
	path := filepath.Join(root, "a.go")
	write(t, path, "package a\n")
	_, err := usage.Dictated([]string{path})
	if err == nil {
		t.Error("expected an error")
	}
}
