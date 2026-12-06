package walk_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/walk"
)

func assertFiles(
	t *testing.T,
	root string,
	suffixes []string,
	want []string,
) {
	t.Helper()
	paths, err := walk.Files(root, suffixes...)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, path := range paths {
		got = append(got, relative(t, root, path))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func relative(
	t *testing.T,
	root string,
	path string,
) string {
	t.Helper()
	found, err := filepath.Rel(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(found)
}

func TestFiles(t *testing.T) {
	root := filepath.Join("testdata", "tree")
	tests := []struct {
		name     string
		root     string
		suffixes []string
		want     []string
	}{
		{name: "go files skip vendored and hidden directories", root: root, suffixes: []string{".go"}, want: []string{"a.go", "sub/b.go"}},
		{name: "several suffixes", root: root, suffixes: []string{".go", ".ts"}, want: []string{"a.go", "sub/b.go", "sub/c.ts"}},
		{name: "no match", root: root, suffixes: []string{".rs"}, want: nil},
		{name: "root named testdata is walked", root: filepath.Join(root, "testdata"), suffixes: []string{".go"}, want: []string{"t.go"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertFiles(t, test.root, test.suffixes, test.want)
		})
	}
}

func TestFilesMissingRoot(t *testing.T) {
	_, err := walk.Files(filepath.Join(t.TempDir(), "absent"), ".go")
	if err == nil {
		t.Error("expected error")
	}
}
