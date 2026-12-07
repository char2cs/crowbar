package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRecord(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d003"
	other := testSpec(id)
	other.Kind = "git.merge"
	tests := []recordCase{
		{name: "records a failed operation", spec: testSpec(id), wantFacts: 1},
		{name: "same id and work replays", given: []Spec{testSpec(id)}, spec: testSpec(id), wantFacts: 1},
		{name: "same id other work conflicts", given: []Spec{testSpec(id)}, spec: other, wantCode: problem.OperationIDConflict, wantFacts: 1},
		{name: "malformed id is invalid", spec: testSpec("nope"), wantCode: problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type recordCase struct {
	name      string
	given     []Spec
	spec      Spec
	wantCode  problem.Code
	wantFacts int
}

func (c recordCase) check(t *testing.T) {
	t.Parallel()

	ops, db := newOps(t)
	clock := newClock()
	for _, spec := range c.given {
		_, err := Record(context.Background(), ops, clock, spec, problem.New(problem.Conflict, "boom"))
		require.NoError(t, err)
	}

	op, err := Record(context.Background(), ops, clock, c.spec, problem.New(problem.Conflict, "boom"))

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Len(t, factsOf(t, db), c.wantFacts)
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Failed, op.State)
	require.NotNil(t, op.Error)
	assert.Equal(t, problem.Conflict, op.Error.Code)
}

func TestRecordFailsItsOpenItemsWithTheReason(t *testing.T) {
	t.Parallel()

	ops, _ := newOps(t)

	op, err := Record(context.Background(), ops, newClock(), testSpec(""), problem.New(problem.Conflict, "boom"))

	require.NoError(t, err)
	require.Len(t, op.Items, 2)
	for _, item := range op.Items {
		assert.Equal(t, domainoperation.Failed, item.State)
		assert.Equal(t, "boom", messageOf(item))
	}
}
