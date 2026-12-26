package treat_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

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
			r := fakerig.New()
			job := playbook.Job(condition.VariantShellRestart, playbook.KeyPresses(tc.steps), []script.Check{{Stream: "x"}})
			require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))
			ops := r.Ops()
			require.Equal(t, "restart", ops[2+tc.index])
		})
	}
}
