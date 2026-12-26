package lease_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRenew(t *testing.T) {
	t.Parallel()

	tests := []renewCase{
		{name: "moves the lease forward"},
		{name: "lapsed lease is stale", lapsed: true, wantCode: problem.InvalidArgument},
		{name: "settled operation conflicts", cancelled: true, wantCode: problem.Conflict, wantText: "cannot renew while cancelled"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type renewCase struct {
	name      string
	lapsed    bool
	cancelled bool
	wantCode  problem.Code
	wantText  string
}

func (c renewCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	clock := NewClock()
	started := MustStart(t, ops, clock, SpecOf(LeaseID))
	if c.lapsed {
		_, err := lapse.Lapse(context.Background(), ops, clock, LeaseID, problem.Problem{Code: problem.Timeout, Message: "timed out"})
		require.NoError(t, err)
	}
	if c.cancelled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, LeaseID)
		require.NoError(t, err)
	}

	renewed, err := lease.Renew(context.Background(), ops, clock, LeaseID)

	assert.Equal(t, c.wantCode, CodeOf(err))
	if c.wantText != "" {
		require.ErrorContains(t, err, c.wantText)
	}
	if c.wantCode != "" {
		return
	}
	assert.True(t, renewed.Lease.Until.After(started.Lease.Until))
	assert.Equal(t, domainoperation.Running, renewed.State)
}
