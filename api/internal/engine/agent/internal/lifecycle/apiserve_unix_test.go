//go:build !windows

package lifecycle

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignalGroup(t *testing.T) {
	tests := []struct {
		name      string
		ownGroup  bool
		signal    syscall.Signal
		wantState syscall.Signal
	}{
		{name: "a group leader is signalled through its group", ownGroup: true, signal: syscall.SIGTERM, wantState: syscall.SIGTERM},
		{name: "a plain child falls back to the process", signal: syscall.SIGKILL, wantState: syscall.SIGKILL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "sleep", "60")
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: tt.ownGroup}
			require.NoError(t, cmd.Start())

			require.NoError(t, signalGroup(cmd.Process, tt.signal))

			var exit *exec.ExitError
			require.True(t, errors.As(cmd.Wait(), &exit))
			status, ok := exit.Sys().(syscall.WaitStatus)
			require.True(t, ok)
			assert.Equal(t, tt.wantState, status.Signal())
		})
	}
}
