package command_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/cli"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/home"
	"github.com/stretchr/testify/require"
)

func TestExecuteStopsOnCancel(t *testing.T) {
	homeDir, err := home.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = cli.New("/bin/sleep", homeDir).Run(ctx, "30")
	require.ErrorIs(t, err, context.Canceled)
}
