package tx_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestMutate(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d014"
	tests := []mutateCase{
		{name: "persists the change and its fact", id: id, apply: relabel, wantFacts: 2, wantLabel: "renamed"},
		{name: "a refused change leaves the record and facts alone", id: id, apply: refuse, wantCode: problem.Internal, wantFacts: 1, wantLabel: spy.TestSpec("").Label},
		{name: "unknown operation", id: spy.OtherID, apply: domainoperation.Operation.Cancel, wantCode: problem.NotFound, wantFacts: 1, wantLabel: spy.TestSpec("").Label},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type mutateCase struct {
	name      string
	id        string
	apply     tx.Change
	wantCode  problem.Code
	wantFacts int
	wantLabel string
}

func (c mutateCase) check(t *testing.T) {
	t.Parallel()

	const stored = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d014"
	ops, db := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(stored))

	_, err := tx.Mutate(context.Background(), ops, clock, c.id, c.apply)

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Len(t, spy.FactsOf(t, db), c.wantFacts)
	assert.Equal(t, c.wantLabel, spy.MustFind(t, ops, stored).Label)
}

func TestMutateRecordsDespiteACancelledContext(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d015"
	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(id))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := dismiss.Cancel(ctx, ops, clock, id)

	require.NoError(t, err)
	assert.Equal(t, domainoperation.Cancelled, spy.MustFind(t, ops, id).State)
}

func relabel(
	op domainoperation.Operation,
	now time.Time,
) (
	domainoperation.Operation,
	error,
) {
	op.Label = "renamed"
	return tx.Touched(op, now), nil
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
