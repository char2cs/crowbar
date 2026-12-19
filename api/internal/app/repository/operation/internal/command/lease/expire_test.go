package lease_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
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

	ops, db := spy.NewOps(t)
	started := spy.MustStart(t, ops, spy.NewClock(), spy.TestSpec(spy.LeaseID))
	now := started.CreatedAt.Add(c.after)

	require.NoError(t, lease.Expire(context.Background(), ops, now))
	require.NoError(t, lease.Expire(context.Background(), ops, now))

	found := spy.MustFind(t, ops, spy.LeaseID)
	assert.Equal(t, c.wantState, found.State)
	assert.Equal(t, c.wantLapse, spy.CountNamed(spy.FactsOf(t, db), event.OperationLapsed))
	assert.Equal(t, c.wantLapse > 0, found.Lease.Reason == lease.TimedOut)
}
