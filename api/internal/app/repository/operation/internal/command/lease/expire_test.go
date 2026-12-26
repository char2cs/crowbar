package lease_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestExpire(t *testing.T) {
	t.Parallel()

	tests := []expireCase{
		{name: "live lease stays", after: time.Minute, wantState: domainoperation.Running},
		{name: "due lease lapses once", after: domainoperation.DefaultLeaseTerm + time.Minute, wantState: domainoperation.Lapsed, wantLapse: 1},
		{name: "a clock jump lapses once", after: 24 * time.Hour, wantState: domainoperation.Lapsed, wantLapse: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type expireCase struct {
	name      string
	after     time.Duration
	wantState domainoperation.State
	wantLapse int
}

func (c expireCase) check(t *testing.T) {
	t.Parallel()

	ops, db := NewOps(t)
	started := MustStart(t, ops, NewClock(), SpecOf(LeaseID))
	now := started.CreatedAt.Add(c.after)

	keeper := lease.New(ops, NewClock())
	require.NoError(t, keeper.Expire(context.Background(), now))
	require.NoError(t, keeper.Expire(context.Background(), now))

	found := MustFind(t, ops, LeaseID)
	assert.Equal(t, c.wantState, found.State)
	assert.Equal(t, c.wantLapse, CountNamed(FactsOf(t, db), event.OperationLapsed))
	assert.Equal(t, c.wantLapse > 0, found.Lease.Reason == lease.TimedOut)
}

func TestLease_AHeldOperationIsRenewedInsteadOfLapsing(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, _ := NewOps(t)
	started := MustStart(t, ops, NewClock(), SpecOf(LeaseID))
	keeper := lease.New(ops, NewClock())
	first := keeper.Hold(LeaseID)
	second := keeper.Hold(LeaseID)
	past := started.CreatedAt.Add(domainoperation.DefaultLeaseTerm + time.Minute)

	require.NoError(t, keeper.Expire(ctx, past))
	renewed := MustFind(t, ops, LeaseID)
	first()
	first()
	require.NoError(t, keeper.Expire(ctx, renewed.Lease.Until))
	stillHeld := MustFind(t, ops, LeaseID)
	second()
	require.NoError(t, keeper.Expire(ctx, stillHeld.Lease.Until))

	assert.Equal(t, domainoperation.Running, renewed.State)
	assert.Equal(t, past.Add(domainoperation.DefaultLeaseTerm), renewed.Lease.Until.UTC())
	assert.Equal(t, domainoperation.Running, stillHeld.State)
	assert.Equal(t, domainoperation.Lapsed, MustFind(t, ops, LeaseID).State)
}
