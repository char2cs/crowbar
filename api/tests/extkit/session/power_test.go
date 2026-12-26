package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
)

func TestPower(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	require.NoError(t, sess.Enable(ctx, "sample"))
	require.NoError(t, sess.Disable(ctx, "sample"))
	require.NoError(t, sess.RestartExtension(ctx, "sample"))
}

func TestPowerFailsWhenEngineStopped(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	require.NoError(t, sess.Engine().Stop(ctx))
	require.Error(t, sess.Enable(ctx, "sample"))
}
