package killwrite_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestSession_ReapsAKillByTheHook(t *testing.T) {
	t.Parallel()
	for _, flag := range []string{"exit137", "sigkill"} {
		t.Run(flag, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, runPoint(t, killwrite.PointNewThread, flag))
		})
	}
}

func TestSession_RefusesADeathTheHookDidNotCause(t *testing.T) {
	t.Parallel()
	err := runPoint(t, killwrite.PointNewThread, "crash")
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, 3, exit.ExitCode())
}
