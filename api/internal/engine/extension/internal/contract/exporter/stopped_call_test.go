package exporter_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/ending"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

const guestStack = "wasm error: unreachable\nwasm stack trace:\n\tmain.action()"

type stopCase struct {
	name    string
	failure error
	want    problem.Problem
	lapsed  *problem.Problem
	crashed bool
	keeps   error
}

func killed(
	cause error,
) error {
	trap := &crash.Error{Action: "action", Cause: errors.Join(errors.New(guestStack), cause)}
	return fault.Failed{Reason: trap.Summary(), Cause: trap}
}

func (c stopCase) check(
	t *testing.T,
) {
	lease := &recordingLease{lapsed: map[string]problem.Problem{}}
	instance := &fakeInstance{err: c.failure}
	exports := exporter.New(instance, fixedClock{now: epoch()}, statelessSource{}, lease, "git", "Demo")
	built := userContext(t)
	built.Operation = "op-1"

	_, err := exports.Action(context.Background(), "a", built, "{}")

	require.Equal(t, c.want, problem.Of(err))
	require.Equal(t, c.want.Code, problem.CodeOf(fmt.Errorf("serving: %w", err)))
	lapsed := c.lapsed
	if lapsed == nil {
		lapsed = &c.want
	}
	require.Equal(t, map[string]problem.Problem{"op-1": *lapsed}, lease.lapsed)
	require.NotContains(t, err.Error(), "wasm stack trace")
	var trap *crash.Error
	require.Equal(t, c.crashed, errors.As(err, &trap))
	if c.keeps != nil {
		require.ErrorIs(t, err, c.keeps)
	}
}

func TestAStoppedCallNeverHandsOutTheGuestStack(t *testing.T) {
	approval := problem.Problem{Code: problem.NeedsApproval, Message: "Demo needs approval in Settings › Extensions", Extension: "git"}
	tests := []stopCase{
		{name: "a missing approval", failure: killed(verdict.Unapproved{Reason: "needs approval: process:git"}), want: approval},
		{name: "switched off", failure: killed(verdict.Off{Reason: "Demo is off"}), want: problem.Problem{Code: problem.Unavailable, Message: "Demo is off", Extension: "git"}},
		{name: "a trap", failure: killed(nil), crashed: true, want: problem.Problem{Code: problem.Internal, Message: "Demo could not finish this request: trapped"}},
		{name: "out of CPU time", failure: killed(budget.ErrCPUBudget), crashed: true, keeps: budget.ErrCPUBudget, want: problem.Problem{Code: problem.Internal, Message: "Demo could not finish this request: out of CPU time"}},
		{name: "past its deadline", failure: killed(budget.ErrWallClock), crashed: true, keeps: budget.ErrWallClock, want: problem.Problem{Code: problem.Internal, Message: "Demo could not finish this request: timed out"}, lapsed: &problem.Problem{Code: problem.Timeout, Message: "Demo could not finish this request: timed out"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestARefusalKeepsTheLapseThatFailedWhileTheCallEnded(t *testing.T) {
	lease := &recordingLease{lapsed: map[string]problem.Problem{}, err: errLapseStore}
	failure := killed(verdict.Unapproved{Reason: "needs approval: process:git"})
	instance := &fakeInstance{err: failure}
	instance.inspect = func(ctx context.Context) {
		assert.ErrorIs(t, ending.Run(ctx, failure), errLapseStore)
	}
	exports := exporter.New(instance, fixedClock{now: epoch()}, statelessSource{}, lease, "git", "Demo")
	built := userContext(t)
	built.Operation = "op-1"

	_, err := exports.Action(context.Background(), "a", built, "{}")

	require.ErrorIs(t, err, errLapseStore)
	require.Equal(t, problem.NeedsApproval, problem.CodeOf(err))
}

func TestAStoppedCallNamesAFailedLapseOnce(t *testing.T) {
	lease := &recordingLease{lapsed: map[string]problem.Problem{}, err: errLapseStore}
	failure := errors.New("pool is closed")
	instance := &fakeInstance{}
	instance.inspect = func(ctx context.Context) {
		instance.err = errors.Join(failure, ending.Run(ctx, failure))
	}
	exports := exporter.New(instance, fixedClock{now: epoch()}, statelessSource{}, lease, "git", "Demo")
	built := userContext(t)
	built.Operation = "op-1"

	_, err := exports.Action(context.Background(), "a", built, "{}")

	require.ErrorIs(t, err, errLapseStore)
	require.Equal(t, 1, strings.Count(err.Error(), errLapseStore.Error()))
}
