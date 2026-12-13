package extkit_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestCrashAtRestartsEngine(t *testing.T) {
	ctx, session := openSession(t)
	crashed := session.Engine()
	err := session.CrashAt(ctx, "folder.created", func(ctx context.Context) error {
		_, actErr := session.Act(ctx, "sample", extkit.HarnessAction{ID: "ping", Origin: extkit.OriginUser})
		return actErr
	})
	require.NoError(t, err)
	require.Equal(t, extkit.KillExitCode, crashed.ExitCode())
	require.NotSame(t, crashed, session.Engine())
	_, err = session.Status(ctx, "sample")
	require.NoError(t, err)
}

func TestCrashAtReportsEngineThatSurvives(t *testing.T) {
	ctx, session := openSession(t)
	short, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	err := session.CrashAt(short, "folder.created", func(context.Context) error { return nil })
	require.ErrorIs(t, err, extkit.ErrNotKilled)
}
