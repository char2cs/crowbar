package source_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func TestUnderTestsRoot(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "api/tests/a.go", want: true},
		{path: "./extensions/git/tests/a.go", want: true},
		{path: "api/internal/x/tests/a.go"},
		{path: "x/api/tests/a.go"},
		{path: "api/testsx/a.go"},
	}
	for _, test := range tests {
		if got := source.UnderTestsRoot(test.path); got != test.want {
			t.Errorf("UnderTestsRoot(%s) = %v want %v", test.path, got, test.want)
		}
	}
}

func TestIsTestAbsolutePath(t *testing.T) {
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	if !parsedIsTest(t, filepath.Join(repo, "api", "tests", "a.go")) {
		t.Error("api/tests under an absolute repo root is a test")
	}
	if parsedIsTest(t, filepath.Join(repo, "tests", "api", "internal", "a.go")) {
		t.Error("a tests dir above the module is not a test")
	}
	if parsedIsTest(t, filepath.Join(repo, "tests", "a.go")) {
		t.Error("an unlisted tests dir is not a test")
	}
}
