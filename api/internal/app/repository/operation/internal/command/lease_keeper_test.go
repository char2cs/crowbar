package command

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestLeaseKeeper(t *testing.T) {
	t.Parallel()

	tests := []keeperCase{
		{name: "renew", act: "renew", wantState: domainoperation.Running},
		{name: "lapse", act: "lapse", wantState: domainoperation.Lapsed},
		{name: "lapse all held", act: "all", wantState: domainoperation.Lapsed},
		{name: "expire", act: "expire", wantState: domainoperation.Lapsed},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type keeperCase struct {
	name      string
	act       string
	wantState domainoperation.State
}

func (c keeperCase) run(
	keeper *LeaseKeeper,
	started domainoperation.Operation,
) (
	err error,
) {
	ctx := context.Background()
	switch c.act {
	case "renew":
		_, err = keeper.Renew(ctx, leaseID)
	case "lapse":
		_, err = keeper.Lapse(ctx, leaseID, "timed out")
	case "all":
		err = keeper.LapseAllHeld(ctx, "Crowbar restarted")
	default:
		err = keeper.Expire(ctx, started.Lease.Until.Add(time.Second))
	}
	return err
}

func (c keeperCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := newOps(t)
	clock := newClock()
	started := mustStart(t, ops, clock, testSpec(leaseID))

	require.NoError(t, c.run(NewLeaseKeeper(ops, clock), started))

	assert.Equal(t, c.wantState, mustFind(t, ops, leaseID).State)
}
