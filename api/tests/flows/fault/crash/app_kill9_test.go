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
		name    string
		boot    bool
		killErr error
		wantErr error
		healthy int
	}{
		{name: "the daemon is killed and its successor awaited", boot: true, healthy: 2},
		{name: "the kill fails", boot: true, killErr: errBoom, wantErr: errBoom, healthy: 1},
		{name: "no daemon was booted", wantErr: boot.ErrNotBooted},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			journal := []string{}
			daemon := &testkit.FakeEngine{Pid: 77, Journal: &journal}
			starter := &testkit.QueuedStart{Engines: []*testkit.FakeEngine{daemon}}
			host := boot.NewHost(engine.Spec{}, starter.Start)
			if tc.boot {
				require.NoError(t, host.Boot(context.Background()))
			}
			var killed []int
			kill := func(pid int) error {
				killed = append(killed, pid)
				if tc.killErr == nil {
					daemon.Pid = 78
				}
				return tc.killErr
			}
			require.ErrorIs(t, crash.NewAppKill9(host, kill).Inject(context.Background(), ""), tc.wantErr)
			require.NotContains(t, journal, "stop")
			if tc.boot {
				require.Equal(t, []int{77}, killed)
				require.Len(t, journal, tc.healthy)
			}
		})
	}
}
