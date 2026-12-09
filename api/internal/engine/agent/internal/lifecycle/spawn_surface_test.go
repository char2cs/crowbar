package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func shippedDescriptor(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

func TestSurfaceForSpawn(t *testing.T) {
	d := shippedDescriptor(t, "codex")
	require.Empty(t, lifecycle.SurfaceForSpawn(d, ""))
	require.Empty(t, lifecycle.SurfaceForSpawn(d, "no-such-surface"))
}

func TestAPIDrivesSurface(t *testing.T) {
	d := shippedDescriptor(t, "codex")
	require.True(t, lifecycle.APIDrivesSurface(d, ""))
}

func TestAPIIsOnlyChannel(t *testing.T) {
	claude := shippedDescriptor(t, "claude")
	require.False(t, lifecycle.APIIsOnlyChannel(claude, ""))
}
