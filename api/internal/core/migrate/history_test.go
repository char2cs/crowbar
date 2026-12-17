package migrate

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHistory_CompletedAtSeesOnlyRunsThatEndedCompletedAtTheLayout(t *testing.T) {
	var seen []bool
	watch := newStep(2, "watch", PreOpen, 1, 1)
	watch.Recurs = true
	watch.Plan = func(
		_ context.Context,
		env Env,
	) (
		Plan,
		error,
	) {
		seen = append(seen, env.History.CompletedAt(1))
		return Plan{}, nil
	}
	b := newBench(t, newStep(1, "bump", PreOpen, 0, 1), watch)

	boot(t, b, tracing(new([]int), 1, 2))
	b.begin()

	assert.Equal(t, []bool{false, true}, seen)
}
