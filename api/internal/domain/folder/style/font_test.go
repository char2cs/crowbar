package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestParseFont(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want style.Font
	}{
		{"heading", "heading", style.FontHeading},
		{"mono", "mono", style.FontMono},
		{"text", "text", style.FontText},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := style.ParseFont(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseFont_Invalid(t *testing.T) {
	for _, raw := range []string{"", "Mono", "serif"} {
		t.Run(raw, func(t *testing.T) {
			_, err := style.ParseFont(raw)
			require.Error(t, err)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}
