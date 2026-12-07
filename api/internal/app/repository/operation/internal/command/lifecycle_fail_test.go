package command

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestFail(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d007"
	tests := []failCase{
		{name: "carries the cause's problem", id: id, cause: problem.New(problem.Timeout, "slow"), wantFail: problem.Timeout},
		{name: "plain error is internal", id: id, cause: errors.New("boom"), wantFail: problem.Internal},
		{name: "refused once settled", id: id, cause: errors.New("boom"), settled: true, wantCode: problem.Conflict},
		{name: "unknown operation", id: otherID, cause: errors.New("boom"), wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type failCase struct {
	name     string
	id       string
	cause    error
	settled  bool
	wantCode problem.Code
	wantFail problem.Code
}

func (c failCase) check(t *testing.T) {
	t.Parallel()

	const running = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d007"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(running))
	if c.settled {
		_, err := Finish(context.Background(), ops, clock, running)
		require.NoError(t, err)
	}

	op, err := Fail(context.Background(), ops, clock, c.id, c.cause)

	assert.Equal(t, c.wantCode, codeOf(err))
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Failed, op.State)
	require.NotNil(t, op.Error)
	assert.Equal(t, c.wantFail, op.Error.Code)
	assert.Equal(t, []domainoperation.State{domainoperation.Failed, domainoperation.Failed}, statesOf(op))
}
