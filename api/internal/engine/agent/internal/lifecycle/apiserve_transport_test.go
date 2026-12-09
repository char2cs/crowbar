package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestApiserveTransportForSurfaceWithoutTransport(t *testing.T) {
	h := newSpawnHarness(t)
	prepared, err := h.prepare.Run(context.Background(), "t1", "codex", "r1", lifecycle.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Empty(t, assembled.AttachArgv)
	require.Empty(t, assembled.Template.Session)
}
