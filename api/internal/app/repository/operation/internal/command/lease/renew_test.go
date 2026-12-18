package lease_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRenew(t *testing.T) {
	t.Parallel()

	tests := []renewCase{
		{name: "moves the lease forward"},
		{name: "lapsed lease is stale", lapsed: true, wantCode: problem.InvalidArgument},
		{name: "settled operation conflicts", cancelled: true, wantCode: problem.Conflict},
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
}

func (c renewCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	started := spy.MustStart(t, ops, clock, spy.TestSpec(spy.LeaseID))
	if c.lapsed {
		_, err := lapse.Lapse(context.Background(), ops, clock, spy.LeaseID, "timed out")
		require.NoError(t, err)
	}
	if c.cancelled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, spy.LeaseID)
		require.NoError(t, err)
	}

	renewed, err := lease.Renew(context.Background(), ops, clock, spy.LeaseID)

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	if c.wantCode != "" {
		return
	}
	assert.True(t, renewed.Lease.Until.After(started.Lease.Until))
	assert.Equal(t, domainoperation.Running, renewed.State)
}
