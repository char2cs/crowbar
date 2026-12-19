package start_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRecord(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d003"
	other := spy.TestSpec(id)
	other.Kind = "git.merge"
	tests := []recordCase{
		{name: "records a failed operation", spec: spy.TestSpec(id), wantFacts: 1},
		{name: "same id and work replays", given: []fact.Spec{spy.TestSpec(id)}, spec: spy.TestSpec(id), wantFacts: 1},
		{name: "same id other work conflicts", given: []fact.Spec{spy.TestSpec(id)}, spec: other, wantCode: problem.OperationIDConflict, wantFacts: 1},
		{name: "malformed id is invalid", spec: spy.TestSpec("nope"), wantCode: problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type recordCase struct {
	name      string
	given     []fact.Spec
	spec      fact.Spec
	wantCode  problem.Code
	wantFacts int
}

func (c recordCase) check(t *testing.T) {
	t.Parallel()

	ops, db := spy.NewOps(t)
	clock := spy.NewClock()
	for _, spec := range c.given {
		_, err := start.Record(context.Background(), ops, clock, spec, problem.New(problem.Conflict, "boom"))
		require.NoError(t, err)
	}

	op, err := start.Record(context.Background(), ops, clock, c.spec, problem.New(problem.Conflict, "boom"))

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Len(t, spy.FactsOf(t, db), c.wantFacts)
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Failed, op.State)
	require.NotNil(t, op.Error)
	assert.Equal(t, problem.Conflict, op.Error.Code)
}

func TestRecordFailsItsOpenItemsWithTheReason(t *testing.T) {
	t.Parallel()

	ops, _ := spy.NewOps(t)

	op, err := start.Record(context.Background(), ops, spy.NewClock(), spy.TestSpec(""), problem.New(problem.Conflict, "boom"))

	require.NoError(t, err)
	require.Len(t, op.Items, 2)
	for _, item := range op.Items {
		assert.Equal(t, domainoperation.Failed, item.State)
		assert.Equal(t, "boom", spy.MessageOf(item))
	}
}
