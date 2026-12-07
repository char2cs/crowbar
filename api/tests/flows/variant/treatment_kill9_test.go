package variant_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const killVariant scenario.Variant = "engine-kill9-tool.started"

func runKill9(
	r *rig,
) error {
	job := jobOf(killVariant, []scenario.Step{post("send")}, []scenario.Check{{Stream: "turn.finished"}})
	return variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
}

func TestKill9KillsThenRestartsThenReopens(t *testing.T) {
	r := newRig()
	require.NoError(t, runKill9(r))
	ops := r.ops()
	kill := slices.Index(ops, "inject:kill9:tool.started")
	restart := slices.Index(ops, "inject:restart:")
	reopen := slices.Index(ops, "reopen")
	check := slices.Index(ops, "read:turn.finished")
	require.True(t, kill >= 0 && kill < restart && restart < reopen && reopen < check, ops)
}

func TestKill9ToleratesTheWhenFailureTheKillCaused(t *testing.T) {
	r := newRig()
	r.failOn["do:/send"] = errBoom
	require.NoError(t, runKill9(r))
}

func TestKill9ReportsAFaultThatDidNotLand(t *testing.T) {
	tests := []struct {
		name   string
		failOn string
	}{
		{name: "kill", failOn: "inject:kill9:tool.started"},
		{name: "restart", failOn: "inject:restart:"},
		{name: "reopen", failOn: "reopen"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.failOn[tc.failOn] = errBoom
			r.failOn["do:/send"] = errBoom
			require.ErrorIs(t, runKill9(r), errBoom)
			require.NotContains(t, r.ops(), "read:turn.finished")
		})
	}
}
