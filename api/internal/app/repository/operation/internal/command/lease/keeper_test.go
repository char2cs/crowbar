package lease_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	keeper *lease.Keeper,
	started domainoperation.Operation,
) (
	err error,
) {
	ctx := context.Background()
	switch c.act {
	case "renew":
		_, err = keeper.Renew(ctx, LeaseID)
	case "lapse":
		_, err = keeper.Lapse(ctx, LeaseID, problem.Problem{Code: problem.Timeout, Message: "timed out"})
	case "all":
		err = keeper.LapseAllOpen(ctx, "Crowbar restarted")
	default:
		err = keeper.Expire(ctx, started.Lease.Until.Add(time.Second))
	}
	return err
}

func (c keeperCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	clock := NewClock()
	started := MustStart(t, ops, clock, SpecOf(LeaseID))

	require.NoError(t, c.run(lease.New(ops, clock), started))

	assert.Equal(t, c.wantState, MustFind(t, ops, LeaseID).State)
}

func TestLease_AHoldDoesNotSurviveARestartSweep(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	MustStart(t, ops, NewClock(), SpecOf(LeaseID))
	keeper := lease.New(ops, NewClock())
	defer keeper.Hold(LeaseID)()

	require.NoError(t, keeper.LapseAllOpen(context.Background(), "Crowbar restarted"))

	assert.Equal(t, domainoperation.Lapsed, MustFind(t, ops, LeaseID).State)
}
