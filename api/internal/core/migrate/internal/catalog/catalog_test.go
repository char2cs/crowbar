package catalog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func stubPlan(
	context.Context,
	step.Env,
) (
	change.Plan,
	error,
) {
	return change.Plan{}, nil
}

func newStep(
	number int,
	name string,
	phase step.Phase,
	from int,
	to int,
) step.Step {
	return step.Step{Number: number, Name: name, Phase: phase, From: from, To: to, Plan: stubPlan}
}

func neverApplied(
	step.Step,
) bool {
	return false
}

func chain() []step.Step {
	return []step.Step{
		newStep(1, "a", step.PreOpen, 0, 0),
		newStep(2, "b", step.PreOpen, 0, 1),
		newStep(3, "c", step.PreOpen, 1, 1),
		newStep(4, "d", step.PostOpen, 1, 1),
	}
}

func TestNew_AcceptsAChain(t *testing.T) {
	c, err := New(chain()...)

	require.NoError(t, err)
	assert.Equal(t, 1, c.Known())
}

func TestNew_EmptyIsValid(t *testing.T) {
	c, err := New()

	require.NoError(t, err)
	assert.Equal(t, 0, c.Known())
	assert.Empty(t, c.Order(0, neverApplied))
}

func TestNew_KnownIsTheEndOfTheBumpChain(t *testing.T) {
	c, err := New(
		newStep(1, "a", step.PreOpen, 0, 1),
		newStep(2, "b", step.PreOpen, 1, 2),
		newStep(3, "c", step.PreOpen, 2, 3),
	)

	require.NoError(t, err)
	assert.Equal(t, 3, c.Known())
}

func TestNew_Rejects(t *testing.T) {
	cases := []struct {
		name     string
		steps    []step.Step
		fragment string
	}{
		{
			name:     "duplicate number",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 0), newStep(1, "b", step.PreOpen, 0, 0)},
			fragment: "duplicate step number",
		},
		{
			name:     "duplicate name",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "a", step.PreOpen, 0, 0)},
			fragment: "duplicate step name",
		},
		{
			name:     "name with capital and underscore",
			steps:    []step.Step{newStep(1, "Bad_Name", step.PreOpen, 0, 0)},
			fragment: "invalid step name",
		},
		{
			name:     "empty name",
			steps:    []step.Step{newStep(1, "", step.PreOpen, 0, 0)},
			fragment: "invalid step name",
		},
		{
			name:     "name starting with a digit",
			steps:    []step.Step{newStep(1, "1st", step.PreOpen, 0, 0)},
			fragment: "invalid step name",
		},
		{
			name:     "number zero",
			steps:    []step.Step{newStep(0, "a", step.PreOpen, 0, 0)},
			fragment: "step number must be >= 1",
		},
		{
			name:     "negative number",
			steps:    []step.Step{newStep(-3, "a", step.PreOpen, 0, 0)},
			fragment: "step number must be >= 1",
		},
		{
			name:     "to is from plus two",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 2)},
			fragment: "invalid layout range",
		},
		{
			name:     "a recurring bump",
			steps:    []step.Step{{Number: 1, Name: "a", Phase: step.PreOpen, From: 0, To: 1, Recurs: true, Plan: stubPlan}},
			fragment: "a layout bump cannot recur",
		},
		{
			name:     "to is below from",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 2, 1)},
			fragment: "invalid layout range",
		},
		{
			name:     "negative from",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, -1, 0)},
			fragment: "invalid layout range",
		},
		{
			name:     "unset phase",
			steps:    []step.Step{newStep(1, "a", step.Phase(0), 0, 0)},
			fragment: "invalid phase",
		},
		{
			name:     "post-open bump",
			steps:    []step.Step{newStep(1, "a", step.PostOpen, 0, 1)},
			fragment: "only pre-open steps may bump the layout",
		},
		{
			name:     "two bumps from one layout",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PreOpen, 0, 1)},
			fragment: "more than one bump from layout",
		},
		{
			name:     "gap in the chain",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PreOpen, 2, 3)},
			fragment: "gap in layout chain",
		},
		{
			name:     "chain not starting at the legacy layout",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 1, 2)},
			fragment: "gap in layout chain",
		},
		{
			name:     "post-open step below the known layout",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PostOpen, 0, 0)},
			fragment: "post-open step must sit at the known layout",
		},
		{
			name:     "post-open step above the known layout",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PostOpen, 2, 2)},
			fragment: "post-open step must sit at the known layout",
		},
		{
			name:     "in-layout step numbered after its bump",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PreOpen, 0, 0)},
			fragment: "must precede the bump",
		},
		{
			name:     "in-layout step beyond the known layout",
			steps:    []step.Step{newStep(1, "a", step.PreOpen, 5, 5)},
			fragment: "beyond the known layout",
		},
		{
			name:     "missing plan",
			steps:    []step.Step{{Number: 1, Name: "a", Phase: step.PreOpen}},
			fragment: "missing plan",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := New(tc.steps...)

			require.ErrorContains(t, err, tc.fragment)
			require.ErrorContains(t, err, "migrate:")
			assert.Nil(t, c)
		})
	}
}

