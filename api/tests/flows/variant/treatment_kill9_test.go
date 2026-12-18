package variant_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const killVariant scenario.Variant = "engine-kill9-send"

func runKill9(
	r *rig,
) error {
	steps := []scenario.Step{{ID: "send", Post: &scenario.Call{Action: "send"}}, post("after")}
	job := jobOf(killVariant, steps, []scenario.Check{{Stream: "turn.finished"}})
	return variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
}

func TestKill9FiresAfterTheNamedStepThenRestarts(t *testing.T) {
	r := newRig()
	require.NoError(t, runKill9(r))
	ops := r.ops()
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
			r := newRig()
			r.failOn[tc.failOn] = errBoom
			require.ErrorIs(t, runKill9(r), errBoom)
			require.NotContains(t, r.ops(), "do:/after")
			require.NotContains(t, r.ops(), "read:turn.finished")
		})
	}
}
