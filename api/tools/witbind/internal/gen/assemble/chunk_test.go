package assemble_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
)

func TestSplit(t *testing.T) {
	const source = "type A struct {\n\tx int\n\n\ty int\n}\n\nfunc (A) f() {}\n\ntype B struct{}\n"
	cases := []struct {
		name  string
		limit int
		want  int
	}{
		{name: "fits in one", limit: 100, want: 1},
		{name: "one block each", limit: 2, want: 3},
		{name: "never splits inside a block", limit: 1, want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chunks := assemble.Chunks(source, tc.limit)
			if len(chunks) != tc.want {
				t.Fatalf("chunks = %d, want %d", len(chunks), tc.want)
			}
			if got := strings.Join(chunks, "\n"); strings.Count(got, "type") != 2 {
				t.Fatalf("lost a declaration: %q", got)
			}
		})
	}
}

func TestSplitEmpty(t *testing.T) {
	if chunks := assemble.Chunks("", 10); len(chunks) != 0 {
		t.Fatalf("chunks = %v", chunks)
	}
}
