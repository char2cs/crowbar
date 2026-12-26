package crash_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/crash"
	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
)

func TestAppKill9KillsOnlyTheDaemonTheAppRuns(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name      string
		prepare   func(t *testing.T, host *boot.Host)
		killErr   error
		wantErr   error
		killed    []int
		journaled int
	}{
		{name: "the daemon is killed and its successor awaited", prepare: booted, killed: []int{77}, journaled: 2},
		{name: "the kill fails", prepare: booted, killErr: errBoom, wantErr: errBoom, killed: []int{77}, journaled: 1},
		{name: "no daemon was booted", prepare: unbooted, wantErr: boot.ErrNotBooted, killed: []int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			daemon := &testkit.FakeEngine{Pid: 77, Journal: &journal}
			starter := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{daemon}}
			host := boot.NewHost(engine.Spec{}, starter.Start)
			tc.prepare(t, host)
			killed := []int{}
			kill := succeededBy(daemon, &killed, tc.killErr)
			require.ErrorIs(t, crash.NewAppKill9(host, kill).Inject(context.Background(), ""), tc.wantErr)
			require.NotContains(t, journal, "stop")
			require.Equal(t, tc.killed, killed)
			require.Len(t, journal, tc.journaled)
		})
	}
}

func booted(
	t *testing.T,
	host *boot.Host,
) {
	t.Helper()
	require.NoError(t, host.Boot(context.Background()))
}

func unbooted(
	*testing.T,
	*boot.Host,
) {
}

func succeededBy(
	daemon *testkit.FakeEngine,
	killed *[]int,
	failure error,
) func(int) error {
	return func(pid int) error {
		*killed = append(*killed, pid)
		if failure == nil {
			daemon.Pid = 78
		}
		return failure
	}
}
