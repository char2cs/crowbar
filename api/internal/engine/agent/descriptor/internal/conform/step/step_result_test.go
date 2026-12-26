package step

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStepResults_CarryTheirStatusNameAndDetail(t *testing.T) {
	cases := map[string]struct {
		step   Outcome
		status Status
	}{
		"pass": {Pass("n", "d"), StatusPass},
		"warn": {Warn("n", "d"), StatusWarn},
		"fail": {Fail("n", "d"), StatusFail},
		"skip": {Skip("n", "d"), StatusSkip},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, Outcome{Name: "n", Status: tc.status, Detail: "d"}, tc.step)
		})
	}
}

func TestTimed_StampsTheElapsedTimeOnTheStep(t *testing.T) {
	step := Timed(t.Context(), func(context.Context) Outcome { return Pass("n", "d") })

	assert.Equal(t, "n", step.Name)
	assert.GreaterOrEqual(t, step.Elapsed.Nanoseconds(), int64(0))
}
