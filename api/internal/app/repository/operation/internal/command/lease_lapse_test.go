package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const leaseID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d101"

type opsFixture struct {
	ops   store.Operations
	db    *gorm.DB
	clock Clock
}

func newLapsedFixture(
	t *testing.T,
) opsFixture {
	t.Helper()
	ops, db := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(leaseID))
	_, err := Lapse(context.Background(), ops, clock, leaseID, "timed out")
	require.NoError(t, err)
	return opsFixture{ops: ops, db: db, clock: clock}
}

func namesOf(
	facts []changedFact,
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
			id:        leaseID,
			wantNames: []event.Name{"operation.changed", "operation.changed", event.OperationLapsed},
		},
		{
			name:      "refused once settled",
			id:        leaseID,
			settled:   true,
			wantCode:  problem.Conflict,
			wantNames: []event.Name{"operation.changed", "operation.changed"},
		},
		{name: "unknown operation", id: otherID, wantCode: problem.NotFound, wantNames: []event.Name{"operation.changed"}},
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

	ops, db := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(leaseID))
	if c.settled {
		_, err := Cancel(context.Background(), ops, clock, leaseID)
		require.NoError(t, err)
	}

	op, err := Lapse(context.Background(), ops, clock, c.id, "Crowbar restarted")

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Equal(t, c.wantNames, namesOf(factsOf(t, db)))
	if c.wantCode != "" {
		return
	}
	assert.Equal(t, domainoperation.Lapsed, op.State)
	assert.Equal(t, "Crowbar restarted", mustFind(t, ops, leaseID).Lease.Reason)
	assert.Contains(t, string(factsOf(t, db)[2].Payload), "Crowbar restarted")
}
