package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestRunnerMCPStepTakesTheSpaceFromItsArgument(t *testing.T) {
	r := newRig()
	r.sequence = []string{`{"token":"tok-2"}`, `{"data":{}}`}
	step := runnerStep(mcpAction, map[string]any{"chat": "c1", "space": "sp-9", "method": "tools/list"})
	job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})

	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.requests, 2)
	require.Equal(t, "/v1/spaces/sp-9/threads/c1", r.requests[0].Query.Get("chat"))
	require.Equal(t, "/"+mcpAction, r.requests[1].Path)
	require.Equal(t, "tok-2", r.requests[1].Header.Get("X-Crowbar-Runner-Token"))
	require.Equal(t, map[string]any{"method": "tools/list"}, r.args[mcpAction])
}
