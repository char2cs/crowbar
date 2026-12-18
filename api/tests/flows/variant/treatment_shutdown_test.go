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

const shutdownVariant scenario.Variant = "engine-shutdown-send"

func runShutdown(
	r *rig,
) error {
	steps := []scenario.Step{{ID: "send", Post: &scenario.Call{Action: "send"}}, post("after")}
	job := jobOf(shutdownVariant, steps, []scenario.Check{{Stream: "turn.finished"}})
	return variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
}

func TestShutdownRestartsGracefullyAfterTheNamedStepWithoutAKill(t *testing.T) {
	r := newRig()
	require.NoError(t, runShutdown(r))
	ops := r.ops()
	sent := slices.Index(ops, "do:/send")
	settled := slices.Index(ops, "settled")
	restart := slices.Index(ops, "inject:restart:")
	next := slices.Index(ops, "do:/after")
	check := slices.Index(ops, "read:turn.finished")
	require.True(t, sent >= 0 && sent < settled && settled < restart && restart < next && next < check, ops)
	require.NotContains(t, ops, "inject:kill9:")
}

func TestShutdownReportsARestartThatDidNotLand(t *testing.T) {
	tests := []struct {
		name   string
		failOn string
	}{
		{name: "supervisor", failOn: "settled"},
		{name: "restart", failOn: "inject:restart:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.failOn[tc.failOn] = errBoom
			require.ErrorIs(t, runShutdown(r), errBoom)
			require.NotContains(t, r.ops(), "do:/after")
		})
	}
}
