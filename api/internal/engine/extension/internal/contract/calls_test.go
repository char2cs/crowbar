package contract_test

import (
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func newCalls(
	extension extension.ID,
	table *continuation.Table,
) *contract.Calls {
	return contract.NewCalls(extension, table, table)
}

func newTable() *continuation.Table {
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
	timeoutResult := runtime.ToolResult{Text: "timed out", IsError: true}

	id, err := calls.Pending(context.Background(), 60_000, timeoutResult, "ws-1")
	require.NoError(t, err)
	listed, err := calls.List(context.Background(), "ws-1")
	require.NoError(t, err)
	elsewhere, err := calls.List(context.Background(), "ws-2")
	require.NoError(t, err)
	completed, err := calls.Complete(context.Background(), id, runtime.ToolResult{Text: "done"})
	require.NoError(t, err)
	afterwards, err := calls.List(context.Background(), "ws-1")
	require.NoError(t, err)

	require.Equal(t, []string{id}, listed)
	require.Empty(t, elsewhere)
	require.False(t, completed.Failed)
	require.Empty(t, afterwards)
	value, awaitErr := table.Await(context.Background(), id, time.Second)
	require.NoError(t, awaitErr)
	var decoded runtime.ToolResult
	require.NoError(t, json.Unmarshal(value, &decoded))
	require.Equal(t, "done", decoded.Text)
}

func TestCallsRefuseAnotherExtensionsWaitIds(t *testing.T) {
	table := newTable()
	id, err := newCalls("deterministic-workflows", table).Pending(context.Background(), 1000, runtime.ToolResult{}, "t")
	require.NoError(t, err)
	calls := newCalls(owner, table)

	completed, completeErr := calls.Complete(context.Background(), id, runtime.ToolResult{})
	failedWait, failErr := calls.Fail(context.Background(), id, "no")

	require.NoError(t, completeErr)
	require.NoError(t, failErr)
	require.True(t, completed.Failed)
	require.IsType(t, runtime.ErrorInvalid{}, completed.Err)
	require.True(t, failedWait.Failed)
	require.IsType(t, runtime.ErrorInvalid{}, failedWait.Err)
}

func TestCallsFailEndsTheWaitWithTheReason(t *testing.T) {
	table := newTable()
	calls := newCalls(owner, table)
	id, err := calls.Pending(context.Background(), 1000, runtime.ToolResult{}, "t")
	require.NoError(t, err)

	result, err := calls.Fail(context.Background(), id, "worktree gone")

	require.NoError(t, err)
	require.False(t, result.Failed)
	_, awaitErr := table.Await(context.Background(), id, time.Second)
	require.ErrorIs(t, awaitErr, model.ErrFailed)
}

func TestCallsPendingClampsAnEnormousTimeout(t *testing.T) {
	table := newTable()
	calls := newCalls(owner, table)

	id, err := calls.Pending(context.Background(), math.MaxUint64, runtime.ToolResult{}, "t")

	require.NoError(t, err)
	listed, listErr := calls.List(context.Background(), "t")
	require.NoError(t, listErr)
	require.Equal(t, []string{id}, listed)
}
