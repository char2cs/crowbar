package lapse_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	factpkg "github.com/char2cs/crowbar/api/internal/domain/operation/fact"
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
	ops, db := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(LeaseID))
	_, err := lapse.Lapse(context.Background(), ops, clock, LeaseID, "timed out")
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
			id:        LeaseID,
			wantNames: []event.Name{"operation.changed", "operation.changed", event.OperationLapsed},
		},
		{
			name:      "refused once settled",
			id:        LeaseID,
			settled:   true,
			wantCode:  problem.Conflict,
			wantNames: []event.Name{"operation.changed", "operation.changed"},
		},
		{name: "unknown operation", id: OtherID, wantCode: problem.NotFound, wantNames: []event.Name{"operation.changed"}},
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

	ops, db := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(LeaseID))
	if c.settled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, LeaseID)
		require.NoError(t, err)
	}

	op, err := lapse.Lapse(context.Background(), ops, clock, c.id, "Crowbar restarted")

	assert.Equal(t, c.wantCode, CodeOf(err))
	assert.Equal(t, c.wantNames, namesOf(FactsOf(t, db)))
	if c.wantCode != "" {
		return
	}
	assert.Equal(t, domainoperation.Lapsed, op.State)
	assert.Equal(t, "Crowbar restarted", MustFind(t, ops, LeaseID).Lease.Reason)
	assert.Contains(t, string(FactsOf(t, db)[2].Payload), "Crowbar restarted")
}
