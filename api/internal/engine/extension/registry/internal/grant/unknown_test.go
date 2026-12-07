package grant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestUnknown(t *testing.T) {
	var err error = grant.Unknown{ID: "git:mcp"}

	require.EqualError(t, err, "unknown grant: git:mcp")
	require.ErrorIs(t, err, grant.ErrUnknown)
	require.Equal(t, problem.NotFound, problem.CodeOf(err))
}
