package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestMutate(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d014"
	tests := []mutateCase{
		{name: "persists the change and its fact", id: id, apply: relabel, wantFacts: 2, wantLabel: "renamed"},
		{name: "a refused change leaves the record and facts alone", id: id, apply: refuse, wantCode: problem.Internal, wantFacts: 1, wantLabel: testSpec("").Label},
		{name: "unknown operation", id: otherID, apply: domainoperation.Operation.Cancel, wantCode: problem.NotFound, wantFacts: 1, wantLabel: testSpec("").Label},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type mutateCase struct {
	name      string
	id        string
	apply     Change
	wantCode  problem.Code
	wantFacts int
	wantLabel string
}

func (c mutateCase) check(t *testing.T) {
	t.Parallel()

	const stored = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d014"
	ops, db := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(stored))

	_, err := mutate(context.Background(), ops, clock, c.id, c.apply)

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Len(t, factsOf(t, db), c.wantFacts)
	assert.Equal(t, c.wantLabel, mustFind(t, ops, stored).Label)
}

func TestMutateRecordsDespiteACancelledContext(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d015"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(id))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Cancel(ctx, ops, clock, id)

	require.NoError(t, err)
	assert.Equal(t, domainoperation.Cancelled, mustFind(t, ops, id).State)
}

func relabel(
	op domainoperation.Operation,
	now time.Time,
) (
	domainoperation.Operation,
	error,
) {
	op.Label = "renamed"
	return touched(op, now), nil
}

func refuse(
	op domainoperation.Operation,
	_ time.Time,
) (
	domainoperation.Operation,
	error,
) {
	op.Label = "renamed"
	return op, errors.New("refused")
}
