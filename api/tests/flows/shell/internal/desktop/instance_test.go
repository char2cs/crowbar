package desktop_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestRestartRelaunchesTheShellAndKeepsDriving(t *testing.T) {
	ctx := context.Background()
	driven, home, stop := double.LaunchStub(ctx, t, double.StubConfig())
	require.NoError(t, driven.Keys.Key(ctx, "mod+n"))
	require.NoError(t, driven.Restarter.Restart(ctx))
	require.NoError(t, driven.Keys.Type(ctx, "after"))
	require.NoError(t, stop(ctx))
	require.Len(t, double.LinesOf(t, home, double.StartsFile), 2)
	ops := double.LinesOf(t, home, double.OpsFile)
	require.Contains(t, ops[len(ops)-2], `"text":"after"`)
}
