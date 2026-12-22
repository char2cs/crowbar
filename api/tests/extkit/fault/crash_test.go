package fault_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

func TestAtRestartsEngine(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	crashed := sess.Engine()
	err := fault.At(ctx, sess, "folder.created", func(ctx context.Context) error {
		_, actErr := sess.Act(ctx, "sample", session.Action{ID: "ping", Origin: session.OriginUser})
		return actErr
	})
	require.NoError(t, err)
	require.Equal(t, engine.KillExitCode, crashed.ExitCode())
	require.NotSame(t, crashed, sess.Engine())
	_, err = sess.Status(ctx, "sample")
	require.NoError(t, err)
}

func TestAtReportsEngineThatSurvives(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	short, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	err := fault.At(short, sess, "folder.created", func(context.Context) error { return nil })
	require.ErrorIs(t, err, fault.ErrNotKilled)
}
