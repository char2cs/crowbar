package double_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
)

func TestStubConfigPointsTheShellAtTheTestBinary(t *testing.T) {
	config := double.StubConfig()
	require.Equal(t, os.Args[0], config.Binary)
	require.Equal(t, double.StubShell, config.Env[double.StubEnv])
	require.Equal(t, double.TestPoll, config.Timeouts.Poll)
}

func TestLinesOfSplitsTheLogFile(t *testing.T) {
	home, err := sandbox.NewHome(t.Context(), testkit.ShortDir(t), testkit.PathsBinary(t))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(home.Root, "x.log"), []byte("a\nb\n"), 0o600))
	require.Equal(t, []string{"a", "b"}, double.LinesOf(t, home, "x.log"))
}

func TestLaunchStubStartsTheStubShellAndLogsItsStart(t *testing.T) {
	ctx := context.Background()
	driven, home, stop := double.LaunchStub(ctx, t, double.StubConfig())
	require.NotNil(t, driven.Keys)
	require.NoError(t, stop(ctx))
	require.NotEmpty(t, double.LinesOf(t, home, double.StartsFile))
}
