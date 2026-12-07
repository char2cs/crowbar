package command

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	ops, db := newOps(t)
	started := mustStart(t, ops, newClock(), testSpec(leaseID))
	now := started.CreatedAt.Add(c.after)

	require.NoError(t, Expire(context.Background(), ops, now))
	require.NoError(t, Expire(context.Background(), ops, now))

	found := mustFind(t, ops, leaseID)
	assert.Equal(t, c.wantState, found.State)
	assert.Equal(t, c.wantLapse, countNamed(factsOf(t, db), event.OperationLapsed))
	assert.Equal(t, c.wantLapse > 0, found.Lease.Reason == timedOut)
}
