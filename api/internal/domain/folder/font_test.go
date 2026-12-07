package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestParseFont(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want folder.Font
	}{
		{"heading", "heading", folder.FontHeading},
		{"mono", "mono", folder.FontMono},
		{"text", "text", folder.FontText},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.ParseFont(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseFont_Invalid(t *testing.T) {
	for _, raw := range []string{"", "Mono", "serif"} {
		t.Run(raw, func(t *testing.T) {
			_, err := folder.ParseFont(raw)
			requireCode(t, problem.InvalidArgument, err)
		})
	}
}
