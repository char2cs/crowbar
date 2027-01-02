package finish_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const refusedID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d008"

func TestRefuse(t *testing.T) {
	t.Parallel()

	tests := []refuseCase{
		{name: "a running operation"},
		{name: "one whose call died", before: lapsed},
		{name: "one that is done stays done", before: done, want: problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type refuseCase struct {
	name   string
	before func(
		ops store.Operations,
		clock fact.Clock,
	) error
	want problem.Code
}

func lapsed(
	ops store.Operations,
	clock fact.Clock,
) error {
	_, err := lapse.Lapse(context.Background(), ops, clock, refusedID, problem.Problem{Code: problem.Timeout, Message: "slow"})
	return err
}

func done(
	ops store.Operations,
	clock fact.Clock,
) error {
	_, err := finish.Finish(context.Background(), ops, clock, refusedID)
	return err
}

func (c refuseCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(refusedID))
	if c.before != nil {
		require.NoError(t, c.before(ops, clock))
	}

	op, err := finish.Refuse(context.Background(), ops, clock, refusedID, errors.New("boom"))

	assert.Equal(t, c.want, CodeOf(err))
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Failed, op.State)
	require.NotNil(t, op.Error)
	assert.Equal(t, "boom", op.Error.Message)
}
