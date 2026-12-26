package probe_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

func TestProbeCall_RefusesDeliveriesThatCannotMakeAOneOffCall(t *testing.T) {
	stages, _ := newStages(t)
	d := &descriptor.Descriptor{ID: "bare"}

	_, err := stages.Probes.Call(t.Context(), d, t.TempDir(), spawn.ProbeOptions{}, "models", nil)

	require.ErrorContains(t, err, "cannot make a one-off call")
}