func TestCatalog_OrderRunsInLayoutOrderThenPostOpen(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)

	assert.Equal(t, []int{1, 2, 3, 4}, Numbers(c.Order(0, neverApplied)))

	appliedThree := func(s step.Step) bool { return s.Number == 3 }
	assert.Equal(t, []int{4}, Numbers(c.Order(1, appliedThree)))
}

func TestCatalog_OrderSkipsStepsBelowTheLayout(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)

	assert.Equal(t, []int{3, 4}, Numbers(c.Order(1, neverApplied)))
}

func TestCatalog_OrderOmitsAppliedInLayoutSteps(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)

	appliedOne := func(s step.Step) bool { return s.Number == 1 }

	assert.Equal(t, []int{2, 3, 4}, Numbers(c.Order(0, appliedOne)))
}

func TestCatalog_OrderDecidesABumpByLayoutAlone(t *testing.T) {
	c, err := New(chain()...)
	require.NoError(t, err)

	everythingApplied := func(step.Step) bool { return true }

	assert.Equal(t, []int{2}, Numbers(c.Order(0, everythingApplied)))
	assert.Empty(t, c.Order(1, everythingApplied))
}

func TestCatalog_OrderWalksEveryLayoutFromTheCurrentOne(t *testing.T) {
	c, err := New(
		newStep(1, "a", step.PreOpen, 0, 1),
		newStep(2, "b", step.PreOpen, 1, 1),
		newStep(3, "c", step.PreOpen, 1, 2),
		newStep(4, "d", step.PreOpen, 2, 2),
	)
	require.NoError(t, err)

	assert.Equal(t, []int{1, 2, 3, 4}, Numbers(c.Order(0, neverApplied)))
	assert.Equal(t, []int{2, 3, 4}, Numbers(c.Order(1, neverApplied)))
	assert.Equal(t, []int{4}, Numbers(c.Order(2, neverApplied)))

	t.Run("layout order wins over number order", func(t *testing.T) {
		c, err := New(
			newStep(1, "b", step.PreOpen, 1, 2),
			newStep(2, "a", step.PreOpen, 0, 1),
		)
		require.NoError(t, err)

		assert.Equal(t, []int{2, 1}, Numbers(c.Order(0, neverApplied)))
	})
}

func TestCatalog_OrderIgnoresTheOrderStepsWereGiven(t *testing.T) {
	given := chain()
	given[0], given[3] = given[3], given[0]
	c, err := New(given...)
	require.NoError(t, err)

	assert.Equal(t, []int{1, 2, 3, 4}, Numbers(c.Order(0, neverApplied)))
	assert.Equal(t, 4, given[0].Number)
}
