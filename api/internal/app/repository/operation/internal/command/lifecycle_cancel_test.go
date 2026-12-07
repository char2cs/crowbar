package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCancel(t *testing.T) {
	t.Parallel()

	tests := []cancelCase{
		{name: "cancels an open operation"},
		{name: "refused once settled", settled: true, wantCode: problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type cancelCase struct {
	name     string
	settled  bool
	wantCode problem.Code
}

func (c cancelCase) check(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d008"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(id))
	if c.settled {
		_, err := Finish(context.Background(), ops, clock, id)
		require.NoError(t, err)
	}

	op, err := Cancel(context.Background(), ops, clock, id)

	assert.Equal(t, c.wantCode, codeOf(err))
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Cancelled, op.State)
	assert.Equal(t, []domainoperation.State{domainoperation.Failed, domainoperation.Failed}, statesOf(op))
	assert.Equal(t, cancelledMessage, messageOf(op.Items[0]))
}
