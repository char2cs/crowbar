package session

import (
	"os"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignals(t *testing.T) {
	tests := []struct {
		name string
		send func(*os.Process) error
		want syscall.Signal
	}{
		{name: "terminate sends SIGTERM", send: terminateSignal, want: syscall.SIGTERM},
		{name: "kill sends SIGKILL", send: killSignal, want: syscall.SIGKILL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "/bin/sleep", "9999")
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			require.NoError(t, cmd.Start())

			require.NoError(t, tt.send(cmd.Process))
			require.Error(t, cmd.Wait())

			ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
			require.True(t, ok)
			assert.Equal(t, tt.want, ws.Signal())
		})
	}

	t.Run("a finished process is not an error to kill", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), "/bin/true")
		require.NoError(t, cmd.Run())

		assert.NoError(t, killSignal(cmd.Process))
	})
}
