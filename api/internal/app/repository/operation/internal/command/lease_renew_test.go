package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	ops, _ := newOps(t)
	clock := newClock()
	started := mustStart(t, ops, clock, testSpec(leaseID))
	if c.lapsed {
		_, err := Lapse(context.Background(), ops, clock, leaseID, "timed out")
		require.NoError(t, err)
	}
	if c.cancelled {
		_, err := Cancel(context.Background(), ops, clock, leaseID)
		require.NoError(t, err)
	}

	renewed, err := Renew(context.Background(), ops, clock, leaseID)

	assert.Equal(t, c.wantCode, codeOf(err))
	if c.wantCode != "" {
		return
	}
	assert.True(t, renewed.Lease.Until.After(started.Lease.Until))
	assert.Equal(t, domainoperation.Running, renewed.State)
}
