package operation_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func accepted() operation.Operation {
	return operation.Operation{ID: "op-1", Kind: operation.ThreadCreate, State: operation.Accepted, CreatedAt: epoch()}
}

func inState(
	t *testing.T,
	state operation.State,
) operation.Operation {
	t.Helper()
	started, err := accepted().Start(epoch())
	require.NoError(t, err)
	switch state {
	case operation.Accepted:
		return accepted()
	case operation.Running:
		return started
	case operation.Succeeded:
		done, err := started.Succeed(epoch())
		require.NoError(t, err)
		return done
	case operation.Failed:
		failed, err := started.Fail(epoch(), problem.Problem{Code: problem.Internal, Message: "boom"})
		require.NoError(t, err)
		return failed
	case operation.Lapsed:
		lapsed, err := started.Lapse(epoch(), unapproved())
		require.NoError(t, err)
		return lapsed
	case operation.Cancelled:
		cancelled, err := started.Cancel(epoch())
		require.NoError(t, err)
		return cancelled
	}
	return started
}

func unapproved() problem.Problem {
	return problem.Problem{Code: problem.NeedsApproval, Message: "Git needs approval in Settings › Extensions", Extension: "git"}
}

func apply(
	o operation.Operation,
	verb string,
	now time.Time,
) (
	operation.Operation,
	error,
) {
	switch verb {
	case "start":
		return o.Start(now)
	case "succeed":
		return o.Succeed(now)
	case "fail":
		return o.Fail(now, problem.Problem{Code: problem.Internal, Message: "boom"})
	case "lapse":
		return o.Lapse(now, unapproved())
	case "cancel":
		return o.Cancel(now)
	case "reject":
		return o.Reject(now, unapproved())
	default:
		return o.Retry(now)
	}
}

type transition struct {
	name string
	from operation.State
	verb string
	want operation.State
}

func TestOperation_Transitions(t *testing.T) {
	now := epoch().Add(time.Minute)
	tests := []transition{
		{"start accepted", operation.Accepted, "start", operation.Running},
		{"succeed running", operation.Running, "succeed", operation.Succeeded},
		{"fail running", operation.Running, "fail", operation.Failed},
		{"lapse running", operation.Running, "lapse", operation.Lapsed},
		{"cancel running", operation.Running, "cancel", operation.Cancelled},
		{"reject running", operation.Running, "reject", operation.Cancelled},
		{"reject failed", operation.Failed, "reject", operation.Cancelled},
		{"reject lapsed", operation.Lapsed, "reject", operation.Cancelled},
		{"retry failed", operation.Failed, "retry", operation.Running},
		{"retry lapsed", operation.Lapsed, "retry", operation.Running},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := inState(t, tc.from)
			got, err := apply(before, tc.verb, now)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.State)
			assert.Equal(t, before.Version+1, got.Version)
			assert.Equal(t, now, got.UpdatedAt)
		})
	}
}

func TestOperation_TransitionsRefused(t *testing.T) {
	tests := []transition{
		{"start running", operation.Running, "start", operation.Running},
		{"succeed accepted", operation.Accepted, "succeed", operation.Accepted},
		{"fail succeeded", operation.Succeeded, "fail", operation.Succeeded},
		{"lapse failed", operation.Failed, "lapse", operation.Failed},
		{"cancel cancelled", operation.Cancelled, "cancel", operation.Cancelled},
		{"reject succeeded", operation.Succeeded, "reject", operation.Succeeded},
		{"reject cancelled", operation.Cancelled, "reject", operation.Cancelled},
		{"retry running", operation.Running, "retry", operation.Running},
		{"retry cancelled", operation.Cancelled, "retry", operation.Cancelled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := inState(t, tc.from)
			got, err := apply(before, tc.verb, epoch())
			require.ErrorIs(t, err, problem.ErrConflict)
			assert.Equal(t, before, got)
		})
	}
}

func TestOperation_RejectedKeepsItsReason(t *testing.T) {
	running := inState(t, operation.Running)
	rejected, err := running.Reject(epoch(), unapproved())
	require.NoError(t, err)
	cancelled, err := running.Cancel(epoch())
	require.NoError(t, err)

	assert.True(t, rejected.Rejected())
	assert.Equal(t, unapproved(), *rejected.Error)
	assert.False(t, cancelled.Rejected())
	assert.False(t, running.Rejected())
}

func TestOperation_Attempts(t *testing.T) {
	running := inState(t, operation.Running)
	assert.Equal(t, idempotency.AttemptKey("op-1", 1), running.AttemptKey())

	failed, err := running.Fail(epoch(), problem.Problem{Code: problem.Internal, Message: "boom"})
	require.NoError(t, err)
	retried, err := failed.Retry(epoch().Add(time.Hour))
	require.NoError(t, err)

	assert.Equal(t, idempotency.AttemptKey("op-1", 2), retried.AttemptKey())
	assert.Nil(t, retried.Error)
	assert.Equal(t, epoch().Add(time.Hour+operation.DefaultLeaseTerm), retried.Lease.Until)
}

func TestOperation_Lapse(t *testing.T) {
	lapsed := inState(t, operation.Lapsed)

	failure := unapproved()
	assert.Equal(t, &failure, lapsed.Error)
	assert.Equal(t, failure.Message, lapsed.Lease.Reason)
	assert.True(t, lapsed.Lease.Lapsed())
}
