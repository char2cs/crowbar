package treat_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

const killVariant condition.Variant = "engine-kill9-send"

func runKill9(
	r *fakerig.Rig,
) error {
	steps := []script.Step{{ID: "send", Post: &invoke.Call{Action: "send"}}, playbook.Post("after")}
	job := playbook.Job(killVariant, steps, []script.Check{{Stream: "turn.finished"}})
	return play.NewActor(daemon.V1, r).Execute(context.Background(), job)
}

func TestKill9FiresAfterTheNamedStepThenRestarts(t *testing.T) {
	r := fakerig.New()
	require.NoError(t, runKill9(r))
	ops := r.Ops()
	sent := slices.Index(ops, "do:/send")
	settled := slices.Index(ops, "settled")
	kill := slices.Index(ops, "inject:kill9:")
	restart := slices.Index(ops, "inject:restart:")
	next := slices.Index(ops, "do:/after")
	check := slices.Index(ops, "read:turn.finished")
	require.True(t, sent >= 0 && sent < settled && settled < kill && kill < restart && restart < next && next < check, ops)
}

func TestKill9ReportsAFaultThatDidNotLand(t *testing.T) {
	tests := []struct {
		name   string
		failOn string
	}{
		{name: "supervisor", failOn: "settled"},
		{name: "kill", failOn: "inject:kill9:"},
		{name: "restart", failOn: "inject:restart:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.FailOn[tc.failOn] = boom.Err
			require.ErrorIs(t, runKill9(r), boom.Err)
			require.NotContains(t, r.Ops(), "do:/after")
			require.NotContains(t, r.Ops(), "read:turn.finished")
		})
	}
}
