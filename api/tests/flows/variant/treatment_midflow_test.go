package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func keyPresses(
	count int,
) (
	steps []scenario.Step,
) {
	for range count {
		steps = append(steps, scenario.Step{Key: "k"})
	}
	return steps
}

func TestMidflowHooksRunBeforeTheMiddleStep(t *testing.T) {
	tests := []struct {
		name  string
		steps int
		index int
	}{
		{name: "one step", steps: 1, index: 0},
		{name: "two steps", steps: 2, index: 1},
		{name: "five steps", steps: 5, index: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			job := jobOf(scenario.VariantShellRestart, keyPresses(tc.steps), []scenario.Check{{Stream: "x"}})
			require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
			ops := r.ops()
			require.Equal(t, "restart", ops[2+tc.index])
		})
	}
}
