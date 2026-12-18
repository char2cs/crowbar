package session_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/persist"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
)

func TestSession_ReapsAKillByTheHook(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		flags []string
	}{
		{name: "exit 137"},
		{name: "sigkill", flags: []string{flags.SigKill}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, testkit.RunPoint(t, point.NewThread, tc.flags...))
		})
	}
}

func TestSession_RefusesADeathTheHookDidNotCause(t *testing.T) {
	t.Parallel()
	err := testkit.RunPoint(t, point.NewThread, flags.Crash)
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, persist.CrashStatus, exit.ExitCode())
}
