package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
)

func TestCurrentPID(t *testing.T) {
	journal := []string{}
	queue := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{{Pid: 42, Journal: &journal}}}
	host := boot.NewHost(engine.Spec{}, queue.Start)

	require.Equal(t, 0, testkit.CurrentPID(host))
	require.NoError(t, host.Boot(t.Context()))
	require.Equal(t, 42, testkit.CurrentPID(host))
}
