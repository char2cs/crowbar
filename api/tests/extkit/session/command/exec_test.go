package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session/cli"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

func TestExecuteStopsOnCancel(t *testing.T) {
	homeDir, err := config.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = cli.New("/bin/sleep", homeDir).Run(ctx, "30")
	require.ErrorIs(t, err, context.Canceled)
}
