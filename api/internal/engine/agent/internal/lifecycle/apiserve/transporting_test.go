package apiserve_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	"github.com/stretchr/testify/require"
)

func TestApiserveTransportForSurfaceWithoutTransport(t *testing.T) {
	h := apiserve.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", spawnstep.SpawnInput{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Empty(t, assembled.AttachArgv)
	require.Empty(t, assembled.Template.Session)
}
