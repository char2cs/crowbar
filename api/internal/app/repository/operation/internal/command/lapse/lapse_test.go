package lapse_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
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
	_, err := lapse.Lapse(context.Background(), ops, clock, LeaseID, problem.Problem{Code: problem.Timeout, Message: "timed out"})
	require.NoError(t, err)
	return opsFixture{ops: ops, db: db, clock: clock}
}

func namesOf(
	facts []journal.Envelope,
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

	op, err := lapse.Lapse(context.Background(), ops, clock, c.id, problem.Problem{Code: problem.Timeout, Message: "Crowbar restarted"})

	assert.Equal(t, c.wantCode, CodeOf(err))
	assert.Equal(t, c.wantNames, namesOf(FactsOf(t, db)))
	if c.wantCode != "" {
		return
	}
	assert.Equal(t, domainoperation.Lapsed, op.State)
	assert.Equal(t, "Crowbar restarted", MustFind(t, ops, LeaseID).Lease.Reason)
	assert.Contains(t, string(FactsOf(t, db)[2].Payload), "Crowbar restarted")
}

func TestLapse_TheLapsedFactBytes(t *testing.T) {
	t.Parallel()

	tests := []lapsedBytesCase{
		{
			name:  "scoped to a space",
			space: TestSpace,
			want:  `{"id":"ID","name":"operation.lapsed","target":"0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d101","space":"space-1","payload":{"reason":"timed out"}}`,
		},
		{
			name: "no space",
			want: `{"id":"ID","name":"operation.lapsed","target":"0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d101","payload":{"reason":"timed out"}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type lapsedBytesCase struct {
	name  string
	space string
	want  string
}

func (c lapsedBytesCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, db := NewOps(t)
	clock := NewClock()
	spec := SpecOf(LeaseID)
	spec.Subject.Space = c.space
	MustStart(t, ops, clock, spec)

	_, err := lapse.Lapse(ctx, ops, clock, LeaseID, problem.Problem{Code: problem.Timeout, Message: "timed out"})

	require.NoError(t, err)
	box, err := outbox.New(ctx, db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(ctx, 0, 10)
	require.NoError(t, err)
	require.Len(t, entries, 3)
	last := entries[2].Fact
	assert.Equal(t, c.want, strings.Replace(string(last), FactsOf(t, db)[2].ID, "ID", 1))
}
