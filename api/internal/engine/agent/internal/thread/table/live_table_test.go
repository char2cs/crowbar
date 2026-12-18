package table_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	threadtable "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func liveRunner(
	id string,
	threadID string,
) session.Runner {
	return session.Runner{ID: id, CurrentChatID: threadID, ProviderID: "claude"}
}

func TestLiveTableAddAndLookups(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	require.ErrorIs(t, table.Add(liveRunner("r2", "t1")), fault.ErrHasLiveRunner)

	byThread, ok := table.ByThread("t1")
	assert.True(t, ok)
	assert.Equal(t, "r1", byThread.ID)
	byRunner, ok := table.ByRunner("r1")
	assert.True(t, ok)
	assert.Equal(t, "t1", byRunner.CurrentChatID)

	_, ok = table.ByThread("missing")
	assert.False(t, ok)
	_, ok = table.ByRunner("missing")
	assert.False(t, ok)
	_, ok = table.View("missing")
	assert.False(t, ok)
}

func TestLiveTableStartedAndSettled(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	_, ok := table.Settled("t1")
	assert.False(t, ok)
	assert.Empty(t, table.Started())

	assert.False(t, table.MarkStarted("r1"))
	assert.False(t, table.MarkStarted("missing"))
	settled, ok := table.Settled("t1")
	assert.True(t, ok)
	assert.Equal(t, "r1", settled.ID)
	assert.Len(t, table.Started(), 1)

	_, claimed := table.ClaimExit("r1")
	assert.True(t, claimed)
	_, ok = table.Settled("t1")
	assert.False(t, ok)
}

func TestLiveTableExitBeforeStart(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	require.NoError(t, table.Add(liveRunner("r2", "t2")))

	assert.True(t, table.ExitBeforeStart("r1"))
	assert.True(t, table.MarkStarted("r1"))

	table.MarkStarted("r2")
	assert.False(t, table.ExitBeforeStart("r2"))
	assert.False(t, table.ExitBeforeStart("missing"))
}

func TestLiveTableExitLifecycle(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	table.MarkStarted("r1")

	exited, ok := table.MarkExiting("r1", "stopped")
	require.True(t, ok)
	_, ok = table.MarkExiting("missing", "x")
	assert.False(t, ok)
	_, unending := table.Unending("r1")
	assert.False(t, unending)

	table.NoteCause("r1", "ignored: first cause wins")
	table.NoteCause("missing", "x")
	table.NoteExit("r1", "code 2")
	table.NoteExit("missing", "x")

	claim, ok := table.ClaimExit("r1")
	require.True(t, ok)
	assert.Equal(t, "stopped", claim.Cause)
	assert.Equal(t, "code 2", claim.Exit)
	assert.True(t, claim.Started)
	assert.Equal(t, "r1", claim.Runner.ID)
	_, again := table.ClaimExit("r1")
	assert.False(t, again)

	table.KeepLive("r1")
	view, _ := table.View("t1")
	assert.True(t, view.Exiting)

	table.Remove("r1")
	table.Remove("r1")
	<-exited
	_, ok = table.ByThread("t1")
	assert.False(t, ok)
}

func TestLiveTableKeepLiveRevivesUnclaimed(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	table.MarkExiting("r1", "idle")
	table.KeepLive("r1")
	table.KeepLive("missing")

	_, unending := table.Unending("r1")
	assert.True(t, unending)
	claim, _ := table.ClaimExit("r1")
	assert.Empty(t, claim.Cause)
}

func TestLiveTableExitAll(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	require.NoError(t, table.Add(liveRunner("r2", "t2")))
	table.NoteCause("r2", "already")

	table.ExitAll("restart")

	first, _ := table.ClaimExit("r1")
	second, _ := table.ClaimExit("r2")
	assert.Equal(t, "restart", first.Cause)
	assert.Equal(t, "already", second.Cause)
}

func TestLiveTableUpdate(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	rename := func(r *session.Runner) { r.ReportedModel = "opus" }

	updated, ok := table.Update("r1", rename)
	assert.True(t, ok)
	assert.Equal(t, "opus", updated.ReportedModel)
	_, ok = table.Update("missing", rename)
	assert.False(t, ok)

	table.ClaimExit("r1")
	_, ok = table.Update("r1", rename)
	assert.False(t, ok)
}

func TestLiveTableInTurnOrder(t *testing.T) {
	table := threadtable.NewTable[string]()
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	ran := 0
	table.InTurnOrder("t1", func() { ran++ })
	table.InTurnOrder("missing", func() { ran++ })
	assert.Equal(t, 2, ran)
}

func TestLiveTableAwaitDormant(t *testing.T) {
	t.Run("no entry", func(t *testing.T) {
		table := threadtable.NewTable[string]()
		_, live, err := table.AwaitDormant(context.Background(), "t1")
		require.NoError(t, err)
		assert.False(t, live)
	})
	t.Run("not exiting", func(t *testing.T) {
		table := threadtable.NewTable[string]()
		require.NoError(t, table.Add(liveRunner("r1", "t1")))
		got, live, err := table.AwaitDormant(context.Background(), "t1")
		require.NoError(t, err)
		assert.True(t, live)
		assert.Equal(t, "r1", got.ID)
	})
	t.Run("exiting then removed", func(t *testing.T) {
		table := threadtable.NewTable[string]()
		require.NoError(t, table.Add(liveRunner("r1", "t1")))
		table.MarkExiting("r1", "stop")
		done := make(chan bool)
		go func() {
			_, live, err := table.AwaitDormant(context.Background(), "t1")
			assert.NoError(t, err)
			done <- live
		}()
		table.Remove("r1")
		assert.False(t, <-done)
	})
	t.Run("exiting and canceled", func(t *testing.T) {
		table := threadtable.NewTable[string]()
		require.NoError(t, table.Add(liveRunner("r1", "t1")))
		table.MarkExiting("r1", "stop")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, err := table.AwaitDormant(ctx, "t1")
		require.ErrorIs(t, err, context.Canceled)
	})
}

func TestLiveTableLaunching(t *testing.T) {
	table := threadtable.NewTable[string]()
	assert.False(t, table.Launching("r1"))
	end := table.BeginLaunch("r1")
	assert.True(t, table.Launching("r1"))
	end()
	assert.False(t, table.Launching("r1"))
}

func TestLiveTableReplacementPhase(t *testing.T) {
	table := threadtable.NewTable[string]()
	assert.Equal(t, phase.PhaseStarting, table.ReplacementPhase("t1"))
	require.NoError(t, table.Add(liveRunner("r1", "t1")))
	assert.Equal(t, phase.PhaseSwitching, table.ReplacementPhase("t1"))
}
