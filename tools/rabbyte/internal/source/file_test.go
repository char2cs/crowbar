package source_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func assertLines(
	t *testing.T,
	src string,
	want int,
) {
	t.Helper()
	file, err := source.Parse("x.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if file.Lines != want {
		t.Errorf("lines = %d want %d", file.Lines, want)
	}
}

func TestParseCountsNonBlankLines(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{name: "blank lines skipped", src: "package p\n\n\nvar a = 1\n  \n", want: 2},
		{name: "single line", src: "package p", want: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertLines(t, test.src, test.want)
		})
	}
}

func assertParseFails(
	t *testing.T,
	src string,
) {
	t.Helper()
	_, err := source.Parse("x.go", []byte(src))
	if err == nil {
		t.Error("expected error")
	}
}

func TestParseRejectsSyntaxErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{name: "missing package name", src: "package"},
		{name: "unclosed brace", src: "package p\nfunc f() {"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertParseFails(t, test.src)
		})
	}
}

func TestFilePositions(t *testing.T) {
	file, err := source.Parse("dir/thing_test.go", []byte("package p\n\nvar a = 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	found := file.Finding(file.AST.Decls[0].Pos(), 8, "msg")
	want := finding.Finding{Path: "dir/thing_test.go", Line: 3, Rule: 8, Message: "msg"}
	if found != want {
		t.Errorf("got %+v want %+v", found, want)
	}
	if !file.IsTest() {
		t.Error("expected test file")
	}
	if file.Stem() != "thing_test" {
		t.Errorf("stem = %q", file.Stem())
	}
}

func TestIsTestTree(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "api/tests/flows/harness.go", want: true},
		{path: "extensions/git/tests/fake.go", want: true},
		{path: "api/internal/x/tests/thing.go"},
		{path: "tests/thing.go"},
		{path: "api/internal/core/thing.go"},
		{path: "api/internal/contests/thing.go"},
		{path: "api/internal/core/thing_test.go", want: true},
	}
	for _, test := range tests {
		if got := parsedIsTest(t, test.path); got != test.want {
			t.Errorf("IsTest(%s) = %v want %v", test.path, got, test.want)
		}
	}
}

func parsedIsTest(
	t *testing.T,
	path string,
) bool {
	t.Helper()
	file, err := source.Parse(path, []byte("package p\n"))
	if err != nil {
		t.Fatal(err)
	}
	return file.IsTest()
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
