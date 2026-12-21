package callhost_test

import (
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witcalls "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/calls"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func newCalls(
	owner extension.ID,
	table continuation.Table,
) witcalls.Host {
	return callhost.NewCalls(owner, table.Waiter, table.Settler)
}

func newTable() continuation.Table {
	return continuation.New(&steppingContinuationClock{now: epoch()})
}

type steppingContinuationClock struct{ now time.Time }

func (c *steppingContinuationClock) Now() time.Time { return c.now }

func (c *steppingContinuationClock) After(
	time.Duration,
) <-chan time.Time {
	return make(chan time.Time)
}

func TestCallsPendingCompleteAndList(t *testing.T) {
	table := newTable()
	calls := newCalls(owner, table)
	timeoutResult := wittypes.ToolResult{Text: "timed out", IsError: true}

	id, err := calls.Pending(context.Background(), 60_000, timeoutResult, "ws-1")
	require.NoError(t, err)
	listed, err := calls.List(context.Background(), "ws-1")
	require.NoError(t, err)
	elsewhere, err := calls.List(context.Background(), "ws-2")
	require.NoError(t, err)
	completed, err := calls.Complete(context.Background(), id, wittypes.ToolResult{Text: "done"})
	require.NoError(t, err)
	afterwards, err := calls.List(context.Background(), "ws-1")
	require.NoError(t, err)

	require.Equal(t, []string{id}, listed)
	require.Empty(t, elsewhere)
	require.False(t, completed.Failed)
	require.Empty(t, afterwards)
	value, awaitErr := table.Waiter.Await(context.Background(), id, time.Second)
	require.NoError(t, awaitErr)
	var decoded wittypes.ToolResult
	require.NoError(t, json.Unmarshal(value, &decoded))
	require.Equal(t, "done", decoded.Text)
}

func TestCallsRefuseAnotherExtensionsWaitIds(t *testing.T) {
	table := newTable()
	id, err := newCalls("deterministic-workflows", table).Pending(context.Background(), 1000, wittypes.ToolResult{}, "t")
	require.NoError(t, err)
	calls := newCalls(owner, table)

	completed, completeErr := calls.Complete(context.Background(), id, wittypes.ToolResult{})
	failedWait, failErr := calls.Fail(context.Background(), id, "no")

	require.NoError(t, completeErr)
	require.NoError(t, failErr)
	require.True(t, completed.Failed)
	require.IsType(t, wittypes.ErrorInvalid{}, completed.Err)
	require.True(t, failedWait.Failed)
	require.IsType(t, wittypes.ErrorInvalid{}, failedWait.Err)
}

func TestCallsFailEndsTheWaitWithTheReason(t *testing.T) {
	table := newTable()
	calls := newCalls(owner, table)
	id, err := calls.Pending(context.Background(), 1000, wittypes.ToolResult{}, "t")
	require.NoError(t, err)

	result, err := calls.Fail(context.Background(), id, "worktree gone")

	require.NoError(t, err)
	require.False(t, result.Failed)
	_, awaitErr := table.Waiter.Await(context.Background(), id, time.Second)
	require.ErrorIs(t, awaitErr, fault.ErrFailed)
}

func TestCallsPendingClampsAnEnormousTimeout(t *testing.T) {
	table := newTable()
	calls := newCalls(owner, table)

	id, err := calls.Pending(context.Background(), math.MaxUint64, wittypes.ToolResult{}, "t")

	require.NoError(t, err)
	listed, listErr := calls.List(context.Background(), "t")
	require.NoError(t, listErr)
	require.Equal(t, []string{id}, listed)
}

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

const owner extension.ID = "git"
