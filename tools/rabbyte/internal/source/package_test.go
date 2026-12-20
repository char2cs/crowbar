package source_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func parseAll(
	t *testing.T,
	sources map[string]string,
) (files []*source.File) {
	t.Helper()
	for path, src := range sources {
		file, err := source.Parse(path, []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

func assertPackage(
	t *testing.T,
	sources map[string]string,
	wantName string,
	wantStems []string,
) {
	t.Helper()
	pkg := source.NewPackage("dir", parseAll(t, sources))
	if pkg.Name != wantName {
		t.Errorf("name = %q want %q", pkg.Name, wantName)
	}
	stems := pkg.Stems()
	if len(stems) != len(wantStems) {
		t.Errorf("stems = %v want %v", stems, wantStems)
	}
	for _, stem := range wantStems {
		if !stems[stem] {
			t.Errorf("missing stem %q in %v", stem, stems)
		}
	}
}

func TestNewPackage(t *testing.T) {
	tests := []struct {
		name      string
		sources   map[string]string
		wantName  string
		wantStems []string
	}{
		{
			name:      "name comes from the non test file",
			sources:   map[string]string{"a.go": "package alpha\n", "a_test.go": "package alpha_test\n"},
			wantName:  "alpha",
			wantStems: []string{"a", "a_test"},
		},
		{
			name:      "only tests strip the suffix",
			sources:   map[string]string{"a_test.go": "package alpha_test\n"},
			wantName:  "alpha",
			wantStems: []string{"a_test"},
		},
		{
			name:     "empty",
			sources:  map[string]string{},
			wantName: "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertPackage(t, test.sources, test.wantName, test.wantStems)
		})
	}
}

func TestIndex(t *testing.T) {
	first := source.NewPackage("a", parseAll(t, map[string]string{"a.go": "package a\n"}))
	second := source.NewPackage("b", parseAll(t, map[string]string{"b.go": "package b\n"}))
	first.ImportPath = "example.com/m/a"
	second.ImportPath = "example.com/m/b"
	source.Index([]*source.Package{first, second})
	if first.Module["example.com/m/b"] != second || second.Module["example.com/m/a"] != first {
		t.Errorf("packages are not linked: %v", first.Module)
	}
}
