package lapse_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	factpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type opsFixture struct {
	ops   store.Operations
	db    *gorm.DB
	clock factpkg.Clock
}

func newLapsedFixture(
	t *testing.T,
) opsFixture {
	t.Helper()
	ops, db := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(spy.LeaseID))
	_, err := lapse.Lapse(context.Background(), ops, clock, spy.LeaseID, "timed out")
	require.NoError(t, err)
	return opsFixture{ops: ops, db: db, clock: clock}
}

func namesOf(
	facts []tx.ChangedFact,
) (
	names []event.Name,
) {
	for _, fact := range facts {
		names = append(names, fact.Name)
	}
	return names
}

func TestLapse(t *testing.T) {
	t.Parallel()

	tests := []lapseCase{
		{
			name:      "records the lapse and its fact together",
			id:        spy.LeaseID,
			wantNames: []event.Name{"operation.changed", "operation.changed", event.OperationLapsed},
		},
		{
			name:      "refused once settled",
			id:        spy.LeaseID,
			settled:   true,
			wantCode:  problem.Conflict,
			wantNames: []event.Name{"operation.changed", "operation.changed"},
		},
		{name: "unknown operation", id: spy.OtherID, wantCode: problem.NotFound, wantNames: []event.Name{"operation.changed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type lapseCase struct {
	name      string
	id        string
	settled   bool
	wantCode  problem.Code
	wantNames []event.Name
}

func (c lapseCase) check(t *testing.T) {
	t.Parallel()

	ops, db := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(spy.LeaseID))
	if c.settled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, spy.LeaseID)
		require.NoError(t, err)
	}

	op, err := lapse.Lapse(context.Background(), ops, clock, c.id, "Crowbar restarted")

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Equal(t, c.wantNames, namesOf(spy.FactsOf(t, db)))
	if c.wantCode != "" {
		return
	}
	assert.Equal(t, domainoperation.Lapsed, op.State)
	assert.Equal(t, "Crowbar restarted", spy.MustFind(t, ops, spy.LeaseID).Lease.Reason)
	assert.Contains(t, string(spy.FactsOf(t, db)[2].Payload), "Crowbar restarted")
}
