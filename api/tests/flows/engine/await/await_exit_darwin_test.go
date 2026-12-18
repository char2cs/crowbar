package await

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
)

func startSleeper(
	t *testing.T,
) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "sleep", "600")
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return cmd
}

func TestAwaitExitDarwin(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T) []reap.Member
		wantErr error
	}{
		{
			name:    "no members returns at once",
			prepare: func(*testing.T) []reap.Member { return nil },
		},
		{
			name: "a member that already exited is not waited for",
			prepare: func(t *testing.T) []reap.Member {
				t.Helper()
				cmd := exec.CommandContext(context.Background(), "true")
				require.NoError(t, cmd.Run())
				return []reap.Member{{PID: cmd.Process.Pid, Command: "true"}}
			},
		},
		{
			name: "a member that outlives the timeout is reported",
			prepare: func(t *testing.T) []reap.Member {
				t.Helper()
				return []reap.Member{{PID: startSleeper(t).Process.Pid, Command: "sleep"}}
			},
			wantErr: reap.ErrLeftoverProcesses,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := AwaitExit(50*time.Millisecond, tt.prepare(t))
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestAwaitExitReturnsWhenTheMemberDies(t *testing.T) {
	cmd := startSleeper(t)
	go func() { _ = cmd.Process.Kill() }()
	require.NoError(t, AwaitExit(time.Minute, []reap.Member{{PID: cmd.Process.Pid, Command: "sleep"}}))
}
