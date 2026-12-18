package surface_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/surfacefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/surface"
)

func TestSurfaceForSpawn(t *testing.T) {
	d := surfacefix.ShippedDescriptor(t, "codex")
	require.Empty(t, surface.ForSpawn(d, ""))
	require.Empty(t, surface.ForSpawn(d, "no-such-surface"))
}

func TestAPIDrivesSurface(t *testing.T) {
	d := surfacefix.ShippedDescriptor(t, "codex")
	require.True(t, surface.APIDrivesSurface(d, ""))
}

func TestAPIIsOnlyChannel(t *testing.T) {
	claude := surfacefix.ShippedDescriptor(t, "claude")
	require.False(t, surface.APIIsOnlyChannel(claude, ""))
}
