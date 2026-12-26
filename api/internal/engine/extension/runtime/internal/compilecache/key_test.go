package compilecache

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "lower hex digest", key: strings.Repeat("ab", 32), want: true},
		{name: "empty", key: ""},
		{name: "too short", key: "abcd"},
		{name: "non hex", key: strings.Repeat("zz", 32)},
		{name: "path traversal", key: "../" + strings.Repeat("a", 61)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, validKey(tt.key))
		})
	}
}
