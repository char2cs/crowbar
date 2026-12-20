package source_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func TestLoadSetsImportPaths(t *testing.T) {
	root := writeTree(t, map[string]string{
		"go.mod":        "module example.com/m\n",
		"a.go":          "package m\n",
		"sub/deep/b.go": "package deep\n",
	})
	packages, err := source.Load([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, pkg := range packages {
		relative, err := filepath.Rel(root, pkg.Dir)
		if err != nil {
			t.Fatal(err)
		}
		got[relative] = pkg.ImportPath
	}
	want := map[string]string{".": "example.com/m", "sub/deep": "example.com/m/sub/deep"}
	for dir, importPath := range want {
		if got[dir] != importPath {
			t.Errorf("%s: import path %q want %q", dir, got[dir], importPath)
		}
	}
	if packages[0].Module["example.com/m/sub/deep"] == nil {
		t.Errorf("module index is empty: %v", packages[0].Module)
	}
}
