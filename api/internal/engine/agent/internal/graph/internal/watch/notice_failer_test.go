package watch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type failedTurns struct {
	intake.Watching
	runners []string
}

func (f *failedTurns) FailTurnOnNotice(
	_ context.Context,
	runner model.Runner,
	_ provider.TerminalNotice,
) {
	f.runners = append(f.runners, runner.ID)
}

func TestNoticeFailer_ReleasesTheThreadLockAndSkipsAHeldOne(t *testing.T) {
	locks := exclusion.NewLocks()
	failed := &failedTurns{}
	failer := watch.NewNoticeFailer(locks, failed)
	runner := model.Runner{ID: "r1", ProviderID: "claude", CurrentChatID: "t1"}

	failer.FailTurn(t.Context(), runner, provider.TerminalNotice{})
	unlock, err := locks.Lock(t.Context(), "t1")
	require.NoError(t, err)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	failer.FailTurn(cancelled, runner, provider.TerminalNotice{})
	unlock()

	relock, err := locks.Lock(t.Context(), "t1")
	require.NoError(t, err)
	relock()
	assert.Equal(t, []string{"r1"}, failed.runners)
}
