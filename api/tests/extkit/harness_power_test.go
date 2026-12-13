package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPower(t *testing.T) {
	ctx, session := openSession(t)
	require.NoError(t, session.Enable(ctx, "sample"))
	require.NoError(t, session.Disable(ctx, "sample"))
	require.NoError(t, session.RestartExtension(ctx, "sample"))
}

func TestPowerFailsWhenEngineStopped(t *testing.T) {
	ctx, session := openSession(t)
	require.NoError(t, session.Engine().Stop(ctx))
	require.Error(t, session.Enable(ctx, "sample"))
}
