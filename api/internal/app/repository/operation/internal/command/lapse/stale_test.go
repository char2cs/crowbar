package lapse_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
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
		_, err := finish.Fail(context.Background(), f.ops, f.clock, spy.LeaseID, problem.ErrConflict)
		return err
	}
	_, err := finish.Finish(context.Background(), f.ops, f.clock, spy.LeaseID)
	return err
}

func (c staleCase) check(t *testing.T) {
	t.Parallel()

	fixture := newLapsedFixture(t)

	first := c.settle(fixture)
	second := c.settle(fixture)

	require.ErrorIs(t, first, lapse.ErrStale)
	require.ErrorIs(t, second, lapse.ErrStale)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(first))
	assert.Equal(t, domainoperation.Lapsed, spy.MustFind(t, fixture.ops, spy.LeaseID).State)
	assert.Len(t, spy.FactsOf(t, fixture.db), 3)
}
