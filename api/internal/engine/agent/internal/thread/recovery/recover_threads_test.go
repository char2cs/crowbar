package recovery_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture/stub"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestThreadsRecover_FailsPendingThreadsWithAnOpenCreateKeepingThePrompt(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, "open")
	w.Pending(t, "no-operation")
	w.Pending(t, "started")
	_, err := w.Threads.Start(t.Context(), "started")
	require.NoError(t, err)
	*w.Operations = stub.Operations{"open", "started", "never-minted"}

	require.NoError(t, w.Threads.Recover(t.Context()))

	failed, err := w.Threads.Get(t.Context(), "open")
	require.NoError(t, err)
	assert.Equal(t, state.Failed, failed.State)
	assert.Equal(t, recovery.RestartReason, failed.Reason)
	assert.Equal(t, "hello", failed.Prompt)
	untouched, err := w.Threads.Get(t.Context(), "no-operation")
	require.NoError(t, err)
	assert.Equal(t, state.Pending, untouched.State)
	ready, err := w.Threads.Get(t.Context(), "started")
	require.NoError(t, err)
	assert.Equal(t, state.Ready, ready.State)
}

func TestThreadsRecover_NeverMintsAMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)
	*w.Operations = stub.Operations{"never-minted"}

	require.NoError(t, w.Threads.Recover(t.Context()))

	_, err := w.Threads.Get(t.Context(), "never-minted")
	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestThreadsRecover_ARepeatChangesNothing(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	*w.Operations = stub.Operations{fixture.ThreadID}
	require.NoError(t, w.Threads.Recover(t.Context()))
	facts := w.H.FactCount(t)

	require.NoError(t, w.Threads.Recover(t.Context()))

	assert.Equal(t, facts, w.H.FactCount(t))
}
