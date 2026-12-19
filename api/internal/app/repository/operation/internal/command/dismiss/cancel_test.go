package dismiss_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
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
	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(id))
	if c.settled {
		_, err := finish.Finish(context.Background(), ops, clock, id)
		require.NoError(t, err)
	}

	op, err := dismiss.Cancel(context.Background(), ops, clock, id)

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Cancelled, op.State)
	assert.Equal(t, []domainoperation.State{domainoperation.Failed, domainoperation.Failed}, spy.StatesOf(op))
	assert.Equal(t, tx.CancelledMessage, spy.MessageOf(op.Items[0]))
}
