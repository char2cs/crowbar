package trace_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

var errFailed = errors.New("failed by trace")

func TestCancels_FailCancelsEveryScopeOfOneTrace(t *testing.T) {
	cancels := trace.NewCancels()
	traced := trace.With(context.Background(), "t1")
	first, doneFirst := cancels.Scope(traced)
	second, doneSecond := cancels.Scope(traced)
	other, doneOther := cancels.Scope(trace.With(context.Background(), "t2"))
	defer doneFirst()
	defer doneSecond()
	defer doneOther()

	found := cancels.Fail("t1", errFailed)

	require.True(t, found)
	require.ErrorIs(t, context.Cause(first), errFailed)
	require.ErrorIs(t, context.Cause(second), errFailed)
	require.NoError(t, other.Err())
}

func TestCancels_FailIgnoresFinishedAndUntracedCalls(t *testing.T) {
	cancels := trace.NewCancels()
	_, done := cancels.Scope(trace.With(context.Background(), "t1"))
	done()
	untraced, doneUntraced := cancels.Scope(context.Background())
	defer doneUntraced()

	require.False(t, cancels.Fail("t1", errFailed))
	require.NoError(t, untraced.Err())
}
