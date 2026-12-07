package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSettleAfterLapse(t *testing.T) {
	t.Parallel()

	tests := []staleCase{{name: "finish"}, {name: "fail", failing: true}}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type staleCase struct {
	name    string
	failing bool
}

func (c staleCase) settle(
	f opsFixture,
) error {
	if c.failing {
		_, err := Fail(context.Background(), f.ops, f.clock, leaseID, problem.ErrConflict)
		return err
	}
	_, err := Finish(context.Background(), f.ops, f.clock, leaseID)
	return err
}

func (c staleCase) check(t *testing.T) {
	t.Parallel()

	fixture := newLapsedFixture(t)

	first := c.settle(fixture)
	second := c.settle(fixture)

	require.ErrorIs(t, first, ErrStale)
	require.ErrorIs(t, second, ErrStale)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(first))
	assert.Equal(t, domainoperation.Lapsed, mustFind(t, fixture.ops, leaseID).State)
	assert.Len(t, factsOf(t, fixture.db), 3)
}
