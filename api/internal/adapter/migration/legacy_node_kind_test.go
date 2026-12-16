package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestLegacyNodeKindOf_Known(t *testing.T) {
	tests := []struct {
		raw  string
		want legacyNodeKind
	}{
		{raw: "folder", want: legacyNodeKindFolder},
		{raw: "repo", want: legacyNodeKindRepo},
		{raw: "workspace", want: legacyNodeKindWorkspace},
		{raw: "chat", want: legacyNodeKindChat},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := legacyNodeKindOf(tc.raw)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLegacyNodeKindOf_Unknown(t *testing.T) {
	for _, raw := range []string{"whiteboard", ""} {
		t.Run(raw, func(t *testing.T) {
			got, err := legacyNodeKindOf(raw)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, got)
		})
	}
}
