package fault_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

func TestRestartInject(t *testing.T) {
	journal := []string{}
	first := &fakeEngine{pid: 1, stopErr: sigkillExit(t), journal: &journal}
	second := &fakeEngine{pid: 2, journal: &journal}
	start := &queuedStart{engines: []*fakeEngine{first, second}}
	host := fault.NewHost(engine.Spec{}, start.Start)
	require.NoError(t, host.Boot(context.Background()))

	require.NoError(t, fault.NewRestart(host).Inject(context.Background(), ""))

	current, err := host.Current()
	require.NoError(t, err)
	require.Equal(t, 2, current.PID())
	require.Equal(t, []string{"healthy", "stop", "healthy"}, journal)
}
