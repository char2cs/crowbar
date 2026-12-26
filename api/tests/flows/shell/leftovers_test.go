package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func requireOutlived(
	t *testing.T,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, reap.ErrLeftoverProcesses)
	var left *reap.LeftoverError
	require.ErrorAs(t, err, &left)
	require.Len(t, left.Members, 1)
	require.Equal(t, filepath.Base(os.Args[0]), filepath.Base(left.Members[0].Command))
}

func requireNothingLeft(
	t *testing.T,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
}

func TestLauncherKillsAndReportsWhatOutlivesTheApp(t *testing.T) {
	tests := []struct {
		name  string
		leave string
		check func(t *testing.T, err error)
	}{
		{name: "nothing left", check: requireNothingLeft},
		{name: "a process survives the app", leave: "1", check: requireOutlived},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			config := double.StubConfig()
			config.Env[double.OrphanEnv] = tc.leave
			config.Timeouts.Stop = time.Second
			_, _, stop := double.LaunchStub(ctx, t, config)
			tc.check(t, stop(ctx))
		})
	}
}

func TestLauncherKillsAndReportsWhatAFailedLaunchLeaves(t *testing.T) {
	ctx := context.Background()
	home, err := sandbox.NewHome(ctx, testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	config := double.StubConfig()
	config.Env[double.OrphanEnv] = double.OrphanAbort
	config.Timeouts.Stop = time.Second
	_, _, err = shell.NewLauncher(config)(ctx, nil, home)
	require.ErrorIs(t, err, shell.ErrExitedEarly)
	requireOutlived(t, err)
}
