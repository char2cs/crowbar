package goimport_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/goimport"
)

func assertScanFails(
	t *testing.T,
	root string,
) {
	t.Helper()
	if _, err := goimport.Scan(root); err == nil {
		t.Error("expected error")
	}
}

func TestScan(t *testing.T) {
	root := filepath.Join("testdata", "tree")
	imports, err := goimport.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []goimport.Import{
		{File: filepath.Join(root, "a.go"), Line: 4, Dir: ".", Path: "fmt"},
		{File: filepath.Join(root, "a.go"), Line: 6, Dir: ".", Path: "example.com/mod/internal/x"},
		{File: filepath.Join(root, "sub", "b_test.go"), Line: 3, Dir: "sub", Path: "example.com/mod/internal/y", Test: true},
	}
	if !slices.Equal(imports, want) {
		t.Errorf("got %v want %v", imports, want)
	}
}

func TestScanErrors(t *testing.T) {
	tests := []struct {
		name string
		root string
	}{
		{name: "unparsable file", root: filepath.Join("testdata", "broken")},
		{name: "missing root", root: filepath.Join("testdata", "absent")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertScanFails(t, test.root)
		})
	}
}
