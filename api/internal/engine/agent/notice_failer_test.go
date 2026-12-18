package agent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func TestNoticeFailer_ReleasesTheThreadLockAndSkipsAHeldOne(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	stages := agent.StagesOf(w.agent)
	failer := agent.NewNoticeFailer(w.agent)
	runner := session.Runner{ID: "r1", ProviderID: claude, CurrentChatID: "t1"}

	failer.FailTurn(t.Context(), runner, terminal.Notice{})
	unlock, err := stages.Live.Locks.Lock(t.Context(), "t1")
	require.NoError(t, err)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	failer.FailTurn(cancelled, runner, terminal.Notice{})
	unlock()

	relock, err := stages.Live.Locks.Lock(t.Context(), "t1")
	require.NoError(t, err)
	relock()
}
