package extkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestSessionRestartKeepsHome(t *testing.T) {
	ctx, session := openSession(t)
	home := session.Home()
	first := session.Engine()
	require.NoError(t, session.Restart(ctx))
	require.NotSame(t, first, session.Engine())
	require.Equal(t, home, session.Home())
	require.Equal(t, "sample-1.0.0.crowbar-ext", session.Package())
	_, err := session.Status(ctx, "sample")
	require.NoError(t, err)
}

func TestOpenRefusesMissingBinary(t *testing.T) {
	_, err := extkit.Open(context.Background(), extkit.HarnessConfig{Binary: "/nonexistent/crowbar"}, shortDir(t))
	require.Error(t, err)
}
