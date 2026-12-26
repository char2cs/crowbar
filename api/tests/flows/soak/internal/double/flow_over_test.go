package double_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestFlowOverBindsTheCallerToFixedTargets(t *testing.T) {
	caller := &double.ScriptedCaller{}
	flow := double.FlowOver(caller)
	require.Equal(t, caller, flow.Caller)
	require.Equal(t, "space-1", flow.Targets.Space)
	require.NoError(t, flow.Reconnect(context.Background()))
}
