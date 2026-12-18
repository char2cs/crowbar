package entry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

func TestUnknown(t *testing.T) {
	var err error = entry.Unknown{ID: "git:mcp"}

	require.EqualError(t, err, "unknown grant: git:mcp")
	require.ErrorIs(t, err, entry.ErrUnknown)
	require.Equal(t, problem.NotFound, problem.CodeOf(err))
}
