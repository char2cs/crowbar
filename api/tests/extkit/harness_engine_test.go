package extkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestEngineStop(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	binary := fakeConfig(t).Binary
	engine, err := extkit.Start(context.Background(), binary, home)
	require.NoError(t, err)
	require.Equal(t, -1, engine.ExitCode())
	require.NoError(t, engine.Stop(context.Background()))
	<-engine.Exited()
	require.Equal(t, 0, engine.ExitCode())
}

func TestStartRefusesMissingBinary(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	_, err = extkit.Start(context.Background(), "/nonexistent/crowbar", home)
	require.Error(t, err)
}
