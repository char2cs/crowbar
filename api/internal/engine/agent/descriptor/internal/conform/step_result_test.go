package conform

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStepResults_CarryTheirStatusNameAndDetail(t *testing.T) {
	cases := map[string]struct {
		step   Step
		status Status
	}{
		"pass": {pass("n", "d"), StatusPass},
		"warn": {warn("n", "d"), StatusWarn},
		"fail": {fail("n", "d"), StatusFail},
		"skip": {skip("n", "d"), StatusSkip},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, Step{Name: "n", Status: tc.status, Detail: "d"}, tc.step)
		})
	}
}

func TestTimed_StampsTheElapsedTimeOnTheStep(t *testing.T) {
	step := timed(t.Context(), func(context.Context) Step { return pass("n", "d") })

	assert.Equal(t, "n", step.Name)
	assert.GreaterOrEqual(t, step.Elapsed.Nanoseconds(), int64(0))
}
