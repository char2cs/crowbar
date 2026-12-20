package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/decl"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design/internal/contract"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func countsOf(
	t *testing.T,
	files map[string]string,
) (counts map[string]int) {
	t.Helper()
	pkg := source.NewPackage("dir", ruletest.ParseFiles(t, files))
	source.Index([]*source.Package{pkg})
	counts = map[string]int{}
	for _, file := range pkg.Files {
		for _, spec := range decl.TypeSpecs(file.AST) {
			counts[spec.Name.Name] = contract.Count(pkg, file, spec)
		}
	}
	return counts
}

func TestCount(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  map[string]int
	}{
		{
			name:  "counts the methods",
			files: map[string]string{"a.go": "package p\n\ntype A interface {\n\tOne()\n\tTwo()\n}\n"},
			want:  map[string]int{"A": 2},
		},
		{
			name:  "counts embedded interfaces of the package",
			files: map[string]string{"a.go": "package p\n\ntype A interface {\n\tB\n\tOne()\n}\n\ntype B interface {\n\tTwo()\n\tThree()\n}\n"},
			want:  map[string]int{"A": 3, "B": 2},
		},
		{
			name:  "ignores types that are not interfaces",
			files: map[string]string{"a.go": "package p\n\ntype A struct{}\n"},
			want:  map[string]int{"A": 0},
		},
		{
			name:  "stops at an embedding cycle",
			files: map[string]string{"a.go": "package p\n\ntype A interface {\n\tB\n\tOne()\n}\n\ntype B interface {\n\tA\n\tTwo()\n}\n"},
			want:  map[string]int{"A": 2, "B": 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCounts(t, countsOf(t, tt.files), tt.want)
		})
	}
}

func assertCounts(
	t *testing.T,
	got map[string]int,
	want map[string]int,
) {
	t.Helper()
	for name, count := range want {
		if got[name] != count {
			t.Errorf("%s: got %d want %d", name, got[name], count)
		}
	}
}
