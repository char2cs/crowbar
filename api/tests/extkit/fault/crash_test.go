package fault_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

func TestKillRestartsEngine(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	crashed := sess.Engine()
	killed, err := fault.KillAt(ctx, sess, fault.FactFolderChanged, func(ctx context.Context) error {
		_, actErr := sess.Act(ctx, "sample", session.Action{ID: "ping", Origin: session.OriginUser})
		return actErr
	})
	require.NoError(t, err)
	require.True(t, killed)
	require.Equal(t, engine.KillExitCode, crashed.ExitCode())
	require.NotSame(t, crashed, sess.Engine())
	_, err = sess.Status(ctx, "sample")
	require.NoError(t, err)
}

func TestKillReportsEngineThatEndsAnotherWay(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	killed, err := fault.KillAt(ctx, sess, fault.FactFolderChanged, func(ctx context.Context) error {
		return sess.Engine().Stop(ctx)
	})
	require.ErrorIs(t, err, fault.ErrNotKilled)
	require.False(t, killed)
}
