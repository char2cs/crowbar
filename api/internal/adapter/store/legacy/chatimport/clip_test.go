package chatimport

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	tests := map[string]struct {
		in   string
		n    int
		want string
	}{
		"short":      {in: "abc", n: 3, want: "abc"},
		"long":       {in: "abcdef", n: 3, want: "abc…(6 bytes)"},
		"rune split": {in: "aé", n: 2, want: "a…(3 bytes)"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, Clip(tt.in, tt.n))
		})
	}
}
