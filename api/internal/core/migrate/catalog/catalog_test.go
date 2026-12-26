package catalog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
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
