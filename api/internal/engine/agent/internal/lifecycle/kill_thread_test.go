package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestKillThreadKill(t *testing.T) {
	ender := &fakeStopEnder{markOK: true}
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	end := newStopEnd(newFakeLedger(), live, ender)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.NoError(t, lifecycle.NewKillThread(end).Kill(ctx, "t1"))
	require.Equal(t, []string{"r1/stopped"}, ender.retired)
}
