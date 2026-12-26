package engine_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

func TestEngineStop(t *testing.T) {
	homeDir, err := config.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	binary := crowbar.Config(t).Binary
	daemon, err := engine.Start(context.Background(), binary, homeDir)
	require.NoError(t, err)
	require.Equal(t, -1, daemon.ExitCode())
	require.NoError(t, daemon.Stop(context.Background()))
	<-daemon.Exited()
	require.Equal(t, 0, daemon.ExitCode())
}

func TestStartRefusesMissingBinary(t *testing.T) {
	homeDir, err := config.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	_, err = engine.Start(context.Background(), "/nonexistent/crowbar", homeDir)
	require.Error(t, err)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
