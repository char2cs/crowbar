package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestProbeCall_RefusesDeliveriesThatCannotMakeAOneOffCall(t *testing.T) {
	w := newWorld(t)
	d := &descriptor.Descriptor{ID: "bare"}

	_, err := agent.StagesOf(w.agent).Probes.Call(t.Context(), d, t.TempDir(), spawn.ProbeOptions{}, "models", nil)

	require.ErrorContains(t, err, "cannot make a one-off call")
}
