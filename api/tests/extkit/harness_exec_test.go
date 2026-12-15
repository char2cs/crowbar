package extkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestExecuteStopsOnCancel(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = extkit.NewHarnessCLI("/bin/sleep", home).Run(ctx, "30")
	require.ErrorIs(t, err, context.Canceled)
}
