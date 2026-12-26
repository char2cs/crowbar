package crash_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit/exitcheck"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestRestartInject(t *testing.T) {
	journal := []string{}
	first := &testkit.FakeEngine{Pid: 1, StopErr: exitcheck.SigkillExit(t), Journal: &journal}
	second := &testkit.FakeEngine{Pid: 2, Journal: &journal}
	start := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{first, second}}
	host := boot.NewHost(engine.Spec{}, start.Start)
	require.NoError(t, host.Boot(context.Background()))

	require.NoError(t, crash.NewRestart(host).Inject(context.Background(), ""))

	current, err := host.Current()
	require.NoError(t, err)
	require.Equal(t, 2, current.PID())
	require.Equal(t, []string{"healthy", "stop", "healthy"}, journal)
}
