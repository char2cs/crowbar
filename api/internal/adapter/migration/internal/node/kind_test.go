package node

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestLegacyNodeKindOf_Known(t *testing.T) {
	tests := []struct {
		raw  string
		want Kind
	}{
		{raw: "folder", want: KindFolder},
		{raw: "repo", want: KindRepo},
		{raw: "workspace", want: KindWorkspace},
		{raw: "chat", want: KindChat},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := KindOf(tc.raw)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLegacyNodeKindOf_Unknown(t *testing.T) {
	for _, raw := range []string{"whiteboard", ""} {
		t.Run(raw, func(t *testing.T) {
			got, err := KindOf(raw)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, got)
		})
	}
}
