package shape_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestAt(t *testing.T) {
	tree := map[string]any{"a": []any{map[string]any{"b": "deep"}}}
	tests := []struct {
		name string
		path []any
		want any
	}{
		{name: "nested", path: []any{"a", 0, "b"}, want: "deep"},
		{name: "missing key", path: []any{"x"}, want: nil},
		{name: "index past the end", path: []any{"a", 3}, want: nil},
		{name: "unsupported step", path: []any{1.5}, want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, shape.At(tree, tc.path...))
		})
	}
}
