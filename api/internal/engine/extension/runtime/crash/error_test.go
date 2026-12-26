package crash

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

func TestError(t *testing.T) {
	cause := errors.New("trap")
	err := error(&Error{Action: "action", Cause: cause})
	require.ErrorIs(t, err, cause)
	require.Equal(t, "action crashed: trap", err.Error())
}

func TestErrorNamesTheKindOfFailureWithoutTheStack(t *testing.T) {
	stack := errors.New("wasm error: unreachable\nwasm stack trace:\n\tmain.action()")
	tests := []struct {
		name  string
		cause error
		kind  string
	}{
		{name: "a trap", cause: stack, kind: "trapped"},
		{name: "out of CPU time", cause: errors.Join(stack, budget.ErrCPUBudget), kind: "out of CPU time"},
		{name: "past the wall clock", cause: errors.Join(stack, budget.ErrWallClock), kind: "timed out"},
		{name: "past a deadline", cause: errors.Join(stack, context.DeadlineExceeded), kind: "timed out"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trap := &Error{Action: "action", Cause: tt.cause}

			require.Equal(t, tt.kind, trap.Kind())
			require.Equal(t, "action crashed: "+tt.kind, trap.Summary())
		})
	}
}

func TestErrorStoppedByNamesTheCauseAheadOfTheTrap(t *testing.T) {
	trap := errors.New("module closed with context canceled")
	stopped := &Error{Action: "action", Cause: trap}

	stopped.StoppedBy(budget.ErrCPUBudget)

	require.ErrorIs(t, stopped, trap)
	require.ErrorIs(t, stopped, budget.ErrCPUBudget)
	require.Equal(t, "out of CPU time", stopped.Kind())
	require.Equal(t, "action crashed: cpu budget exceeded: module closed with context canceled", stopped.Error())
}
