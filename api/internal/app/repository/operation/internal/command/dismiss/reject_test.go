package dismiss_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReject(t *testing.T) {
	t.Parallel()

	tests := []rejectCase{
		{name: "closes an open operation"},
		{name: "closes one the restart ended", lapsed: true},
		{name: "refused once settled", settled: true, wantCode: problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type rejectCase struct {
	name     string
	lapsed   bool
	settled  bool
	wantCode problem.Code
}

func (c rejectCase) check(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d009"
	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(id))
	if c.settled {
		_, err := finish.Finish(context.Background(), ops, clock, id)
		require.NoError(t, err)
	}
	if c.lapsed {
		require.NoError(t, lapse.AllOpen(context.Background(), ops, clock, "restarted"))
	}

	op, err := dismiss.Reject(context.Background(), ops, clock, id, problem.New(problem.InvalidArgument, "no such level"))

	assert.Equal(t, c.wantCode, CodeOf(err))
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Cancelled, op.State)
	assert.Equal(t, &problem.Problem{Code: problem.InvalidArgument, Message: "no such level"}, op.Error)
}
