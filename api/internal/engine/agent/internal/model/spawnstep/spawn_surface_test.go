package spawnstep_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"
)

func TestSurfaceForSpawn(t *testing.T) {
	d := shippedDescriptor(t, "codex")
	require.Empty(t, spawnstep.ForSpawn(d, ""))
	require.Empty(t, spawnstep.ForSpawn(d, "no-such-surface"))
}

func TestAPIDrivesSurface(t *testing.T) {
	d := shippedDescriptor(t, "codex")
	require.True(t, spawnstep.APIDrivesSurface(d, ""))
}

func TestAPIIsOnlyChannel(t *testing.T) {
	claude := shippedDescriptor(t, "claude")
	require.False(t, spawnstep.APIIsOnlyChannel(claude, ""))
}

func shippedDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}
