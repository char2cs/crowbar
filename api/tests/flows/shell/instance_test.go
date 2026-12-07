package shell_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRestartRelaunchesTheShellAndKeepsDriving(t *testing.T) {
	ctx := context.Background()
	driven, home, stop := launchStub(ctx, t, stubConfig())
	require.NoError(t, driven.Keys.Key(ctx, "mod+n"))
	require.NoError(t, driven.Restarter.Restart(ctx))
	require.NoError(t, driven.Keys.Type(ctx, "after"))
	require.NoError(t, stop(ctx))
	require.Len(t, linesOf(t, home, startsFile), 2)
	ops := linesOf(t, home, opsFile)
	require.Contains(t, ops[len(ops)-2], `"text":"after"`)
}
